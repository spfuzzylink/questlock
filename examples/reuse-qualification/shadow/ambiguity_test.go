package shadow

import (
	"bytes"
	"encoding/json"
	"os"
	"testing"
)

func TestAmbiguityDevelopment(t *testing.T) {
	for _, name := range []string{"field", "wave", "tide", "book"} {
		var cs []Case
		load := func(file string) []byte {
			data, err := os.ReadFile("testdata/" + name + "/" + file)
			if err != nil {
				t.Fatal(err)
			}
			return data
		}
		if err := json.Unmarshal(load("period.json"), &cs); err != nil {
			t.Fatal(err)
		}
		key, err := labels(load("resolved.txt"), cs)
		if err != nil {
			t.Fatal(err)
		}
		var need, hit, extra, negative int
		for _, c := range cs {
			for i, q := range c.Targets {
				if q.State != "current" {
					continue
				}
				a, b := c.Sources[0], c.Sources[1]
				expected := key[c.ID].Targets[i] == 'M'
				if expected {
					need++
				} else {
					negative++
				}
				if clarificationReason(c.Evidence, a, b, q.Q) != "" {
					if expected {
						hit++
					} else {
						extra++
					}
					t.Log(c.Key(i), expected)
				}
			}
		}
		want := map[string][4]int{"field": {0, 4, 0, 48}, "wave": {0, 2, 0, 50}, "tide": {2, 2, 0, 50}, "book": {2, 8, 0, 44}}
		if got := [4]int{hit, need, extra, negative}; got != want[name] {
			t.Fatal(name, got)
		}
	}
}

func TestParallelEvidence(t *testing.T) {
	p, err := AmbiguityPolicy()
	if err != nil {
		t.Fatal(err)
	}
	e := "North pier opens Monday. South pier opens Friday. West pier is closed."
	a, b := Source{"When does north pier open?", "Monday"}, Source{"Which day for south pier?", "Friday"}
	for state, want := range map[string]string{"current": "M", "pending": "P", "denied": "D", "expired": "F", "revised": "F"} {
		c := Case{Evidence: e, Sources: []Source{b, a}, Targets: []Target{{State: state, Q: "Can I visit the pier?"}}}
		if d, err := p(c, 0, nil); err != nil || d.Choice != want {
			t.Fatal(d, err)
		}
	}
	for _, q := range []string{"North side. Which pier?", "Which west pier?", "Which pier on Friday?"} {
		if missingAlternative(e, a, b, q) {
			t.Fatal(q)
		}
	}
	if clarificationReason(e, a, b, "Which pier that faces the sunrise?") != "" {
		t.Fatal("lost relative clause")
	}
	if missingAlternative("North pier opens Friday. South pier opens Monday.", a, b, "Which pier?") {
		t.Fatal("crossed support")
	}
}

// Only reuse measurements requested by the original reader at the same
// coordinates. A new read would require a separate experiment.
func TestAmbiguityBookReplay(t *testing.T) {
	load := func(name string) []byte {
		b, err := os.ReadFile("testdata/book/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	var cases []Case
	if err := json.Unmarshal(load("period.json"), &cases); err != nil {
		t.Fatal(err)
	}
	key, err := labels(load("resolved.txt"), cases)
	if err != nil {
		t.Fatal(err)
	}
	prior, err := ClarificationPolicy()
	if err != nil {
		t.Fatal(err)
	}
	newPolicy, err := AmbiguityPolicy()
	if err != nil {
		t.Fatal(err)
	}
	dec := json.NewDecoder(bytes.NewReader(load("measure.jsonl")))
	var total, used int
	r := contrastReport{Groups: map[string]*Metrics{}}
	changes := map[string][2]string{"book02-0": {"A", "F"}, "book06-1": {"F", "M"}, "book13-1": {"F", "M"}}
	for _, c := range cases {
		var row sequenceRecord
		if dec.Decode(new(json.RawMessage)) != nil || dec.Decode(&row) != nil {
			t.Fatal(c.ID)
		}
		before, err := row.Result.replay(c, prior)
		if err != nil {
			t.Fatal(err)
		}
		total += len(row.Result.Steps)
		after, err := newPolicy.sequence(c, func(source bool, i, k int, _, _ string, _ bool) (Readout, error) {
			for _, step := range row.Result.Steps {
				if step.Source == source && step.Index == i && step.Column == k {
					used++
					return step.Value, nil
				}
			}
			t.Fatal("unmeasured reader slot", c.ID, i, k)
			return Readout{}, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		for i, d := range after {
			if d.Choice != before[i].Choice {
				if changes[c.Key(i)] != [2]string{before[i].Choice, d.Choice} {
					t.Fatal("unexpected change", c.Key(i))
				}
				delete(changes, c.Key(i))
			}
		}
		r.add(c, key[c.ID], after)
	}
	r.finish()
	t.Log(total, used)
	if g := r.Groups["all"]; g.Correct != 3 || g.Wrong != 0 || len(changes) != 0 || total != 83 || used != 75 {
		t.Fatal(g, changes)
	}
}
