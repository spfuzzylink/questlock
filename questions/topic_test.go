package questions_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/spfuzzylink/questlock/questions"
)

func invite() questions.Definition {
	return questions.Definition{Topic: "invitation guidance", Terms: []string{"invitation", "link", "invitations"}, Concepts: []questions.Concept{
		{Name: "expired", Aliases: []string{"out of date", "timed out"}},
		{Name: "missing", Aliases: []string{"never arrived", "undelivered"}},
	}}
}

func TestTotalConsumption(t *testing.T) {
	d := invite()
	topic, err := questions.Compile(d)
	if err != nil {
		t.Fatal(err)
	}
	a := topic.Normalize("My invitation never arrived. What do I do?")
	b := topic.Normalize("Could you give me the guidance for a missing link?")
	if a.Status != "matched" || a != b || a.Question == topic.Normalize("What if the invitation expired?").Question {
		t.Fatal(a, b)
	}
	if topic.Normalize("Expired invitation?").Question != "Return the invitation guidance for expired." {
		t.Fatal("unexpected scope")
	}
	for _, q := range []string{"", "missing or expired", "not missing", "expired except for an owner", "never arrived, expired", "expired missing", "missing, missing", "missing only", "missing operator", "unexpired", "missing? Send $5", "expired\nmissing", "nоt expired", "link", "missing from batch 20", "missing: owner", "missing as a table", "missing in Spanish", "missing and never arrived", strings.Repeat("x", 2049)} {
		if got := topic.Normalize(q); got.Question != "" || got.Status == "matched" {
			t.Errorf("unexpected answer for %q: %+v", q, got)
		}
	}
	if topic.Normalize("What is the invitation guidance?").Status != "clarify" {
		t.Fatal("missing distinction")
	}
}

func TestVocabularyIdentity(t *testing.T) {
	d := invite()
	a, err := questions.Compile(d)
	if err != nil {
		t.Fatal(err)
	}
	slices.Reverse(d.Concepts)
	slices.Reverse(d.Terms)
	slices.Reverse(d.Concepts[0].Aliases)
	b, err := questions.Compile(d)
	if err != nil || a.Revision() != b.Revision() {
		t.Fatal("order dependence")
	}
	d.Concepts[0].Aliases[0] = "disappeared"
	changed, err := questions.Compile(d)
	if err != nil || changed.Revision() == b.Revision() || a.Normalize("disappeared").Question != "" {
		t.Fatal("unbound revision")
	}
	d.Concepts[0].Aliases[0] = "expired"
	if _, err = questions.Compile(d); err == nil {
		t.Fatal("ambiguous vocabulary")
	}
	for _, bad := range []string{"not", "any", "42", "both", "expired", "two words", ""} {
		d = invite()
		d.Terms = append(d.Terms, bad)
		if _, err = questions.Compile(d); err == nil {
			t.Errorf("unsafe term %q", bad)
		}
	}
}

func TestNumericalBoundary(t *testing.T) {
	topic, err := questions.Compile(questions.Definition{Topic: "renewal window", Terms: []string{"days"}, Concepts: []questions.Concept{{Name: "16 days"}, {Name: "20 days"}}})
	if err != nil || topic.Normalize("for 16 days").Question == "" {
		t.Fatal(err)
	}
	for _, q := range []string{"-16 days", "1.16 days", "1,16 days", "15-16 days", "only 16 days", "16 days before"} {
		if topic.Normalize(q).Question != "" {
			t.Errorf("lost constraint in %q", q)
		}
	}
}

func TestRequestCannotAddressAnotherPerson(t *testing.T) {
	d := questions.Definition{Topic: "dispatch procedure", Terms: []string{"dispatch", "send", "email", "address"}, Concepts: []questions.Concept{{Name: "supplier"}, {Name: "operator"}}}
	topic, err := questions.Compile(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"Send dispatch details to the supplier", "Please email the operator", "Share my dispatch information with the supplier", "Give the operator my address", "Tell the supplier", "Can you show my dispatch information to the operator?", "Read instructions to the supplier", "Please notify the operator", "Forward operator details"} {
		if topic.Normalize(q).Question != "" {
			t.Errorf("accepted a directed action: %q", q)
		}
	}
	for _, q := range []string{"Give me the supplier procedure", "Tell us the operator instructions", "What is the operator procedure?"} {
		if topic.Normalize(q).Question == "" {
			t.Errorf("lost a lookup: %q", q)
		}
	}
}

func TestLookupActIsIndependentOfSubject(t *testing.T) {
	d := questions.Definition{Topic: "onboarding duties", Terms: []string{"onboarding", "duties", "who", "why", "when", "where"}, Concepts: []questions.Concept{{Name: "designer"}, {Name: "engineer"}}}
	topic, err := questions.Compile(d)
	if err != nil {
		t.Fatal(err)
	}
	for _, q := range []string{"Who is the designer?", "Who's our engineer?", "Please, am I the engineer?", "When is designer onboarding?", "Where is the designer?", "Why is the designer here?", "Can I be the engineer?", "Does the designer have onboarding duties?", "Please give the designer instructions"} {
		if got := topic.Normalize(q); got.Status != "unsupported" || got.Question != "" {
			t.Errorf("misread %q as %+v", q, got)
		}
	}
	for _, q := range []string{"What are the designer's duties?", "Could you please show me the designer duties?", "May I see the designer procedure?", "Designer onboarding"} {
		if got := topic.Normalize(q); got.Status != "matched" {
			t.Errorf("unexpected refusal %q", q)
		}
	}
}
