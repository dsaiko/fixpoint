package logstore

import (
	"strings"
	"testing"

	"github.com/dsaiko/fixpoint/internal/model"
)

// A reported title is untrusted text. Escaping turns the tab in "password:<TAB>value"
// into characters the redaction pattern does not know, so the secret has to be masked
// first -- and what is left must still be escaped.
func TestADecideRowIsRedactedAndEscaped(t *testing.T) {
	it := func(id, severity, status, title string) model.Issue {
		return model.Issue{ID: id, Severity: severity, Status: status, Title: title}
	}
	const secret = "hunter2hunter2"
	title := "config has password:\t" + secret + " \x1b[2K"
	sum := &model.RunSummary{FixAt: "high", Termination: model.TermConverged, Rounds: []model.RoundRecord{{Round: 1, Issues: []model.Issue{
		it("i1", "high", model.VerdictNeedsDecision, title),
		it("i2", "high", model.VerdictDeferred, title),
	}}}}
	table := RenderRunTable(sum)
	for _, id := range []string{"i1 (high)", "i2 (high)"} {
		if !strings.Contains(table, id) {
			t.Errorf("the table has no row for %s:\n%s", id, table)
		}
	}
	if strings.Contains(table, secret) {
		t.Errorf("the secret is in the table:\n%s", table)
	}
	if strings.Contains(table, "\x1b[2K") || strings.Contains(table, "\t") {
		t.Errorf("control characters reach the terminal: %q", table)
	}
}

// Without a floor the table and the lists show the worst severity ever reported, as
// they did before the floor existed.
func TestWithoutAFloorEveryListShowsTheWorstSeverity(t *testing.T) {
	sum := &model.RunSummary{Termination: model.TermNeedsDecision, Rounds: []model.RoundRecord{{Round: 1, Issues: []model.Issue{
		{ID: "i1", Category: "bug", Severity: "high", SeveritySinceFix: "medium", Status: model.VerdictNeedsDecision, Title: "t"},
	}}}}
	if md := renderSummaryMD(sum); strings.Contains(md, "medium") || !strings.Contains(md, "[i1] (bug, high)") {
		t.Errorf("the summary mixes severities:\n%s", md)
	}
	if rows := leftOpenRows(sum); len(rows) != 1 || !strings.Contains(rows[0][1], "i1 (high)") {
		t.Errorf("rows = %q, want i1 as high", rows)
	}
}
