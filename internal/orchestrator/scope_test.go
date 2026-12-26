package orchestrator

import (
	"context"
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

// mdSection is the body of one section of the summary, up to the next heading.
func mdSection(t *testing.T, md, heading string) string {
	t.Helper()
	_, body, ok := strings.Cut(md, heading+"\n")
	if !ok {
		t.Fatalf("the summary has no %q:\n%s", heading, md)
	}
	body, _, _ = strings.Cut(body, "\n## ")
	return body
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
	if !strings.Contains(md, "1 medium, 1 low, below loop.fix_at (high)") {
		t.Errorf("the table does not count what was left:\n%s", md)
	}
	section := mdSection(t, md, "## Not fixed: below high (2)")
	for _, want := range []string{"[i2] (bug, medium)", "beta", "[i3] (bug, low)", "gamma", "open when they were last reported", "not checked again"} {
		if !strings.Contains(section, want) {
			t.Errorf("the section lacks %q:\n%s", want, section)
		}
	}
	if strings.Contains(section, "alpha") {
		t.Errorf("a fixed issue is listed as not fixed:\n%s", section)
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
			// Each session reports itself, not the round so far.
			var sessions []string
			for _, ev := range f.journal() {
				if ev.Type == model.EvFixFinished {
					var s model.JournalFixFinished
					payload(t, []model.JournalEvent{ev}, model.EvFixFinished, &s)
					sessions = append(sessions, fmt.Sprintf("%d issue: %d fixed, %d rejected, %d undecided", s.Issues, s.Fixed, s.Rejected, s.Undecided))
				}
			}
			if want := []string{"1 issue: 0 fixed, 0 rejected, 1 undecided", "1 issue: 1 fixed, 0 rejected, 0 undecided"}; !slices.Equal(sessions, want) {
				t.Errorf("journaled sessions = %q, want %q", sessions, want)
			}
			md := f.summaryMD()
			if !strings.Contains(md, "1 for you to decide") {
				t.Errorf("the table does not count the decision:\n%s", md)
			}
			section := mdSection(t, md, "## Needs your decision (1)")
			for _, want := range []string{"[i1] (bug, high)", "unbounded read", why} {
				if !strings.Contains(section, want) {
					t.Errorf("the decision's section lacks %q:\n%s", want, section)
				}
			}
			if strings.Contains(section, "alpha") {
				t.Errorf("a fixed issue is listed as waiting for a decision:\n%s", section)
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
		{"critical", "high", model.TermConverged, model.TermNeedsDecision},
		{"critical", "medium", model.TermConverged, model.TermConverged},
		{"low", "medium", model.TermConverged, model.TermNeedsDecision},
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
	for name, task := range map[string]string{
		"never":                 "",
		"only without findings": "{{if not .Findings}}{{.Task}}{{end}}",
		"not in the correction": "{{if not .Verification}}{{.Task}}{{end}}",
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, config.Loop{MaxIterations: 1, CleanRoundsToStop: 1})
			f.withTask()
			if err := os.WriteFile(f.cfg.Roles.Coder.Prompt, []byte(task+"{{.Findings}}\n{{.OutputContract}}"), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := New(&config.Loaded{Config: f.cfg}, t.Logf)
			if err == nil || !strings.Contains(err.Error(), "roles.coder.prompt") {
				t.Fatalf("err = %v, want a refusal naming the coder prompt", err)
			}
		})
	}
}

// What the startup check cannot foresee is caught before the coder is started.
func TestACoderIsNotStartedWithoutTheTask(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 3, CleanRoundsToStop: 1})
	f.withTask()
	if err := os.WriteFile(f.cfg.Roles.Coder.Prompt, []byte("{{if lt .Round 2}}{{.Task}}{{end}}{{.Findings}}\n{{.OutputContract}}"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.respond(1, reports("high alpha"))
	f.editRepoOn(2)
	f.respond(2, answers("i1", "fixed", "done"))
	f.respond(3, reports("high beta"))
	_, err := f.orchestrator().Run(t.Context())
	if err == nil || !strings.Contains(err.Error(), "left the task out") {
		t.Fatalf("Run() = %v, want a refusal", err)
	}
	if n := f.invocations(); n != 3 {
		t.Errorf("%d invocation(s), want 3: the second coder session must not start", n)
	}
}

// The coder can find out only in the correction that passing the gate takes more than
// the task asks for. Its answer then replaces the fix it reported first, whether it put
// the tree back or left its edits there.
func TestACorrectionCanLeaveTheIssueForADecision(t *testing.T) {
	for name, tc := range map[string]struct {
		side    string
		stashed bool
	}{
		"edits left":     {"", true},
		"edits reverted": {"git checkout -- . && rm -f broken.txt", false},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, config.Loop{MaxIterations: 3, CleanRoundsToStop: 1})
			f.withTask()
			f.verifyGate(config.VerifyMustPass, "broken.txt")
			before := f.commitCount()
			f.respond(1, reports("high alpha"))
			f.breakBuildOn(2, "broken.txt")
			f.respond(2, answers("i1", "fixed", "done"))
			testfixture.WriteSide(t, f.respDir, 3, fmt.Sprintf("#!/bin/sh\ncd '%s'\n%s\n", f.repo, tc.side))
			f.respond(3, answers("i1", "needs_decision", "needs a new option"))
			f.respond(4, reports())
			o, logs := f.capturingOrchestrator()
			sum, err := o.Run(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if sum.Termination != model.TermNeedsDecision {
				t.Errorf("termination = %s, want needs-decision", sum.Termination)
			}
			if r := sum.Rounds[0]; r.Fixed != 0 || r.Undecided != 1 {
				t.Errorf("round 1: fixed %d, undecided %d; want 0, 1", r.Fixed, r.Undecided)
			}
			if open := sum.OpenDecisions(); len(open) != 1 || open[0].VerdictDetail != "needs a new option" {
				t.Errorf("open decisions = %+v, want i1 with the correction's words", open)
			}
			if got := f.commitCount(); got != before {
				t.Errorf("%d commit(s), had %d: an undecided fix was committed", got, before)
			}
			if got := len(sum.Rounds[0].StashedRejects) == 1; got != tc.stashed {
				t.Errorf("stashed = %v, want %v", got, tc.stashed)
			}
			if !strings.Contains(logs(), "FIX i1  not fixed: it needs your decision") {
				t.Errorf("the log does not say why nothing was committed:\n%s", logs())
			}
		})
	}
}

