package orchestrator

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/dsaiko/fixpoint/internal/config"
	"github.com/dsaiko/fixpoint/internal/model"
	"github.com/dsaiko/fixpoint/internal/prompt"
)

const taskLensBody = "{{.Prelude}}\n{{.Task}}\n{{.OutputContract}}"

// taskFixture is a review-only git-diff run with one lens, whose template is body.
func taskFixture(t *testing.T, body string) *fixture {
	t.Helper()
	f := newFixture(t, config.Loop{MaxIterations: 1, ReviewOnly: true})
	f.cfg.Target.Mode = config.ModeGitDiff
	f.cfg.Target.BaseRef = "HEAD"
	f.cfg.Target.Task = "TASK.md"
	if err := os.WriteFile(f.cfg.Roles.Review.Prompts[0].Prompt, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f *fixture) writeTask(body string) {
	f.t.Helper()
	if err := os.WriteFile(filepath.Join(f.repo, "TASK.md"), []byte(body), 0o600); err != nil {
		f.t.Fatal(err)
	}
}

// A review that lost its task would report nothing unmet and approve. So no entry
// point gets past a missing one, and none of them pays an agent to find out.
func TestAMissingTaskStopsEveryEntryPointBeforeAnyAgent(t *testing.T) {
	for name, call := range map[string]func(*Orchestrator) error{
		"run":         func(o *Orchestrator) error { _, err := o.Run(t.Context()); return err },
		"-check":      func(o *Orchestrator) error { return o.PreflightGuardsNoAgent(t.Context()) },
		"-check-live": func(o *Orchestrator) error { return o.Ping(t.Context()) },
	} {
		t.Run(name, func(t *testing.T) {
			f := taskFixture(t, taskLensBody)
			f.respond(1, `<review>{"findings": []}</review>`)
			err := call(f.orchestrator())
			if err == nil || !strings.Contains(err.Error(), "there is no task file") {
				t.Fatalf("err = %v, want a refusal naming the missing task", err)
			}
			if n := f.invocations(); n != 0 {
				t.Errorf("%d agent invocation(s) were paid for before the refusal", n)
			}
		})
	}
}

func TestARunWithoutATaskCarriesNoVerdict(t *testing.T) {
	f := taskFixture(t, taskLensBody)
	sum, err := f.orchestrator().Run(t.Context())
	if err == nil {
		t.Fatal("a run without its task succeeded")
	}
	if sum != nil && sum.Verdict != nil {
		t.Errorf("a run without its task ended in a verdict: %+v", sum.Verdict)
	}
}

func TestTheTaskReachesTheLensQuotedAndNamed(t *testing.T) {
	f := taskFixture(t, taskLensBody)
	f.writeTask("- AC1 newest first\n")
	f.respond(1, `<review>{"findings": []}</review>`)
	o, logs := f.capturingOrchestrator()
	if _, err := o.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	dir := strings.NewReplacer("{timestamp}", "*", "{round}", "*").Replace(f.cfg.Logs.Dir)
	names, err := filepath.Glob(filepath.Join(dir, "review-*.prompt"))
	if err != nil || len(names) != 1 {
		t.Fatalf("review prompts = %v, %v, want one", names, err)
	}
	b, err := os.ReadFile(names[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "## The task (`TASK.md`)") || !strings.Contains(string(b), "> - AC1 newest first") {
		t.Errorf("the lens did not get the quoted task:\n%s", b)
	}
	if n := strings.Count(logs(), "task: TASK.md"); n != 1 {
		t.Errorf("the log names the task file %d times, want once:\n%s", n, logs())
	}
}

// The task is what the run's own work is judged by, so an edit made after the start
// does not move it.
func TestTheTaskIsPinnedAtStartup(t *testing.T) {
	f := taskFixture(t, taskLensBody)
	f.writeTask("- AC1 newest first\n")
	o := f.orchestrator()
	if err := o.PreflightGuardsNoAgent(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.writeTask("- AC1 anything goes\n")
	if err := o.recheckPreflightGuards(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(o.task, "newest first") {
		t.Errorf("the task moved under the run: %q", o.task)
	}
}

// Either half alone is a check that looks configured and never happens.
func TestTaskAndTaskLensMustComeTogether(t *testing.T) {
	for name, tc := range map[string]struct{ body, task, wantErr string }{
		"both":              {taskLensBody, "TASK.md", ""},
		"neither":           {"{{.Prelude}}", "", ""},
		"lens without task": {taskLensBody, "", "this config names none"},
		"task without lens": {"{{.Prelude}}", "TASK.md", "no lens in roles.review.prompts uses"},
		"mention only":      {"{{.Prelude}}{{/* .Task */}}", "TASK.md", "no lens in roles.review.prompts uses"},
	} {
		t.Run(name, func(t *testing.T) {
			f := taskFixture(t, tc.body)
			f.cfg.Target.Task = tc.task
			_, err := New(&config.Loaded{Config: f.cfg, Source: config.Source{Config: "test.yaml"}}, t.Logf)
			switch {
			case tc.wantErr == "" && err != nil:
				t.Fatalf("New() = %v, want nil", err)
			case tc.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tc.wantErr)):
				t.Fatalf("New() = %v, want error containing %q", err, tc.wantErr)
			}
		})
	}
}

// shippedTaskRun loads the shipped review-task with its real prompts and only the
// agents replaced. The mock answers by the prompt it gets, because the lenses run in
// parallel. The acceptance lens, and only it, reports a point when unmet is set, and
// only if the quoted task reached it.
func shippedTaskRun(t *testing.T, unmet bool) (*model.RunSummary, string) {
	t.Helper()
	f := newFixture(t, config.Loop{MaxIterations: 1})
	f.writeTask("# Prune\n\n## Done when\n- AC1 newest first\n- AC2 never deletes a pinned note\n")
	if err := os.WriteFile(filepath.Join(f.repo, "main.go"), []byte("package main\n\nfunc prune() {}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	findings := "[]"
	if unmet {
		findings = `[{"category":"acceptance","severity":"high","file":"main.go","line":3,` +
			`"title":"AC2 not met: prune deletes pinned notes","description":"d","suggestion":"s"}]`
	}
	script := filepath.Join(f.respDir, "by-prompt.sh")
	body := `#!/bin/sh
p=$(cat)
has() { printf '%s' "$p" | grep -qF -- "$1"; }
if has '"positions": ['; then
  echo '<review>{"positions":[{"issue":"i1","position":"maintain","evidence":"main.go:3"}]}</review>'
elif has '"verdicts": ['; then
  echo '<review>{"verdicts":[{"issue":"i1","verdict":"keep","reason":"main.go:3"}]}</review>'
elif has 'You check ONLY whether the change does what its task asks' && has '> - AC2 never deletes a pinned note'; then
  echo '<review>{"findings":` + findings + `}</review>'
else
  echo '<review>{"findings":[]}</review>'
fi
`
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}

	l, err := config.LoadBundle(&config.Resolver{Bundles: []string{"../../config"}}, "review-task", f.repo, config.Overrides{})
	if err != nil {
		t.Fatal(err)
	}
	noPing := false
	l.Config.PingAgents = &noPing
	l.Config.Target.Path = f.repo
	l.Config.Target.BaseRef = "HEAD"
	l.Config.Logs.Dir = f.cfg.Logs.Dir
	for name, a := range l.Config.Agents {
		l.Config.Agents[name] = config.Agent{Command: []string{script}, PromptVia: "stdin", Timeout: config.Duration(time.Minute), CanEdit: a.CanEdit}
	}
	o, err := New(l, t.Logf)
	if err != nil {
		t.Fatal(err)
	}
	sum, err := o.Run(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return sum, strings.NewReplacer("{timestamp}", "*", "{round}", "*").Replace(f.cfg.Logs.Dir)
}

func readPrompts(t *testing.T, pattern string) []string {
	t.Helper()
	names, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]string, 0, len(names))
	for _, n := range names {
		b, err := os.ReadFile(n)
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, string(b))
	}
	return out
}

// The shipped file, its real lens and its real refute and judge prompts.
func TestShippedReviewTaskBlocksOnAnUnmetPoint(t *testing.T) {
	sum, dir := shippedTaskRun(t, true)
	if got := model.ExitCodeFor(sum); got != model.ExitChangesRequested {
		t.Errorf("exit = %d, want %d for an unmet point (verdict %+v)", got, model.ExitChangesRequested, sum.Verdict)
	}
	// The two passes that can delete the finding are shown what it is about, quoted,
	// with the rule. That a real model obeys the rule is not something a mock can show.
	for _, role := range []string{"refute", "judge"} {
		prompts := readPrompts(t, filepath.Join(dir, role+"-*.prompt"))
		if len(prompts) == 0 {
			t.Errorf("no %s prompt was written", role)
		}
		for _, p := range prompts {
			for _, want := range []string{"## The task (`TASK.md`)", "> - AC2 never deletes a pinned note", "does not override the task"} {
				if !strings.Contains(strings.Join(strings.Fields(p), " "), want) {
					t.Errorf("the %s prompt lacks %q", role, want)
				}
			}
		}
	}
}

func TestShippedReviewTaskApprovesACleanReview(t *testing.T) {
	sum, _ := shippedTaskRun(t, false)
	if got := model.ExitCodeFor(sum); got != 0 {
		t.Errorf("exit = %d, want 0 for a clean review (verdict %+v)", got, sum.Verdict)
	}
}

// Without a task the refuters and the judge must get exactly the prompt they got before
// tasks existed: everything the task added sits inside a conditional block, and the
// blocks leave nothing behind, not even a blank line.
func TestRefuteAndJudgePromptsAreUnchangedWithoutATask(t *testing.T) {
	block := regexp.MustCompile(`(?s)\{\{if \.Task\}\}.*?\{\{end\}\}`)
	for name, data := range map[string]any{
		"refute.md": prompt.RefuteData{Prelude: "PRELUDE\n", Canonical: "CANONICAL\n", OutputContract: "CONTRACT\n"},
		"judge.md":  prompt.JudgeData{Prelude: "PRELUDE\n", Canonical: "CANONICAL\n", OutputContract: "CONTRACT\n"},
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join("..", "..", "config", "prompts", name)
			src, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if n := len(block.FindAll(src, -1)); n != 2 {
				t.Fatalf("found %d {{if .Task}} blocks, want the task and its rule", n)
			}
			tmpl, err := prompt.Load(path)
			if err != nil {
				t.Fatal(err)
			}
			got, err := prompt.Render(tmpl, data)
			if err != nil {
				t.Fatal(err)
			}
			want := strings.NewReplacer("{{.Prelude}}", "PRELUDE\n", "{{.Canonical}}", "CANONICAL\n",
				"{{.OutputContract}}", "CONTRACT\n").Replace(string(block.ReplaceAll(src, nil)))
			if got != want {
				t.Errorf("the prompt without a task changed:\n%s\nwant:\n%s", got, want)
			}
			// The comparison above cannot see a newline left outside a block, so the two
			// places the blocks sit in are checked as they were before.
			if !strings.Contains(got, "PRELUDE\n\n## Your pass") || strings.Contains(got, "\n\n\n") {
				t.Errorf("a {{if .Task}} block leaves a blank line behind:\n%s", got)
			}
		})
	}
}

