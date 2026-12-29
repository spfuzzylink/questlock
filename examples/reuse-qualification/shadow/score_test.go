package shadow

import (
	"encoding/json"
	"math"
	"testing"
)

func TestShadowLock(t *testing.T) {
	c := Case{ID: "select", Targets: []Target{{State: "current"}, {State: "current"}, {State: "current"}, {State: "denied"}}}
	a := c
	a.ID = "audit"
	s := Study{Select: []Case{c}, Audit: []Case{a}, Keys: Labels{"select": {"YY", "AAFD"}, "audit": {"YY", "BAFD"}}}
	predict := func(c Case, i int) Prediction {
		if i == 3 {
			t.Fatal("predicted blocked target")
		}
		return Prediction{[2]int{0, 1}, 0, .75, []float64{.99, .99, .5}[i]}
	}
	models := []Model{{"two", 2, predict}, {"one", 1, predict}}
	r := compareModels(s, models)
	if _, err := json.Marshal(r); err != nil {
		t.Fatal(err)
	}
	if len(r.Grid) != 16 || r.Locked == nil || r.Locked.K != 1 || !r.Locked.Calibrated || r.Locked.Threshold != .99 {
		t.Fatalf("lock %+v", r.Locked)
	}
	if g := r.Grid[0].Groups["all"]; g.FalseReturns != 1 || g.Ineligible != 2 || g.FirstServed != 1 || g.ZeroErrorUpper == nil || math.Abs(*g.ZeroErrorUpper-(1-.05/14/16)) > 1e-12 {
		t.Fatalf("selection %+v", g)
	}
	if g := r.Audit.Groups["all"]; g.Retrieved != 1 || g.Missed != 1 || g.Wrong != 1 || g.FalseReturns != 0 || *g.ConditionalError != .5 || g.FirstWrong != 1 || *g.LowerTailAtOnePercent != 1 {
		t.Fatalf("audit %+v", g)
	}
	s.Keys["select"] = Label{"YY", "BBFD"}
	r = compareModels(s, models)
	if r.Locked != nil || r.Audit.Groups["all"].ConditionalError != nil || r.Grid[0].Groups["all"].Retrieved != 2 {
		t.Fatal("unsafe lock or incorrect retrieval")
	}
	if needed(.05) != 299 || r.AuditZeroErrorNeeded != 561 {
		t.Fatal("sample sizes")
	}
}

func TestRetainedOfflineFailure(t *testing.T) {
	s, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	r := Score(s, nil)
	g := r.Audit.Groups["all"]
	if len(r.Grid) != 64 || len(r.AuditAttempts) != 56 || r.Locked == nil || r.Locked.Model != "logistic" || g.Wrong != 5 || g.Served != 6 || g.Eligible != 25 || g.FalseReturns != 4 || g.Retrieved != 13 || g.Missed != 24 {
		t.Fatalf("offline evidence changed: %+v", g)
	}
}