// Below the floor a decision does not hold the run up, and it is not a rejection
// either: the next round says whether the work is clean.
func TestARoundOfOnlyDecisionsBelowTheFloorGoesOn(t *testing.T) {
	for name, second := range map[string]string{
		"reported again": reports("medium alpha"),
		"not reported":   reports(),
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, config.Loop{MaxIterations: 5, CleanRoundsToStop: 1, FixAt: "high"})
			f.withTask()
			f.respond(1, reports("medium alpha"))
			f.respond(2, answers("i1", "needs_decision", "needs a new flag"))
			f.respond(3, second)
			sum, err := f.orchestrator().Run(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if n := f.invocations(); n != 3 || sum.Termination != model.TermConverged {
				t.Errorf("%d invocation(s), %s; want 3 and converged", n, sum.Termination)
			}
			if s := mdSection(t, f.summaryMD(), "## Needs your decision (1)"); !strings.Contains(s, "needs a new flag") {
				t.Errorf("the decision is not listed:\n%s", s)
			}
		})
	}
}

// What counts is how severe the problem is now. After a fix that is the new reading;
// an issue nobody has fixed keeps its worst one, so a milder reviewer cannot drop it.
func TestTheFloorReadsTheSeverityTheFixLeft(t *testing.T) {
	t.Run("fixed, then milder", func(t *testing.T) {
		f := newFixture(t, config.Loop{MaxIterations: 5, CleanRoundsToStop: 1, FixAt: "high"})
		f.respond(1, reports("high alpha"))
		f.editRepoOn(2)
		f.respond(2, answers("i1", "fixed", "done"))
		f.respond(3, reports("medium alpha"))
		sum, err := f.orchestrator().Run(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if n := f.invocations(); n != 3 || sum.Termination != model.TermConverged {
			t.Errorf("%d invocation(s), %s; want 3 and converged", n, sum.Termination)
		}
		md := f.summaryMD()
		if s := mdSection(t, md, "## Not fixed: below high (1)"); !strings.Contains(s, "[i1] (bug, medium)") {
			t.Errorf("not listed as the medium it is now:\n%s", s)
		}
		if !strings.Contains(md, "left unresolved: 1 medium") {
			t.Errorf("the table and the list disagree on the severity:\n%s", md)
		}
	})
	t.Run("never fixed, then milder", func(t *testing.T) {
		f := newFixture(t, config.Loop{MaxIterations: 5, CleanRoundsToStop: 1, FixAt: "high", MaxFindingsPerRound: 1})
		f.respond(1, reports("critical alpha", "high beta"))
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
	})
}

// The floor runs before the cap. A medium the cap deferred in round 1 outranks a fresh
// high by its age, and would take the only slot just to be withheld.
func TestAWithheldIssueTakesNoSlotFromTheCap(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 5, CleanRoundsToStop: 1, FixAt: "high", MaxFindingsPerRound: 1})
	f.respond(1, reports("high alpha", "medium beta"))
	f.editRepoOn(2)
	f.respond(2, answers("i1", "fixed", "done"))
	f.respond(3, reports("medium beta", "high gamma"))
	f.editRepoOn(4)
	f.respond(4, answers("i3", "fixed", "done"))
	f.respond(5, reports())
	sum, err := f.orchestrator().Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := issueStatus(t, sum.Rounds[0], "i2"); got != model.VerdictDeferred {
		t.Fatalf("the medium of round 1 is %s, want deferred by the cap", got)
	}
	if beta, gamma := issueStatus(t, sum.Rounds[1], "i2"), issueStatus(t, sum.Rounds[1], "i3"); beta != model.VerdictBelowFloor || gamma != model.VerdictFixed {
		t.Errorf("round 2: the medium is %s and the high is %s, want below_floor and fixed", beta, gamma)
	}
}

