package orchestrator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dsaiko/fixpoint/internal/config"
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
