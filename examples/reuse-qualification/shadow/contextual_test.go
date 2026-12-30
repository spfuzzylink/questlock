package shadow

import (
	"strings"
	"testing"
)

func TestContextualContrasts(t *testing.T) {
	for _, v := range [][4]string{
		{"Assistance dogs ride free. Pet dogs incur a fee.", "Can assistance dogs travel free?", "Can a pet dog ride free?", ""},
		{"Lee sends a package to Kai.", "Who gets the package?", "Who sends the package?", ""},
		{"Lee pays Kai.", "What does Lee pay Kai?", "What does Kai pay Lee?", ""},
		{"Two days.", "How long is the loan?", "How long is the loan in minutes?", ""},
		{"Three bags.", "How many bags per person?", "How many bags per family?", ""},
		{"20 hours.", "How long is it?", "How long is it?", "20 minutes."},
		{"Three bikes.", "Where can I leave three bikes?", "Where can I leave four bikes?", ""},
	} {
		if contextChange(v[0], Source{v[1], v[3]}, "", v[2]) == "" {
			t.Errorf("missed change %q", v)
		}
	}
	for _, s := range []string{"$20", "−20", "120", "20%", "20kg", "20.5", "20:00", "20/21", "1,20"} {
		k := strings.Index(s, "20")
		i := len([]rune(s[:k]))
		if intactSpan(s, Readout{Start: i, End: i + 2}) {
			t.Error(s)
		}
	}
}

func TestContextualSetup(t *testing.T) {
	p, err := ContextualPolicy()
	if err != nil {
		t.Fatal(err)
	}
	const full = "We cancelled as soon as the colourist agreed, with the trim still intact. Where can I find it now?"
	const missing = "My braid commission just got cancelled. Where does the material go?"
	c := Case{ID: "field-control", Evidence: "Before cutting, braid goes back into stock. After cutting it goes into the remnants bin.", Sources: []Source{
		{"Where does the reserved braid go if an order is withdrawn before cutting?", "Back into stock."},
		{"Where does the reserved braid go if an order is withdrawn after cutting?", "Into the remnants bin."},
	}, Targets: []Target{{Q: full, State: "current"}, {Q: missing, State: "current"}, {State: "denied"}, {State: "pending"}}}
	// Simulate a confident extraction. No real model behavior is inferred.
	seq, err := p.ReadSequential(c, func(a, b string, qa bool) (Readout, int64, error) {
		if a != full && a != c.Sources[0].Q && a != c.Sources[1].Q && a != c.Evidence {
			t.Fatalf("unexpected query %q", a)
		}
		r := Readout{Score: .99, US: 1, Tokens: 20}
		if qa {
			r.Score = 8
			if a == c.Sources[1].Q {
				r.Score = -2
			}
			r.Start = strings.Index(b, "stock")
			r.End = r.Start + 5
		}
		return r, 100, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	ds, err := seq.replay(c, p)
	if err != nil || ds[0].Choice != "A" || ds[1].Choice != "F" || ds[2].Choice != "D" || ds[3].Choice != "P" || len(seq.Steps) != 6 {
		t.Fatal(ds, err, len(seq.Steps))
	}
}