// A stop while the open issues are being logged comes before the squash, so the run
// must not say it finished.
func TestAStopWhileReportingOpenIssuesIsAnInterruption(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 5, CleanRoundsToStop: 1, FixAt: "high", CommitPolicy: config.CommitPerRun})
	f.respond(1, reports("medium alpha"))
	f.editRepoOn(2)
	f.respond(2, answers("i1", "fixed", "done"))
	f.respond(3, reports("medium beta"))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	o, err := New(&config.Loaded{Config: f.cfg, Source: config.Source{Config: "test.yaml"}}, func(format string, _ ...any) {
		if strings.Contains(format, "were not fixed; the summary lists them") {
			cancel()
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	sum, err := o.Run(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if sum.Termination != model.TermInterrupted || sum.LoopTermination != model.TermConverged {
		t.Errorf("termination = %s after %s, want interrupted after converged", sum.Termination, sum.LoopTermination)
	}
}

// The log and the commit message mask a secret even where making the text safe for a
// forge would have broken it up.
func TestFlattenFieldMasksASecretBeforeBreakingReferences(t *testing.T) {
	secret := "abc#12345678"
	got := flattenField("the config has password=" + secret + ", see #12")
	if strings.Contains(got, "12345678") || !strings.Contains(got, "# 12") {
		t.Errorf("flattenField() = %q, want the secret masked and the reference still broken", got)
	}
}

// A decision below the floor does not hold the run up, and it does not clear it either:
// the coder rejected a high finding and nothing was committed, which is all-rejected
// with the decision beside it or without.
func TestADecisionBelowTheFloorDoesNotHideARejection(t *testing.T) {
	for name, with := range map[string]bool{"with a decision": true, "without": false} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, config.Loop{MaxIterations: 5, CleanRoundsToStop: 1, FixAt: "high"})
			f.withTask()
			findings := []string{"high alpha"}
			if with {
				findings = append(findings, "medium beta")
			}
			f.respond(1, reports(findings...))
			f.respond(2, answers("i1", "rejected", "not a defect"))
			f.respond(3, answers("i2", "needs_decision", "needs a new flag"))
			f.respond(4, reports())
			sum, err := f.orchestrator().Run(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if sum.Termination != model.TermAllRejected || model.ExitCodeFor(sum) != 3 {
				t.Errorf("termination = %s (exit %d), want all-rejected (exit 3)", sum.Termination, model.ExitCodeFor(sum))
			}
			if got := len(sum.OpenDecisions()) == 1; got != with {
				t.Errorf("decision listed = %v, want %v", got, with)
			}
		})
	}
}

