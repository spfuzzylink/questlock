package shadow

import (
	"bytes"
	"strings"
	"testing"
)

func TestEconomicReport(t *testing.T) {
	c := Case{ID: "x", Sources: []Source{{}, {}}, Targets: []Target{{State: "current"}, {State: "current"}, {State: "current"}, {State: "denied"}}}
	s := Study{Audit: []Case{c}, Keys: Labels{"x": {"YN", "AMFD"}}}
	tr := Plan(s)
	for i := range 5 {
		tr.Index[0].Calls[i] = Event{Status: "complete", In: 10}
	}
	for i := range 3 {
		a := &tr.Attempts[i]
		a.Fresh = Event{Status: "complete", Hash: "example", In: 96, Out: 1}
		a.Exact = Event{Status: "complete", Hash: "example"}
		a.Joint = Event{Status: "complete", Choice: []string{"B", "M", "?"}[i], In: 6, Out: 1}
		tr.Controls[i] = Control{ID: a.ID, Pick: 0, SourceIn: 2, Check: Event{Status: "complete", Choice: "A", In: 20}}
	}
	var b bytes.Buffer
	grades := map[string]bool{"x-0/example": true, "x-1/example": true}
	if EconomicReport(&b, s, tr, grades) == nil || b.Len() > 0 {
		t.Fatal("missing grade passed")
	}
	grades["x-2/example"] = false
	if err := EconomicReport(&b, s, tr, grades); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"idle-1 | joint | 3 | 30 | 1/100 | 1 | 1",
		"idle-1 | joint | all | 1/1 | 1/1 | 0/2 | 1/1 | 1/4 | 1/1 | 1/3 | 1",
		"idle-1 | joint | 500 | 800.0 | 1135.0 | -111.67 | — | —",
		"idle-1 | factorized | 0 | 300.0 | 65.0",
		"idle-1 | cost-aware | 5000 | 5300.0 | 5305.0",
		"idle-2 | fresh | incomplete",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("missing %q", want)
		}
	}
	tr.Attempts[0].Exact.Status = "error"
	b.Reset()
	if err := EconomicReport(&b, s, tr, grades); err != nil || !strings.Contains(b.String(), "idle-1 | joint | incomplete") {
		t.Fatal("credited missing replay", err)
	}
}

func TestOrganizationSavings(t *testing.T) {
	groups := make([]cluster, 14)
	for i := range groups {
		groups[i] = cluster{4, 40}
	}
	groups[0] = cluster{2, 20}
	if mean, lower := savings(groups); mean != 10 || lower != "10.00" {
		t.Fatal(mean, lower)
	}
	groups[0] = cluster{4, 96}
	if mean, lower := savings(groups); mean != 11 || lower != "9.23" {
		t.Fatal(mean, lower)
	}
}
