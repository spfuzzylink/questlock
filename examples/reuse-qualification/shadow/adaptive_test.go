package shadow

import (
	"testing"
)

func TestAdaptiveStops(t *testing.T) {
	for _, pair := range [][2]string{
		{"What does Lee pay Kai?", "For this bill, what does Kai pay Lee?"},
		{"Who gets the notice?", "Who sends the notice?"},
		{"When is pickup on Friday?", "When is pickup on Saturday?"},
		{"What is the charge per day?", "What is the charge per hour?"},
		{"How much for 4.50 miles?", "How much for 4.05 miles?"},
		{"Where do visitors enter?", "Where do visitors enter and who checks passports?"},
		{"Where do visitors enter?", "Where do visitors enter in JSON?"},
	} {
		if adaptiveChange("Visitors enter at Gate C.", Source{pair[0], "Gate C."}, "", pair[1]) == "" {
			t.Error(pair)
		}
	}
	c := Case{ID: "field-example", Evidence: "Staff meet in Rome. Visitors meet in Lima.", Sources: []Source{{"Where do staff meet?", "Rome"}, {"Where do visitors meet?", "Lima"}}, Targets: []Target{{Q: "Where do we meet?", State: "current"}, {State: "pending"}, {State: "revised"}, {State: "denied"}}}
	p, err := AdaptivePolicy()
	if err != nil {
		t.Fatal(err)
	}
	seq, err := p.ReadSequential(c, func(a, b string, qa bool) (Readout, int64, error) {
		t.Fatal("unexpected reader call", a)
		return Readout{}, 0, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	d, err := seq.replay(c, p)
	if err != nil || d[0].Choice != "F" || d[1].Choice != "P" || d[2].Choice != "F" || d[3].Choice != "D" {
		t.Fatal(d, err)
	}
}
