package issue

import (
	"testing"

	"github.com/dsaiko/fixpoint/internal/model"
)

func pointObs(sev, title string, line int) model.Finding {
	return model.Finding{File: "notes.go", Line: line, Severity: sev, Category: "acceptance", Title: title}
}

// Two unmet points share the words "not met" and usually the subject too. Merged,
// one verdict closes both and a point of the task is lost.
func TestAbsorbKeepsDifferentTaskPointsApart(t *testing.T) {
	for name, tc := range map[string][2]string{
		"not met":            {"AC2 not met: Prune deletes too many snapshots", "AC4 not met: Prune deletes pinned snapshots"},
		"not tested":         {"AC2 not tested: Prune deletes too many snapshots", "AC4 not tested: Prune deletes pinned snapshots"},
		"same words":         {"AC2 not met: Prune deletes snapshots", "AC4 not met: Prune deletes snapshots"},
		"spelled apart":      {"AC-2 not met: Prune deletes too many snapshots", "**AC 4** not met: Prune deletes pinned snapshots"},
		"no prefix":          {"2 not met: Prune deletes too many snapshots", "4 not met: Prune deletes pinned snapshots"},
		"a word for a point": {"Point 2 not met: Prune deletes too many snapshots", "Point 4 not met: Prune deletes pinned snapshots"},
		"other prefix":       {"R2 is not met: Prune deletes too many snapshots", "R4 is not met: Prune deletes pinned snapshots"},
		"sub-points":         {"AC2.1 not met: Prune deletes too many snapshots", "AC2.2 not met: Prune deletes pinned snapshots"},
		"two points in one":  {"AC2 and AC4 not met: Prune deletes pinned snapshots", "AC2 not met: Prune deletes too many snapshots"},
	} {
		t.Run(name, func(t *testing.T) {
			// Same line in one round, and moved in a later one: the fingerprint path and
			// the file-and-title path.
			l := NewLedger()
			l.Absorb(1, []model.Finding{pointObs("high", tc[0], 40), pointObs("high", tc[1], 40)})
			if n := len(l.Issues()); n != 2 {
				t.Errorf("one line, one round: %d issue(s), want 2", n)
			}
			l = NewLedger()
			l.Absorb(1, []model.Finding{pointObs("high", tc[0], 40)})
			l.Absorb(2, []model.Finding{pointObs("high", tc[1], 90)})
			if n := len(l.Issues()); n != 2 {
				t.Errorf("later round, moved: %d issue(s), want 2", n)
			}
		})
	}
}

func TestAbsorbStillMergesReportsOfOneTaskPoint(t *testing.T) {
	for name, tc := range map[string][2]string{
		"same point":           {"AC2 not met: Prune deletes too many snapshots", "AC2 not met: Prune deletes too many old snapshots"},
		"spelled apart":        {"AC2 not met: Prune deletes too many snapshots", "[AC-2] not met: Prune deletes too many old snapshots"},
		"point beside no id":   {"AC2 not met: Prune deletes too many snapshots", "Prune deletes too many snapshots"},
		"no id on either side": {"Prune deletes too many snapshots", "Prune deletes too many old snapshots"},
		// Digits that are part of the subject are not a point.
		"digits, no point": {"HTTP2 frames read past the buffer end", "HTTP1 frames read past the buffer end"},
	} {
		t.Run(name, func(t *testing.T) {
			l := NewLedger()
			l.Absorb(1, []model.Finding{pointObs("high", tc[0], 40), pointObs("high", tc[1], 40)})
			l.Absorb(2, []model.Finding{pointObs("high", tc[1], 90)})
			if n := len(l.Issues()); n != 1 {
				t.Errorf("%d issues, want 1", n)
			}
		})
	}
}

// The canonical title is the round's worst reading, which may be one without an id.
// The issue is still about the point its other report named.
func TestATitleWithoutAPointDoesNotBridgeTwoPoints(t *testing.T) {
	l := NewLedger()
	l.Absorb(1, []model.Finding{
		pointObs("high", "AC2 not met: Prune deletes too many snapshots", 40),
		pointObs("critical", "Prune deletes too many snapshots", 40),
		pointObs("high", "AC4 not met: Prune deletes pinned snapshots", 40),
	})
	if n := len(l.Issues()); n != 2 {
		t.Fatalf("%d issue(s), want 2: AC4 was merged into the issue that holds AC2", n)
	}
}

// A rejected point must not swallow another one that is reported under its id.
func TestARejectedPointDoesNotSuppressAnother(t *testing.T) {
	l := NewLedger()
	l.Absorb(1, []model.Finding{pointObs("high", "AC2 not met: Prune deletes too many snapshots", 40)})
	l.Record("i1", model.VerdictRejected, "met")
	other := pointObs("high", "AC4 not met: Prune deletes pinned snapshots", 40)
	other.IssueID = "i1"
	l.Absorb(2, []model.Finding{other})
	if n := len(l.Issues()); n != 2 {
		t.Fatalf("%d issue(s), want 2: AC4 was suppressed by the rejection of AC2", n)
	}
}
