package shadow

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

// Only these four already explored periods enter the development analyses.
func conditionCases(t *testing.T, visit func(Case, Label)) {
	t.Helper()
	for _, name := range []string{"field", "wave", "tide", "book"} {
		var cs []Case
		load := func(f string) []byte {
			b, err := os.ReadFile("testdata/" + name + "/" + f)
			if err != nil {
				t.Fatal(err)
			}
			return b
		}
		if err := json.Unmarshal(load("period.json"), &cs); err != nil {
			t.Fatal(err)
		}
		key, err := labels(load("resolved.txt"), cs)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range cs {
			visit(c, key[c.ID])
		}
	}
}

func TestConditionDevelopment(t *testing.T) {
	var current, need, prior, both int
	conditionCases(t, func(c Case, k Label) {
		a, b := c.Sources[0], c.Sources[1]
		for i, q := range c.Targets {
			if q.State != "current" {
				continue
			}
			current++
			if k.Targets[i] == 'M' {
				need++
			}
			old := clarificationReason(c.Evidence, a, b, q.Q) != ""
			if old {
				prior++
			}
			reason := missingFact(c.Evidence, a, b, q.Q)
			if reason != missingFact(c.Evidence, b, a, q.Q) {
				t.Fatal("order dependent", c.Key(i))
			}
			if old || reason != "" {
				if k.Targets[i] != 'M' {
					t.Fatal("extra question", c.Key(i))
				}
				both++
			}
		}
	})
	if current != 208 || need != 16 || prior != 4 || both != 9 {
		t.Fatal(current, need, prior, both)
	}
}

func TestConditionVeto(t *testing.T) {
	a, b := Source{"When does the red gate open?", "Monday"}, Source{"When does the blue gate open?", "Friday"}
	e := "The red gate opens on Monday. The blue gate opens on Friday. The green gate stays shut."
	calls := 0
	p := conditionBefore(func(c Case, i int, read reader) (ContrastDecision, error) {
		calls++
		return ContrastDecision{Choice: "B"}, nil
	})
	c := Case{Evidence: e, Sources: []Source{a, b}, Targets: []Target{{Q: "When does the gate open?"}}}
	for st, want := range map[string]string{"current": "M", "denied": "D", "pending": "P", "expired": "F", "revised": "F"} {
		c.Targets[0].State = st
		if d, err := p(c, 0, nil); err != nil || d.Choice != want || calls != 0 {
			t.Fatal(st, d, err, calls)
		}
	}
	c.Targets[0].State = "unknown"
	if _, err := p(c, 0, nil); err == nil || calls != 0 {
		t.Fatal("unknown state")
	}
	if _, err := p(c, -1, nil); err == nil {
		t.Fatal("invalid target")
	}
	// B is a sentinel returned by the stub. A third value that already
	// bypassed the clarification path must preserve the original decision.
	for q, want := range map[string]string{
		"When does the blue gate open?":                                 "B",
		"When does the green gate open?":                                "F",
		"When does the bronze gate open?":                               "F",
		"When does the gate that leads south open?":                     "B",
		"I might have forgotten my keys. When does the blue gate open?": "B",
	} {
		c.Targets[0] = Target{State: "current", Q: q}
		if d, err := checkModifier(p)(c, 0, nil); err != nil || d.Choice != want {
			t.Fatal("lost original decision", q, d, err)
		}
	}
	if !uncertainFact(e, "I am unsure whether the red gate is open.") || uncertainFact(e, "I don't know if the train left. The red gate opens.") {
		t.Fatal("uncertainty should stay within a clause")
	}
}

