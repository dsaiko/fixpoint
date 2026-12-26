package orchestrator

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dsaiko/fixpoint/internal/config"
	"github.com/dsaiko/fixpoint/internal/model"
	"github.com/dsaiko/fixpoint/internal/testfixture"
)

// reports is a review with one finding per "severity title" argument, each in a file
// of its own so the ledger keeps them apart.
func reports(findings ...string) string {
	var parts []string
	for _, f := range findings {
		sev, title, _ := strings.Cut(f, " ")
		parts = append(parts, fmt.Sprintf(`{"category":"bug","severity":%q,"file":"%s.go","line":1,"title":%q,"description":"d"}`,
			sev, strings.ReplaceAll(title, " ", "_"), title))
	}
	return `<review>{"findings": [` + strings.Join(parts, ",") + `]}</review>`
}

func answers(id, verdict, detail string) string {
	return fmt.Sprintf(`<fix>{"results":[{"id":%q,"verdict":%q,"detail":%q}]}</fix>`, id, verdict, detail)
}

// withTask turns a fix fixture into a git-diff run with a committed task and a coder
// prompt that shows it.
func (f *fixture) withTask() {
	f.t.Helper()
	f.cfg.Target.Mode = config.ModeGitDiff
	f.cfg.Target.BaseRef = strings.TrimSpace(testfixture.GitRun(f.t, f.repo, "rev-parse", "HEAD"))
	f.cfg.Target.Task = "TASK.md"
	f.writeTask("- AC1 newest first\n")
	testfixture.GitRun(f.t, f.repo, "add", "TASK.md")
	testfixture.GitRun(f.t, f.repo, "commit", "-q", "-m", "task")
	body := "Round {{.Round}}\n{{.Task}}\n{{.Findings}}\n{{.OutputContract}}"
	if err := os.WriteFile(f.cfg.Roles.Coder.Prompt, []byte(body), 0o600); err != nil {
		f.t.Fatal(err)
	}
}

// summaryMD is the summary file the run wrote.
func (f *fixture) summaryMD() string {
	f.t.Helper()
	dir := strings.NewReplacer("{timestamp}", "*", "{round}", "*").Replace(f.cfg.Logs.Dir)
	names, err := filepath.Glob(filepath.Join(filepath.Dir(dir), "summary.md"))
	if err != nil || len(names) != 1 {
		f.t.Fatalf("summaries = %v, %v, want one", names, err)
	}
	b, err := os.ReadFile(names[0])
	if err != nil {
		f.t.Fatal(err)
	}
	return string(b)
}

func issueStatus(t *testing.T, rec model.RoundRecord, id string) string {
	t.Helper()
	for _, it := range rec.Issues {
		if it.ID == id {
			return it.Status
		}
	}
	t.Fatalf("round %d has no issue %s", rec.Round, id)
	return ""
}

// The floor in one run: round 1 fixes a medium as it always did, and a later round
// with only medium findings ends the loop and lists them.
func TestARoundWithOnlyMediumFindingsEndsTheLoopUnderAFloor(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 5, CleanRoundsToStop: 1, FixAt: "high"})
	f.respond(1, reports("medium alpha"))
	f.editRepoOn(2)
	f.respond(2, answers("i1", "fixed", "done"))
	f.respond(3, reports("medium beta", "low gamma"))
	o, logs := f.capturingOrchestrator()
	sum, err := o.Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if sum.Termination != model.TermConverged || model.ExitCodeFor(sum) != 0 {
		t.Errorf("termination = %s (exit %d), want converged (exit 0)", sum.Termination, model.ExitCodeFor(sum))
	}
	if n := f.invocations(); n != 3 || len(sum.Rounds) != 2 {
		t.Fatalf("%d invocation(s) over %d round(s), want 3 over 2: the coder must not run in round 2", n, len(sum.Rounds))
	}
	if got := issueStatus(t, sum.Rounds[0], "i1"); got != model.VerdictFixed {
		t.Errorf("the medium of round 1 is %s, want fixed: round 1 ignores the floor", got)
	}
	md := f.summaryMD()
	for _, want := range []string{"## Not fixed: below high (2)", "beta", "gamma", "1 medium, 1 low, below loop.fix_at (high)"} {
		if !strings.Contains(md, want) {
			t.Errorf("the summary lacks %q:\n%s", want, md)
		}
	}
	if !strings.Contains(logs(), "2 issue(s) below loop.fix_at (high) were not fixed") {
		t.Errorf("the log does not say what was left:\n%s", logs())
	}
	var ev model.JournalIssuesBelowFloor
	payload(t, f.journal(), model.EvIssuesBelowFloor, &ev)
	if ev.Floor != "high" || !slices.Equal(ev.IDs, []string{"i2", "i3"}) {
		t.Errorf("journal = %+v, want both issues under high", ev)
	}
}

