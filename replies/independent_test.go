package replies_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/spfuzzylink/questlock/replies"
)

const (
	laundry = "shops/laundry-2"
	pickup  = "Your order is ready.\nCollect it from the café counter."
	hold    = "Leave the order at the counter until the dye test is complete."
	deliver = "The courier will bring your order to the address on file."
)

func orderFacts(method, state string) []replies.Fact {
	return []replies.Fact{{Key: "method", Value: method}, {Key: "state", Value: state}}
}

func laundryRules() []replies.Rule {
	return []replies.Rule{
		{ID: "collect", When: orderFacts("counter", "ready"), Text: pickup},
		{ID: "wait", When: orderFacts("counter", "held"), Text: hold},
		{ID: "dispatch", When: orderFacts("courier", "ready"), Text: deliver},
	}
}

func mustCatalog(t *testing.T, scope string, rules []replies.Rule) *replies.Catalog {
	t.Helper()
	c, err := replies.New(scope, rules)
	if err != nil || c == nil {
		t.Fatalf("new catalog: %v", err)
	}
	if c.Revision() == "" {
		t.Fatal("missing catalog revision")
	}
	return c
}

func checkDecision(t *testing.T, d replies.Decision, want replies.Status, id, text string) {
	t.Helper()
	if d.Status != want || d.ID != id || d.Text != text {
		t.Fatalf("got %+v, want status %q, ID %q, text %q", d, want, id, text)
	}
}

func TestCurrentOrderGovernsEveryDraft(t *testing.T) {
	c := mustCatalog(t, laundry, laundryRules())
	facts := orderFacts("counter", "ready")
	slices.Reverse(facts)
	for _, d := range []replies.Decision{c.Resolve(laundry, facts), c.Verify(laundry, facts, pickup)} {
		checkDecision(t, d, replies.Ready, "collect", pickup)
		if d.Revision != c.Revision() {
			t.Fatal("decision uses a different revision")
		}
	}
	for _, draft := range []string{
		hold, deliver, pickup + " ", strings.ReplaceAll(pickup, "\n", " "),
		strings.ReplaceAll(pickup, "café", "cafe"), "Collect it from the café counter.",
	} {
		checkDecision(t, c.Verify(laundry, facts, draft), replies.Mismatch, "", "")
	}
	for _, changed := range laundryRules()[1:] {
		checkDecision(t, c.Verify(laundry, changed.When, pickup), replies.Mismatch, "", "")
		checkDecision(t, c.Resolve(laundry, changed.When), replies.Ready, changed.ID, changed.Text)
		checkDecision(t, c.Verify(laundry, changed.When, changed.Text), replies.Ready, changed.ID, changed.Text)
	}
}

func TestDraftCannotSupplyMissingOrInvalidOrderFacts(t *testing.T) {
	c := mustCatalog(t, laundry, laundryRules())
	ready := orderFacts("counter", "ready")
	for _, tc := range []struct {
		name, scope string
		facts       []replies.Fact
		want        replies.Status
		missing     []string
	}{
		{"no facts", laundry, nil, replies.Clarify, []string{"method", "state"}},
		{"ambiguous", laundry, ready[:1], replies.Clarify, []string{"state"}},
		{"only one possible rule", laundry, []replies.Fact{{Key: "method", Value: "courier"}}, replies.Clarify, []string{"state"}},
		{"different shop", "shops/laundry-3", ready, replies.Invalid, nil},
		{"missing scope", "", ready, replies.Invalid, nil},
		{"contradiction", laundry, append(slices.Clone(ready), replies.Fact{Key: "state", Value: "held"}), replies.Conflict, nil},
		{"repeated field", laundry, append(slices.Clone(ready), ready[0]), replies.Conflict, nil},
		{"impossible pairing", laundry, orderFacts("courier", "held"), replies.Unsupported, nil},
		{"unknown state", laundry, orderFacts("counter", "lost"), replies.Unsupported, nil},
		{"unknown field", laundry, append(slices.Clone(ready), replies.Fact{Key: "rush", Value: "yes"}), replies.Unsupported, nil},
		{"unknown partial value", laundry, []replies.Fact{{Key: "state", Value: "lost"}}, replies.Unsupported, nil},
		{"no case folding", laundry, orderFacts("Counter", "ready"), replies.Invalid, nil},
		{"no whitespace repair", laundry, orderFacts("counter", "ready "), replies.Invalid, nil},
		{"no free text inference", laundry, orderFacts("counter", "my order is ready"), replies.Invalid, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, d := range []replies.Decision{c.Resolve(tc.scope, tc.facts), c.Verify(tc.scope, tc.facts, pickup)} {
				checkDecision(t, d, tc.want, "", "")
				if tc.want == replies.Clarify {
					got := slices.Clone(d.Missing)
					slices.Sort(got)
					if !slices.Equal(got, tc.missing) {
						t.Fatalf("asked for %q, want %q", got, tc.missing)
					}
				}
			}
		})
	}
}

