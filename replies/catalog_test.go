package replies

import (
	"strings"
	"testing"
)

func TestRejectMalformedPolicy(t *testing.T) {
	good := Rule{"good", []Fact{{"state", "open"}}, "Approved"}
	for _, rules := range [][]Rule{
		nil, {{}}, {{"a", nil, "Yes"}}, {{"a", good.When, " "}}, {{"a", good.When, "x\x00y"}},
		{{"a", good.When, "\xff"}}, {{"a", good.When, strings.Repeat("x", 16385)}},
		{{"a", []Fact{{"a", "B"}}, "Yes"}}, {{"a", []Fact{{"a", "b"}, {"a", "b"}}, "Yes"}},
		{good, {"second", good.When, "Different"}}, {good, {"good", []Fact{{"state", "closed"}}, "Different"}},
		{good, {"b", []Fact{{"role", "open"}}, "Different"}},
		{good, {"b", []Fact{{"state", "new"}, {"role", "member"}}, "Different"}},
	} {
		if _, err := New("team", rules); err == nil {
			t.Error("accepted invalid policy")
		}
	}
	for _, scope := range []string{"", "/", "Team", "a//b", "a/b/", "/a", "a/../b", strings.Repeat("a", 65)} {
		if _, err := New(scope, []Rule{good}); err == nil {
			t.Errorf("accepted scope %q", scope)
		}
	}
	for _, c := range []*Catalog{nil, {}} {
		if c.Revision() != "" || c.Resolve("team", nil).Status != Invalid || c.Verify("team", nil, "").Status != Invalid {
			t.Error("uninitialized catalog returned a result")
		}
	}
}

func TestVerifiedPassageIsBoundToFacts(t *testing.T) {
	c, err := New("support", []Rule{
		{"a", []Fact{{"state", "open"}, {"audience", "owner"}}, "Keep the case open.\nNotify the owner."},
		{"b", []Fact{{"state", "open"}, {"audience", "guest"}}, "Ask your host for help."},
	})
	if err != nil {
		t.Fatal(err)
	}
	facts := []Fact{{"audience", "guest"}, {"state", "open"}}
	for _, text := range []string{"", "Ask your host for help.\n", "Keep the case open.\nNotify the owner."} {
		if d := c.Verify("support", facts, text); d.Status != Mismatch || d.Text != "" || d.ID != "" {
			t.Fatal("unapproved proposal escaped")
		}
	}
	if c.Resolve("support", facts[:1]).Status != Clarify {
		t.Fatal("filled missing field")
	}
	if c.Resolve("support", []Fact{{"audience", "outsider"}}).Status != Unsupported {
		t.Fatal("impossible combination requested clarification")
	}
}