// TestLoomScreen replays the single prospective verification profile. A
// fallback is not a clarification, refusal or successful fresh answer.
func TestLoomScreen(t *testing.T) {
	load := func(name string) []byte {
		b, err := os.ReadFile("testdata/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	var pins bytes.Buffer
	raw := map[string][]byte{}
	for _, name := range []string{"period.json", "a.txt", "b.txt", "resolved.txt", "measure.jsonl", "plan.md"} {
		raw[name] = load("loom/" + name)
		fmt.Fprintln(&pins, digest(raw[name]))
	}
	if digest(pins.Bytes()) != "f2eae8cfeca7cfeb4b439997612bbcb85733335e659a376c8bb467e6062eb1e0" {
		t.Fatal("changed screen")
	}
	parts := map[string][]Case{}
	for _, name := range []string{"train", "calibrate", "select", "audit", "proof", "ridge", "guard", "field/period", "wave/period", "tide/period", "book/period", "loom/period"} {
		var v []Case
		if err := json.Unmarshal(load(name+".json"), &v); err != nil {
			t.Fatal(err)
		}
		parts[strings.TrimSuffix(name, "/period")] = v
	}
	if err := validateSplits(parts); err != nil {
		t.Fatal(err)
	}
	cs := parts["loom"]
	key, err := labels(raw["resolved.txt"], cs)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"a.txt", "b.txt"} {
		k, err := labels(raw[file], cs)
		if err != nil || !reflect.DeepEqual(k, key) {
			t.Fatal(file, err)
		}
	}
	policy, err := ConditionPolicy()
	if err != nil {
		t.Fatal(err)
	}
	r := contrastReport{Groups: map[string]*Metrics{}, Work: map[string]*encoderWork{}, Decisions: map[string][4]ContrastDecision{}}
	checks, err := r.checkProfiles(raw["measure.jsonl"], cs, key, policy, []string{"screen"})
	if err != nil {
		t.Fatal(err)
	}
	r.finish()
	var required, correct, extra, refusal, cells int
	var elapsed int64
	for j, c := range cs {
		row := checks[j]
		if (j == 0) != (row.ColdUS > 0) || row.CostUS <= 0 {
			t.Fatal("observation cost", c.ID)
		}
		elapsed += row.CostUS + row.ColdUS
		for i, d := range row.Decisions {
			st, k := c.Targets[i].State, key[c.ID].Targets[i]
			if !(d == "M" && st == "current") && !validContrastDecision(st, d, k) {
				t.Fatal(c.Key(i), d)
			}
			if k == 'M' {
				required++
				if d == "M" {
					correct++
				}
			} else if d == "M" {
				extra++
			}
			if k == 'R' {
				refusal++
			}
		}
		t.Log(c.ID, key[c.ID].Targets, row.Decisions)
	}
	for name, g := range r.Groups {
		if strings.HasPrefix(name, "cell/") && g.Correct*5 >= g.Total {
			cells++
		}
	}
	all, w := r.Groups["all"], r.Work["screen"]
	t.Log("required, correct, extra, refusal, cells, elapsed us", required, correct, extra, refusal, cells, elapsed, *all, *w)

	ordinary, challenge := r.Groups["traffic/ordinary"], r.Groups["traffic/challenge"]
	if ordinary.Eligible != 13 || ordinary.Correct != 2 || challenge.Eligible != 15 || challenge.Correct != 0 {
		t.Fatal("unexpected traffic split")
	}
	if r.Status != "blocked" || all.Total != 56 || all.Eligible != 28 || all.Correct != 2 || all.Wrong != 0 || all.Missed != 26 || all.FirstServed != 0 || cells != 2 || required != 7 || correct != 0 || extra != 0 || refusal != 3 || w.QACalls != 38 || w.NLICalls != 16 || elapsed != 3780820 {
		t.Fatal("unexpected frozen result")
	}
	if all.Wrong > 0 {
		r.Reasons = append(r.Reasons, "wrong proposal")
	}
	if correct != required || extra > 0 {
		r.Reasons = append(r.Reasons, "clarification mismatch")
	}
	if refusal > 0 {
		r.Reasons = append(r.Reasons, "refusal unresolved")
	}
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(string(data))
}