func TestAPromptThatHidesTheTaskIsWarnedAbout(t *testing.T) {
	for name, tc := range map[string]struct {
		task, body string
		want       bool
	}{
		"leaves it out": {"TASK.md", "{{.Prelude}}{{.Canonical}}{{.OutputContract}}", true},
		"shows it":      {"TASK.md", "{{.Prelude}}{{.Task}}{{.Canonical}}{{.OutputContract}}", false},
		"no task":       {"", "{{.Prelude}}{{.Canonical}}{{.OutputContract}}", false},
	} {
		t.Run(name, func(t *testing.T) {
			lens := taskLensBody
			if tc.task == "" {
				lens = "{{.Prelude}}\n{{.OutputContract}}"
			}
			f := taskFixture(t, lens)
			f.cfg.Target.Task = tc.task
			own := filepath.Join(t.TempDir(), "own-refute.md")
			if err := os.WriteFile(own, []byte(tc.body), 0o600); err != nil {
				t.Fatal(err)
			}
			f.cfg.Review.Refute, f.cfg.Review.RefutePath = own, own
			_, logs := f.capturingOrchestrator()
			if got := strings.Contains(logs(), "does not use {{.Task}}"); got != tc.want {
				t.Errorf("warned = %v, want %v; log:\n%s", got, tc.want, logs())
			}
		})
	}
}

