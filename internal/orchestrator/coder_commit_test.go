package orchestrator

import (
	"strings"
	"testing"

	"github.com/dsaiko/fixpoint/internal/config"
	"github.com/dsaiko/fixpoint/internal/model"
)

// A coder that commits its own work must not get it past the gate or out of the
// record: the commit is taken back and lands as part of fixpoint's own.
func TestCoderCommitIsTakenBackIntoTheRoundCommit(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 1})
	f.respond(1, reviewResponse(t, aFinding("bug")))
	f.writeSide("cd '" + f.repo + "' && echo x > sneaky.txt && git add sneaky.txt && git commit -qm 'coder own commit' && echo fix >> main.go\n")
	f.respond(2, fixResponse(t, model.FixResult{ID: "i1", Verdict: "fixed", Detail: "patched"}))
	before := f.commitCount()

	o, logs := f.capturingOrchestrator()
	sum, err := o.Run(t.Context())
	if err != nil {
		t.Fatalf("Run() err = %v", err)
	}
	if got := f.commitCount() - before; got != 1 {
		t.Errorf("run added %d commits, want only fixpoint's own", got)
	}
	files := gitRun(t, f.repo, "show", "--name-only", "--format=", sum.Rounds[0].CommitSHA)
	for _, want := range []string{"sneaky.txt", "main.go"} {
		if !strings.Contains(files, want) {
			t.Errorf("the round commit lacks %s:\n%s", want, files)
		}
	}
	if !strings.Contains(logs(), "committed its own work") {
		t.Error("the operator was not told that the coder committed")
	}
}

// With no common base there is nothing safe to reset to: the run stops and leaves
// the repository for a human.
func TestCoderThatSwitchesBranchesStopsTheRun(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 1})
	f.respond(1, reviewResponse(t, aFinding("bug")))
	f.writeSide("cd '" + f.repo + "' && git checkout -q -b elsewhere && echo fix >> main.go && git commit -qam moved\n")
	f.respond(2, fixResponse(t, model.FixResult{ID: "i1", Verdict: "fixed", Detail: "patched"}))

	_, err := f.orchestrator().Run(t.Context())
	if err == nil || !strings.Contains(err.Error(), "switched HEAD") {
		t.Fatalf("Run() err = %v, want the switched branch reported", err)
	}
	if got := gitRun(t, f.repo, "log", "-1", "--format=%s", "elsewhere"); strings.TrimSpace(got) != "moved" {
		t.Errorf("the coder's branch was reset: tip is %q", got)
	}
}

// Only the implement pipeline honors plan-only, so only there may it lift the gate.
func TestPlanOnlyDoesNotLiftTheTrustGateOfAFixRun(t *testing.T) {
	f := newFixture(t, config.Loop{MaxIterations: 1})
	o := f.orchestrator()
	o.cfg.Loop.TrustedTarget = false
	o.cfg.Loop.AllowUntrustedFix = false
	o.cfg.Implement.PlanOnly = true
	if err := o.checkFixTrust(); err == nil {
		t.Error("checkFixTrust() = nil for a fix run with plan-only, want the trust refusal")
	}
}