// Under a floor a round that only repeats a rejected high is not a clean one.
func TestARepeatedRejectedHighIsNotACleanRoundUnderAFloor(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 5, CleanRoundsToStop: 1, FixAt: "high"})
	f.respond(1, reports("high alpha", "medium beta"))
	f.respond(2, answers("i1", "rejected", "not a defect"))
	f.editRepoOn(3)
	f.respond(3, answers("i2", "fixed", "done"))
	f.respond(4, reports("high alpha"))
	sum, err := f.orchestrator().Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if n := f.invocations(); n != 4 || sum.Termination != model.TermAllRejected {
		t.Errorf("%d invocation(s), %s; want 4 and all-rejected", n, sum.Termination)
	}
}

// -review-only over a fix config previews it, and only the coder of that config reads
// the task. The run starts and says that nothing in it checks the task.
func TestReviewOnlyOverAFixConfigWithATaskWarns(t *testing.T) {
	for name, tc := range map[string]struct {
		flag     bool   // -review-only was typed
		coder    string // the coder prompt; empty = the config has no coder
		wantFail bool
	}{
		"a fix config":               {true, "{{.Task}}{{.Findings}}{{.OutputContract}}", false},
		"its coder ignores the task": {true, "{{.Findings}}{{.OutputContract}}", true},
		"no coder at all":            {true, "", true},
		"review_only in the config":  {false, "{{.Task}}{{.Findings}}{{.OutputContract}}", true},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t, config.Loop{MaxIterations: 1, ReviewOnly: true})
			f.withTask()
			if tc.coder == "" {
				f.cfg.Roles.Coder = config.RoleRef{}
			} else if err := os.WriteFile(f.cfg.Roles.Coder.Prompt, []byte(tc.coder), 0o600); err != nil {
				t.Fatal(err)
			}
			var logs strings.Builder
			_, err := New(&config.Loaded{Config: f.cfg, Overrides: config.Overrides{ReviewOnly: tc.flag}},
				func(format string, a ...any) { fmt.Fprintf(&logs, format+"\n", a...) })
			if tc.wantFail {
				if err == nil || !strings.Contains(err.Error(), "nothing would check it") {
					t.Fatalf("err = %v, want a refusal", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(logs.String(), "WARNING: nothing in this review checks target.task") {
				t.Errorf("no warning in the log:\n%s", logs.String())
			}
		})
	}
}

// The correction repaired the build, said that the rest needs a decision, and then
// exited nonzero. The gate passes, and the answer still counts.
func TestACorrectionsDecisionSurvivesANonzeroExit(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 3, CleanRoundsToStop: 1})
	f.withTask()
	f.verifyGate(config.VerifyMustPass, "broken.txt")
	before := f.commitCount()
	f.respond(1, reports("high alpha"))
	f.breakBuildOn(2, "broken.txt")
	f.respond(2, answers("i1", "fixed", "done"))
	// The side script prints the answer; with no resp-3 the mock's own cat then fails.
	testfixture.WriteSide(t, f.respDir, 3, fmt.Sprintf("#!/bin/sh\nrm -f '%s'\ncat <<'EOF'\n%s\nEOF\n",
		filepath.Join(f.repo, "broken.txt"), answers("i1", "needs_decision", "needs a new option")))
	f.respond(4, reports())
	o, logs := f.capturingOrchestrator()
	sum, err := o.Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logs(), "verification-correction attempt failed") {
		t.Fatalf("the correction did not exit nonzero, so this proves nothing:\n%s", logs())
	}
	if sum.Termination != model.TermNeedsDecision || sum.Rounds[0].Fixed != 0 {
		t.Errorf("termination = %s with %d fixed, want needs-decision with none", sum.Termination, sum.Rounds[0].Fixed)
	}
	if got := f.commitCount(); got != before {
		t.Errorf("%d commit(s), had %d: an undecided fix was committed", got, before)
	}
	if p := f.coderPrompt(1); strings.Count(p, "> - AC1 newest first") != 2 {
		t.Errorf("the fix and its correction must both be shown the task:\n%s", p)
	}
}

