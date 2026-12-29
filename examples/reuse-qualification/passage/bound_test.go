package passage

import (
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/spfuzzylink/questlock/questions"
)

func binding() (questions.Definition, []string) {
	return questions.Definition{
		Topic: "shift procedure", Terms: []string{"shift"},
		Concepts: []questions.Concept{{Name: "morning", Aliases: []string{"early shift"}}, {Name: "night"}, {Name: "evening"}},
	}, []string{"The night lead locks up.\nLog the time.", "The evening shift closes sales.\nCount cash.", "Morning duty starts at eight.\nOpen the gate."}
}

func TestBindReviewed(t *testing.T) {
	d, bodies := binding()
	index, err := BindReviewed(d, bodies, true)
	if err != nil {
		t.Fatal(err)
	}
	want := "1. Morning duty starts at eight.\n2. Open the gate."
	if !index.Verify("Early shift in numbered steps", want) || index.Verify("Evening shift in numbered steps", want) || index.Verify("Morning shift", want) || index.Verify("Morning shift in a paragraph", want) || index.Verify("Night in bullets", "") || index.Verify("Shift in bullets", "") || index.Verify("Early shift in numbered steps", want+"\n") {
		t.Fatal("incorrect verification")
	}
	plain, err := BindReviewed(d, bodies, false)
	if err != nil || !plain.Verify("Early shift", bodies[2]) || plain.Revision() == index.Revision() {
		t.Fatal("plain mapping")
	}
	slices.Reverse(bodies)
	reversed, err := BindReviewed(d, bodies, true)
	if err != nil || reversed.Revision() == index.Revision() || !reversed.Verify("Morning in numbered items", want) {
		t.Fatal("order-bound revision or presentation")
	}
	bodies[0] += " Updated."
	changed, err := BindReviewed(d, bodies, true)
	if err != nil || changed.Revision() == reversed.Revision() || changed.Verify("Morning in numbered steps", want) {
		t.Fatal("stale text")
	}
	d.Concepts[0].Aliases[0] = "sunrise"
	updated, err := BindReviewed(d, bodies, true)
	if err != nil || updated.Revision() == changed.Revision() {
		t.Fatal("stale vocabulary")
	}
	var wg sync.WaitGroup
	for range 12 {
		wg.Go(func() {
			if !index.Verify("early shift as numbered steps", want) {
				t.Error("mutated immutable index")
			}
		})
	}
	wg.Wait()
	var zero *Bound
	if zero.Verify("Morning", "") || (&Bound{}).Verify("Morning", "") {
		t.Fatal("zero matched")
	}
}

func TestRejectUnsafeAssociations(t *testing.T) {
	d, bodies := binding()
	for _, s := range []string{"", "An overnight role.", "nightly check", "No night work.", "Never close at night.", "Evening and night work.", "Night unless absent.", "For night see above.", "If night work is requested.", "Non-night worker.", "Refer to the night manual.", "Not the night shift.", "During an early shift.", "One night or two."} {
		bodies[0] = s
		if b, err := BindReviewed(d, bodies, false); b != nil || err == nil {
			t.Errorf("accepted %q", s)
		}
	}
	d, bodies = binding()
	d.Concepts[0].Aliases = append(d.Concepts[0].Aliases, "lead")
	if _, err := BindReviewed(d, bodies, false); err == nil {
		t.Fatal("overlap")
	}
	d, _ = binding()
	bodies[1] = strings.ReplaceAll(bodies[1], "\n", " ")
	if _, err := BindReviewed(d, bodies, true); err == nil {
		t.Fatal("invalid layout set")
	}
}
func TestExhaustiveContractDistinct(t *testing.T) {
	_, bodies := binding()
	a, _ := FromBodies(bodies)
	b, err := FromExhaustiveBodies(bodies)
	if err != nil || a.Prompt() == b.Prompt() || a.Revision() == b.Revision() || !strings.Contains(b.Prompt(), "reply X") {
		t.Fatal("unbound model policy")
	}
	for _, k := range []string{"A", "B", "C", "X", "error"} {
		if a.Render(k) != b.Render(k) {
			t.Fatal(k)
		}
	}
}
