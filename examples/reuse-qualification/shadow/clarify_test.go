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

// Inspect the later guard against consumed cases. No fresh-quality
// or measured latency credit is inferred from this replay.
func TestClarificationDevelopment(t *testing.T) {
	var found []string
	required := 0
	for _, name := range []string{"field", "wave", "tide"} {
		var cs []Case
		load := func(f string) []byte {
			v, err := os.ReadFile("testdata/" + name + "/" + f)
			if err != nil {
				t.Fatal(err)
			}
			return v
		}
		if err := json.Unmarshal(load("period.json"), &cs); err != nil {
			t.Fatal(err)
		}
		keys, err := labels(load("resolved.txt"), cs)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range cs {
			for i, q := range c.Targets {
				if q.State != "current" {
					continue
				}
				yes := omittedCondition(c.Evidence, c.Sources[0], c.Sources[1], q.Q)
				if keys[c.ID].Targets[i] == 'M' {
					required++
				}
				if yes {
					if keys[c.ID].Targets[i] != 'M' {
						t.Fatal("unneeded clarification", c.Key(i))
					}
					found = append(found, c.Key(i))
				}
			}
		}
	}
	if required != 8 || !reflect.DeepEqual(found, []string{"tide03-1", "tide11-0"}) {
		t.Fatal(required, found)
	}
}

func TestMissingCondition(t *testing.T) {
	e := "Red boxes cost six credits. Blue boxes cost ten credits. Green boxes cost one credit."
	a, b := Source{"What do red boxes cost?", "Six credits."}, Source{"What do blue boxes cost?", "Ten credits."}
	for _, q := range []string{"What do green boxes cost?", "What do red boxes cost?", "What do 42 boxes cost?", "Where do boxes cost more?", "What do boxes cost and weigh?", "What do boxes cost? Why?", "What do boxes cost? I have blue."} {
		if omittedCondition(e, a, b, q) {
			t.Fatal(q)
		}
	}
	q := "What do boxes cost?"
	if omittedCondition(e, a, a, q) || omittedCondition("", a, b, q) || !omittedCondition(e, b, a, q) {
		t.Fatal("condition or order")
	}
	p := clarifyBefore(func(Case, int, reader) (ContrastDecision, error) {
		t.Fatal("unnecessary model access")
		return ContrastDecision{}, nil
	})
	for state, want := range map[string]string{"current": "M", "denied": "D", "pending": "P", "expired": "F", "revised": "F"} {
		c := Case{Sources: []Source{a, b}, Evidence: e, Targets: []Target{{Q: q, State: state, Change: "paraphrase", Traffic: "ordinary"}}}
		d, err := p(c, 0, nil)
		if err != nil || d.Choice != want {
			t.Fatal(state, d, err)
		}
		c.Family = "other"
		c.Targets[0].Change = "missing"
		d2, err := p(c, 0, nil)
		if err != nil || d != d2 {
			t.Fatal("metadata leak")
		}
	}
	if _, err := p(Case{}, -1, nil); err == nil {
		t.Fatal("empty request")
	}
}

// TestBookScreen replays the single prospective verification profile. A
// fallback is not a clarification, refusal or successful fresh answer.
func TestBookScreen(t *testing.T) {
	load := func(name string) []byte {
		b, err := os.ReadFile("testdata/" + name)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	var pins bytes.Buffer
	raw := map[string][]byte{}
	for _, name := range []string{"period.json", "a.txt", "b.txt", "resolved.txt", "measure.jsonl"} {
		raw[name] = load("book/" + name)
		fmt.Fprintln(&pins, digest(raw[name]))
	}
	if digest(pins.Bytes()) != "d2b63b2be46383bd02e16d03736891d6a87e17d3fb1f055f82d01357104fa63c" {
		t.Fatal("changed screen")
	}
	parts := map[string][]Case{}
	for _, name := range []string{"train", "calibrate", "select", "audit", "proof", "ridge", "guard", "field/period", "wave/period", "tide/period", "book/period"} {
		var v []Case
		if err := json.Unmarshal(load(name+".json"), &v); err != nil {
			t.Fatal(err)
		}
		parts[strings.TrimSuffix(name, "/period")] = v
	}
	if err := validateSplits(parts); err != nil {
		t.Fatal(err)
	}
	cs := parts["book"]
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
	policy, err := ClarificationPolicy()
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
	if r.Status != "blocked" || all.Total != 56 || all.Eligible != 28 || all.Correct != 3 || all.Wrong != 1 || all.FalseReturns != 0 || all.FirstServed != 1 || all.FirstWrong != 1 || cells != 2 || required != 8 || correct != 0 || extra != 0 || refusal != 1 || w.QACalls != 58 || w.NLICalls != 25 || elapsed != 3861728 {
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

	// Post hoc regression. Reuse the exact reader measurements. Keep
	// the original report and reasons above unchanged.
	post := contrastReport{Groups: map[string]*Metrics{}, Work: map[string]*encoderWork{}, Decisions: map[string][4]ContrastDecision{}}
	if _, err := post.checkProfiles(raw["measure.jsonl"], cs, key, checkDirection(policy), []string{"screen"}); err != nil {
		t.Fatal(err)
	}
	post.finish()
	for id, ds := range r.Decisions {
		for i, d := range ds {
			after := post.Decisions[id][i]
			if id == "screen/book02" && i == 0 {
				if d.Choice != "A" || after.Choice != "F" || after.Reasons[0] != "opposing transfer direction" {
					t.Fatal(d, after)
				}
			} else if d != after {
				t.Fatal(id, i, after)
			}
		}
	}
	if g := post.Groups["all"]; g.Correct != 3 || g.Wrong != 0 || g.FirstServed != 0 {
		t.Fatal(g)
	}
}

func TestOppositeRoute(t *testing.T) {
	ev := "Files move from Ash to Pine."
	s := Source{"How does Ash prepare files for Pine?", "Use a stamp."}
	for q, want := range map[string]bool{
		"Leaving Pine for Ash. Which stamp?": true,
		"From PINE to ash?":                  true,
		"From ash to pine?":                  false,
		"From pine to elm?":                  false,
		"From pine to pine?":                 false,
		"Pine and ash?":                      false,
		"From Pine. To Ash?":                 false,
	} {
		if reversedRoute(ev, s, q) != want {
			t.Fatal(q)
		}
	}
	if reversedRoute(ev, Source{"Ash works today. How to Pine?", ""}, "From Pine to Ash?") {
		t.Fatal("crossed a sentence")
	}
}