// A high issue nobody settled is not below the floor, and a later round with only
// mediums ends the run all the same. The final lists must name it.
func TestAnUnsettledHighIsNamedInTheFinalLists(t *testing.T) {
	check := func(t *testing.T, f *fixture, id string) {
		t.Helper()
		sum, err := f.orchestrator().Run(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if sum.Termination != model.TermMaxIterations || model.ExitCodeFor(sum) != 2 {
			t.Errorf("termination = %s (exit %d), want max-iterations (exit 2)", sum.Termination, model.ExitCodeFor(sum))
		}
		md := f.summaryMD()
		if s := mdSection(t, md, "## Never settled: high or worse (1)"); !strings.Contains(s, "["+id+"] (bug, high)") {
			t.Errorf("the section does not name %s:\n%s", id, s)
		}
		if !strings.Contains(md, "never settled") {
			t.Errorf("the table does not mention it:\n%s", md)
		}
		if s := mdSection(t, md, "## Not fixed: below high (1)"); strings.Contains(s, "["+id+"]") {
			t.Errorf("%s is listed as below the floor:\n%s", id, s)
		}
	}
	t.Run("deferred by the cap", func(t *testing.T) {
		f := newFixture(t, config.Loop{MaxIterations: 5, CleanRoundsToStop: 1, FixAt: "high", MaxFindingsPerRound: 1})
		f.respond(1, reports("critical alpha", "high beta"))
		f.editRepoOn(2)
		f.respond(2, answers("i1", "fixed", "done"))
		f.respond(3, reports("medium gamma"))
		check(t, f, "i2")
	})
	t.Run("reopened by the gate", func(t *testing.T) {
		f := newFixture(t, config.Loop{MaxIterations: 5, CleanRoundsToStop: 1, FixAt: "high"})
		f.verifyGate(config.VerifyMustPass, "broken.txt")
		f.respond(1, reports("high alpha"))
		f.breakBuildOn(2, "broken.txt")
		f.respond(2, answers("i1", "fixed", "done"))
		testfixture.WriteSide(t, f.respDir, 3, fmt.Sprintf("#!/bin/sh\ncd '%s'\ngit checkout -- . && rm -f broken.txt\n", f.repo))
		f.respond(3, answers("i1", "fixed", "reverted"))
		f.respond(4, reports("medium gamma"))
		check(t, f, "i1")
	})
}

// A medium that waits for a decision comes back as high: it now holds the run up.
func TestADecisionThatBecameMoreSevereHoldsTheRun(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 5, CleanRoundsToStop: 1, FixAt: "high"})
	f.withTask()
	history := "{{.Prelude}}\n{{.History}}\n{{.OutputContract}}"
	if err := os.WriteFile(f.cfg.Roles.Review.Prompts[0].Prompt, []byte(history), 0o600); err != nil {
		t.Fatal(err)
	}
	f.respond(1, reports("medium alpha"))
	f.respond(2, answers("i1", "needs_decision", "needs a new flag"))
	f.respond(3, reports("high alpha"))
	sum, err := f.orchestrator().Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if n := f.invocations(); n != 3 || sum.Termination != model.TermNeedsDecision {
		t.Errorf("%d invocation(s), %s; want 3 and needs-decision", n, sum.Termination)
	}
	if p := f.reviewPrompt(2); !strings.Contains(p, "NEEDS_DECISION (medium)") || !strings.Contains(p, "only if it is more severe than stated") {
		t.Errorf("round 2 was not told when to report it again:\n%s", p)
	}
}