func TestWithoutAFloorAMediumFindingKeepsTheLoopGoing(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 5, CleanRoundsToStop: 1})
	f.respond(1, reports("medium alpha"))
	f.editRepoOn(2)
	f.respond(2, answers("i1", "fixed", "done"))
	f.respond(3, reports("medium beta"))
	f.editRepoOn(4)
	f.respond(4, answers("i2", "fixed", "done"))
	f.respond(5, reports())
	sum, err := f.orchestrator().Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if n := f.invocations(); n != 5 || sum.Termination != model.TermConverged {
		t.Errorf("%d invocation(s), %s; want 5 and converged", n, sum.Termination)
	}
	if md := f.summaryMD(); strings.Contains(md, "Not fixed") {
		t.Errorf("a run without a floor lists something as below one:\n%s", md)
	}
}

// Past round 1 the coder gets the high and not the medium beside it, and a withheld
// issue is not lost: a later reading of it as high brings it back.
func TestAWithheldIssueReturnsWhenItIsReportedAsHigh(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 5, CleanRoundsToStop: 1, FixAt: "high"})
	f.respond(1, reports("high alpha"))
	f.editRepoOn(2)
	f.respond(2, answers("i1", "fixed", "done"))
	f.respond(3, reports("medium beta", "high gamma"))
	f.editRepoOn(4)
	f.respond(4, answers("i3", "fixed", "done"))
	f.respond(5, reports("high beta"))
	f.editRepoOn(6)
	f.respond(6, answers("i2", "fixed", "done"))
	f.respond(7, reports())
	sum, err := f.orchestrator().Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if n := f.invocations(); n != 7 || sum.Termination != model.TermConverged {
		t.Fatalf("%d invocation(s), %s; want 7 and converged", n, sum.Termination)
	}
	if got := issueStatus(t, sum.Rounds[1], "i2"); got != model.VerdictBelowFloor {
		t.Errorf("the medium of round 2 is %s, want below_floor", got)
	}
	if left := sum.NotFixedBelowFloor(); len(left) != 0 {
		t.Errorf("listed as not fixed: %+v, want nothing", left)
	}
}

// A clean round needs its whole panel, floor or not.
func TestAFailedReviewerKeepsAFloorRoundFromCountingAsClean(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 2, CleanRoundsToStop: 1, FixAt: "high"})
	f.cfg.Roles.Review.Prompts = append(f.cfg.Roles.Review.Prompts, f.cfg.Roles.Review.Prompts[0])
	f.cfg.Agents["dead"] = config.Agent{Command: []string{"false"}, PromptVia: "stdin", Timeout: f.cfg.Agents["mock"].Timeout}
	f.cfg.Roles.Review.Prompts[1].Agent = "dead"
	f.respond(1, reports("medium alpha"))
	f.editRepoOn(2)
	f.respond(2, answers("i1", "fixed", "done"))
	f.respond(3, reports("medium beta"))
	sum, err := f.orchestrator().Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if sum.Termination != model.TermMaxIterations {
		t.Errorf("termination = %s, want max-iterations", sum.Termination)
	}
}

func TestTheClosingRoundKeepsTheFloor(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 3, CleanRoundsToStop: 1, FixAt: "high"})
	f.finalLens()
	f.respond(1, reports())
	f.respond(2, reports("medium untested"))
	sum, err := f.orchestrator().Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if n := f.invocations(); n != 2 || sum.Termination != model.TermConverged {
		t.Errorf("%d invocation(s), %s; want 2 and converged", n, sum.Termination)
	}
	if left := sum.NotFixedBelowFloor(); len(left) != 1 {
		t.Errorf("not fixed = %+v, want the closing finding", left)
	}
}

// The other half: a high finding whose fix needs new API. Nothing is built, it is not
// a rejection, the coder is not asked twice, and the run does not end clean -- whether
// the next round reports it again or not.
func TestAHighFindingThatNeedsNewAPIStaysOpenAndIsListed(t *testing.T) {
	const why = "needs a new exported option MaxBytes; decide whether readers may be limited"
	for name, second := range map[string]string{
		"reported again": reports("high unbounded read"),
		"not reported":   reports(),
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, config.Loop{MaxIterations: 5, CleanRoundsToStop: 1, FixAt: "high"})
			f.withTask()
			f.respond(1, reports("high unbounded read", "medium alpha"))
			f.respond(2, answers("i1", "needs_decision", why))
			f.editRepoOn(3)
			f.respond(3, answers("i2", "fixed", "done"))
			f.respond(4, second)
			o, logs := f.capturingOrchestrator()
			sum, err := o.Run(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if sum.Termination != model.TermNeedsDecision || model.ExitCodeFor(sum) != model.ExitNeedsDecision {
				t.Errorf("termination = %s (exit %d), want needs-decision (exit 6)", sum.Termination, model.ExitCodeFor(sum))
			}
			if n := f.invocations(); n != 4 {
				t.Errorf("%d invocation(s), want 4: no second session for a decision", n)
			}
			r := sum.Rounds[0]
			if r.Fixed != 1 || r.Rejected != 0 || r.Undecided != 1 {
				t.Errorf("round 1: fixed %d, rejected %d, undecided %d; want 1, 0, 1", r.Fixed, r.Rejected, r.Undecided)
			}
			open := sum.OpenDecisions()
			if len(open) != 1 || open[0].ID != "i1" || open[0].VerdictDetail != why {
				t.Errorf("open decisions = %+v, want i1 with the coder's words", open)
			}
			md := f.summaryMD()
			for _, want := range []string{"## Needs your decision (1)", why, "1 for you to decide"} {
				if !strings.Contains(md, want) {
					t.Errorf("the summary lacks %q:\n%s", want, md)
				}
			}
			if !strings.Contains(logs(), "needs your decision: i1 (high)") {
				t.Errorf("the log does not name the decision:\n%s", logs())
			}
			if p := f.coderPrompt(1); !strings.Contains(p, "> - AC1 newest first") || !strings.Contains(p, "needs_decision") {
				t.Errorf("the coder did not get the task and the verdict that goes with it:\n%s", p)
			}
		})
	}
}