func TestCatalogRejectsOverlappingOrIncompleteApprovals(t *testing.T) {
	for name, change := range map[string]func([]replies.Rule){
		"duplicate ID": func(r []replies.Rule) { r[1].ID = r[0].ID },
		"reordered duplicate conditions": func(r []replies.Rule) {
			r[1].When = slices.Clone(r[0].When)
			slices.Reverse(r[1].When)
		},
		"catch all":        func(r []replies.Rule) { r[0].When = nil },
		"partial fallback": func(r []replies.Rule) { r[1].When = r[1].When[:1] },
		"different keys":   func(r []replies.Rule) { r[2].When[1].Key = "stage" },
		"duplicate keys":   func(r []replies.Rule) { r[2].When[1] = r[2].When[0] },
	} {
		t.Run(name, func(t *testing.T) {
			rules := laundryRules()
			change(rules)
			if _, err := replies.New(laundry, rules); err == nil {
				t.Fatal("invalid approval set accepted")
			}
		})
	}
}

func TestPublishedReplySnapshotIsIndependentOfEdits(t *testing.T) {
	rules := laundryRules()
	c := mustCatalog(t, laundry, rules)
	rev := c.Revision()
	rules[0].Text = "Collect your order from the north desk."
	updated := mustCatalog(t, laundry, rules)
	if c.Revision() != rev || updated.Revision() == rev {
		t.Fatal("revised text must have its own stable revision")
	}
	rules[0].When[0].Value = "locker"
	rules[0].ID = "locker"
	facts := orderFacts("counter", "ready")
	checkDecision(t, c.Resolve(laundry, facts), replies.Ready, "collect", pickup)
	checkDecision(t, updated.Verify(laundry, facts, pickup), replies.Mismatch, "", "")
	checkDecision(t, updated.Resolve(laundry, facts), replies.Ready, "collect", rules[0].Text)
}

func TestParallelPermitLookupsKeepScopeAndClarificationsSeparate(t *testing.T) {
	const scope = "parks/marsh"
	const walk = "Walk only on the signed boardwalk."
	const boat = "Launch only from the public slipway."
	c := mustCatalog(t, scope, []replies.Rule{
		{ID: "walk", When: []replies.Fact{{Key: "permit", Value: "foot"}}, Text: walk},
		{ID: "boat", When: []replies.Fact{{Key: "permit", Value: "boat"}}, Text: boat},
	})
	for i := range 12 {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			permit, id, text := "foot", "walk", walk
			if i%2 == 1 {
				permit, id, text = "boat", "boat", boat
			}
			facts := []replies.Fact{{Key: "permit", Value: permit}}
			for range 25 {
				checkDecision(t, c.Verify(scope, facts, text), replies.Ready, id, text)
				checkDecision(t, c.Resolve("parks/estuary", facts), replies.Invalid, "", "")
				d := c.Verify(scope, nil, text)
				checkDecision(t, d, replies.Clarify, "", "")
				if !slices.Equal(d.Missing, []string{"permit"}) {
					t.Fatal("missing permit prompt changed")
				}
				d.Missing[0] = "caller-edit"
			}
		})
	}
}
