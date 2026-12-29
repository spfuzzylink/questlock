package passage

import (
	"github.com/spfuzzylink/questlock/inference"
	"github.com/spfuzzylink/questlock/questions"
	"reflect"
	"testing"
)

func TestSeparateLayout(t *testing.T) {
	tpc, err := questions.Compile(questions.Definition{Topic: "locker access", Terms: []string{"locker", "access"}, Concepts: []questions.Concept{{Name: "pickup", Aliases: []string{"collection"}}, {Name: "dropoff"}, {Name: "exchange"}}})
	if err != nil {
		t.Fatal(err)
	}
	rec, err := FromBodies([]string{"Open.\nCollect.", "Open.\nLeave.", "Open.\nExchange."})
	if err != nil {
		t.Fatal(err)
	}
	limits := inference.TokenBudget{InputTokens: 120000, OutputTokens: 7500, TotalTokens: 127500}
	seen := map[string]bool{}
	for _, test := range []struct{ a, b, want string }{{"paragraph", "prose", "Open. Collect."}, {"numbered steps", "numbered list", "1. Open.\n2. Collect."}, {"bullets", "bulleted list", "- Open.\n- Collect."}} {
		r, a, d, err := rec.LayoutRequest(tpc, "desk", "Locker pickup in "+test.a, "local", limits)
		_, b, _, err2 := rec.LayoutRequest(tpc, "desk", "Please show me "+test.b+" for collection", "local", limits)
		if err != nil || err2 != nil || d.Status != "matched" || r.Render("A") != test.want || !r.Supports(test.want) || !reflect.DeepEqual(a, b) || seen[a.Spec.Revision] || rec.Prompt() != r.Prompt() {
			t.Fatal("layout mismatch", test, d, err, err2)
		}
		seen[a.Spec.Revision] = true
	}
	for _, bad := range []string{"bullets", "pickup", "pickup bullets paragraph", "pickup no bullets", "pickup in bullets after hours", "pickup in a table", "pickup bullets or dropoff", "pickup in bullets instead of prose", "pickup bulletsmore", "pickup bullets, bullets"} {
		r, req, d, err := rec.LayoutRequest(tpc, "desk", bad, "local", limits)
		if err != nil || r != nil || req.Spec.Task != "" || d.Status == "matched" {
			t.Errorf("unsafe: %q", bad)
		}
	}
}