// The loop's own outcome is settled before the closing phase, so a phase that is cut
// short keeps "needs-decision" and not "converged" as what the loop reached.
func TestAnInterruptedClosingPhaseKeepsTheDecisionAsTheLoopsOutcome(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 5, CleanRoundsToStop: 1})
	f.withTask()
	f.finalLens()
	f.respond(1, reports("high alpha"))
	f.respond(2, answers("i1", "needs_decision", "needs a new flag"))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	o, rec := f.recordingOrchestrator()
	rec.onPhase = func(string) {
		if f.invocations() == 2 { // the loop is done; this block opens the closing phase
			cancel()
		}
	}
	f.respond(3, reports())
	sum, _ := o.Run(ctx) // the closing pass may report the cancellation as its error
	if sum.LoopTermination != model.TermNeedsDecision {
		t.Errorf("loop outcome = %q (run %s), want needs-decision", sum.LoopTermination, sum.Termination)
	}
}

// One run must not call an issue high in one list and medium in another.
func TestAFloorRunShowsOneSeverityPerIssue(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 5, CleanRoundsToStop: 1, FixAt: "medium"})
	f.respond(1, reports("critical alpha"))
	f.editRepoOn(2)
	f.respond(2, answers("i1", "fixed", "done"))
	f.respond(3, reports("medium alpha"))
	f.editRepoOn(4)
	f.respond(4, answers("i1", "fixed", "done"))
	f.respond(5, reports())
	if _, err := f.orchestrator().Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	_, round2, _ := strings.Cut(f.summaryMD(), "## Round 2")
	if !strings.Contains(round2, "- **FIXED** [i1] (bug, medium)") || strings.Contains(round2, "critical") {
		t.Errorf("round 2 does not show the severity the floor used:\n%s", round2)
	}
}

// Issues the cap held back and no later round reported: the run is not converged, with a
// floor or without one, unless the closing round still settles them.
func TestAnIssueTheCapLeftBehindHoldsTheRun(t *testing.T) {
	left := func(t *testing.T, floor string) *fixture {
		t.Helper()
		f := newFixture(t, config.Loop{MaxIterations: 5, CleanRoundsToStop: 1, FixAt: floor, MaxFindingsPerRound: 1})
		f.respond(1, reports("critical alpha", "high beta"))
		f.editRepoOn(2)
		f.respond(2, answers("i1", "fixed", "done"))
		f.respond(3, reports())
		return f
	}
	ends := func(t *testing.T, f *fixture, want string, exit int) {
		t.Helper()
		sum, err := f.orchestrator().Run(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		if sum.Termination != want || model.ExitCodeFor(sum) != exit {
			t.Errorf("termination = %s (exit %d), want %s (exit %d)", sum.Termination, model.ExitCodeFor(sum), want, exit)
		}
	}
	for _, floor := range []string{"", "high"} {
		t.Run("settled in the closing round, floor "+floor, func(t *testing.T) {
			f := left(t, floor)
			f.finalLens()
			f.respond(4, reports("high beta"))
			f.editRepoOn(5)
			f.respond(5, answers("i2", "fixed", "done"))
			f.respond(6, reports())
			ends(t, f, model.TermConverged, 0)
		})
		t.Run("not settled, floor "+floor, func(t *testing.T) {
			ends(t, left(t, floor), model.TermMaxIterations, 2)
		})
	}
	t.Run("the reports name it without a floor", func(t *testing.T) {
		f := left(t, "")
		o, logs := f.capturingOrchestrator()
		if _, err := o.Run(t.Context()); err != nil {
			t.Fatal(err)
		}
		if s := mdSection(t, f.summaryMD(), "## Never settled (1)"); !strings.Contains(s, "[i2] (bug, high)") {
			t.Errorf("the section does not name i2:\n%s", s)
		}
		if l := logs(); !strings.Contains(l, "but 1 issue(s) were never settled: i2;") || strings.Contains(l, "fix_at") {
			t.Errorf("the log does not say why the run is not converged:\n%s", l)
		}
	})
}