// A quorum counts agents, not what they looked at: two of three can finish while the one
// that had the task lens did not, and then nobody checked the change against the task.
func TestAnUncheckedTaskIsNotApproved(t *testing.T) {
	const taskLens, plainLens = "acceptance", "bugs"
	type seat struct {
		agent, lens string
		advisory    bool
	}
	plain := []seat{{agent: "a", lens: plainLens}, {agent: "b", lens: plainLens}}
	for name, tc := range map[string]struct {
		seats  []seat
		noTask bool
		want   int
	}{
		"its only reviewer failed":           {seats: append([]seat{{agent: "dead", lens: taskLens}}, plain...), want: model.ExitInconclusive},
		"another reviewer completed it":      {seats: append([]seat{{agent: "dead", lens: taskLens}, {agent: "a", lens: taskLens}}, plain...)},
		"one of two task lenses was lost":    {seats: append([]seat{{agent: "dead", lens: taskLens}, {agent: "a", lens: "acceptance-api"}}, plain...), want: model.ExitInconclusive},
		"an advisory lens gates nothing":     {seats: append([]seat{{agent: "dead", lens: taskLens, advisory: true}, {agent: "a", lens: "acceptance-api"}}, plain...)},
		"a lens that does not read the task": {seats: append([]seat{{agent: "dead", lens: "style"}, {agent: "a", lens: taskLens}}, plain...)},
		"no task":                            {seats: append([]seat{{agent: "dead", lens: "style"}}, plain...), noTask: true},
	} {
		t.Run(name, func(t *testing.T) {
			f := taskFixture(t, taskLensBody)
			f.writeTask("- AC1 newest first\n")
			if tc.noTask {
				f.cfg.Target.Task = ""
			}
			f.cfg.Agents["a"], f.cfg.Agents["b"] = f.cfg.Agents["mock"], f.cfg.Agents["mock"]
			f.cfg.Agents["dead"] = config.Agent{Command: []string{"false"}, PromptVia: "stdin", Timeout: config.Duration(time.Minute)}
			dir := t.TempDir()
			f.cfg.Roles.Review.Prompts = nil
			for _, s := range tc.seats {
				body := "{{.Prelude}}\n{{.OutputContract}}"
				if strings.HasPrefix(s.lens, taskLens) {
					body = taskLensBody
				}
				path := filepath.Join(dir, s.lens+".md")
				if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
				f.cfg.Roles.Review.Prompts = append(f.cfg.Roles.Review.Prompts, config.ReviewLens{Agent: s.agent, Prompt: path, Advisory: s.advisory})
			}
			for i := range tc.seats {
				f.respond(i+1, `<review>{"findings": []}</review>`)
			}
			sum, err := f.orchestrator().Run(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if got := model.ExitCodeFor(sum); got != tc.want {
				t.Errorf("exit = %d, want %d (verdict %+v)", got, tc.want, sum.Verdict)
			}
			if tc.want != 0 && !strings.Contains(strings.Join(sum.Verdict.Reasons, "\n"), "no reviewer completed "+taskLens+",") {
				t.Errorf("the reasons do not name the lens: %q", sum.Verdict.Reasons)
			}
		})
	}
}
