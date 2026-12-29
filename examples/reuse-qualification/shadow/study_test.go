package shadow

import (
	"strings"
	"testing"
)

func TestFrozenSplits(t *testing.T) {
	for name, leak := range map[string]func(*Case, Case){
		"organization":     func(c *Case, x Case) { c.Org = x.Org },
		"topic":            func(c *Case, x Case) { c.Topic = x.Topic },
		"lineage":          func(c *Case, x Case) { c.Lineage = x.Lineage },
		"evidence":         func(c *Case, x Case) { c.Evidence = strings.ToUpper(x.Evidence) },
		"source to target": func(c *Case, x Case) { c.Targets[2].Q = x.Sources[0].Q + "?" },
		"target to source": func(c *Case, x Case) { c.Sources[1].Q = x.Targets[2].Q },
		"duplicate":        func(c *Case, x Case) { c.Targets[1].Q = c.Targets[0].Q },
	} {
		s, err := Load()
		if err != nil {
			t.Fatal(err)
		}
		leak(&s.Audit[1], s.Train[0])
		if validate(s) == nil {
			t.Errorf("missed %s leakage", name)
		}
	}
}
func TestLabelAlignment(t *testing.T) {
	c := Case{ID: "x", Targets: []Target{{State: "current"}, {State: "expired"}, {State: "denied"}, {State: "pending"}}}
	for _, line := range []string{"x YY AAD", "x YY ABPD", "x YZ ABDP", "x YY QBDP", "x YY ABDP\nx YY ABDP", "z YY ABDP"} {
		if _, err := labels([]byte(line), []Case{c}); err == nil {
			t.Error(line)
		}
	}
	l := Label{"NY", "XXDP"}
	if l.Valid(c, 0, 0) || !l.Valid(c, 0, 1) || l.Valid(c, 1, 1) {
		t.Fatal("source and target validity conflated")
	}
}