// Nothing committed and nothing rejected: not all-rejected, which would say the coder
// thought the finding was wrong.
func TestARoundOfOnlyDecisionsIsNotAllRejected(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 5, CleanRoundsToStop: 1})
	f.withTask()
	f.respond(1, reports("medium alpha"))
	f.editRepoOn(2) // tried something first
	f.respond(2, answers("i1", "needs_decision", "needs a new flag"))
	before := f.commitCount()
	sum, err := f.orchestrator().Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if sum.Termination != model.TermNeedsDecision {
		t.Errorf("termination = %s, want needs-decision", sum.Termination)
	}
	if got := f.commitCount(); got != before {
		t.Errorf("the session's edits were committed (%d commits, had %d)", got, before)
	}
	if d := f.sessionDiscarded(model.DiscardUndecidedWithEdits); !d.Stashed || d.Issue != "i1" {
		t.Errorf("discard = %+v, want i1's edits stashed", d)
	}
}

func TestADecisionFromTheClosingRoundIsNotReportedAsConverged(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 3, CleanRoundsToStop: 1})
	f.withTask()
	f.finalLens()
	f.respond(1, reports())
	f.respond(2, reports("high alpha"))
	f.respond(3, answers("i1", "needs_decision", "needs a new flag"))
	sum, err := f.orchestrator().Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if sum.Termination != model.TermNeedsDecision {
		t.Errorf("termination = %s, want needs-decision", sum.Termination)
	}
}

func TestOnlyADecisionAtTheFloorKeepsTheRunFromEndingClean(t *testing.T) {
	for _, tc := range []struct{ floor, severity, term, want string }{
		{"", "low", model.TermConverged, model.TermNeedsDecision},
		{"high", "high", model.TermConverged, model.TermNeedsDecision},
		{"high", "medium", model.TermConverged, model.TermConverged},
		{"high", "critical", model.TermAllRejected, model.TermNeedsDecision},
		{"high", "high", model.TermMaxIterations, model.TermMaxIterations},
	} {
		sum := &model.RunSummary{FixAt: tc.floor, Termination: tc.term, Rounds: []model.RoundRecord{{
			Round: 1, Issues: []model.Issue{{ID: "i1", Severity: tc.severity, Status: model.VerdictNeedsDecision}},
		}}}
		settleDecisions(sum)
		if sum.Termination != tc.want {
			t.Errorf("%+v: termination = %s", tc, sum.Termination)
		}
	}
}

// Without a task there is nothing a fix could go beyond, so the coder is not offered
// the verdict and may not use it.
func TestWithoutATaskTheCoderCannotAskForADecision(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 1, CleanRoundsToStop: 1})
	f.respond(1, reports("high alpha"))
	f.respond(2, answers("i1", "needs_decision", "needs a new flag"))
	sum, err := f.orchestrator().Run(t.Context())
	if err == nil && sum.Rounds[0].CoderError == "" {
		t.Error("the verdict was accepted in a run without a task")
	}
	if len(sum.OpenDecisions()) != 0 {
		t.Errorf("open decisions = %+v, want none", sum.OpenDecisions())
	}
	if p := f.coderPrompt(1); strings.Contains(p, "needs_decision") {
		t.Errorf("the prompt offers the verdict:\n%s", p)
	}
}

func TestAFixRunWithATaskNeedsACoderPromptThatShowsIt(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 1, CleanRoundsToStop: 1})
	f.withTask()
	if err := os.WriteFile(f.cfg.Roles.Coder.Prompt, []byte("{{.Findings}}\n{{.OutputContract}}"), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := New(&config.Loaded{Config: f.cfg}, t.Logf)
	if err == nil || !strings.Contains(err.Error(), "roles.coder.prompt") {
		t.Fatalf("err = %v, want a refusal naming the coder prompt", err)
	}
}
