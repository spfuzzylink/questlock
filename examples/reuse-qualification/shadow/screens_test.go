package shadow

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"strings"
	"testing"
)

func TestCompetingFocus(t *testing.T) {
	e := "Silk spools cost six credits. Wool spools cost ten credits."
	silk, wool := Source{"What is the silk price?", "Silk spools cost six credits."}, Source{"How much for wool?", "Wool spools cost ten credits."}
	for _, q := range []string{"I also ordered silk. What do wool spools cost?", "Silk arrived! How much for wool?", "Price for wool spools?"} {
		if !competingFocus(q, e, silk, wool) || competingFocus(q, e, wool, silk) {
			t.Fatal(q)
		}
	}
	if competingFocus("What do spools cost?", e, silk, wool) {
		t.Fatal("no discriminating evidence")
	}
}

// Replay each original screen exactly before testing the later veto on
// the same measurements. The latter is regression evidence only.
func TestProspectiveScreens(t *testing.T) {
	parts := map[string][]Case{}
	for _, tc := range []struct {
		name                         string
		build                        func() (Policy, error)
		calls, correct, wrong, cells int
	}{{"field", ContextualPolicy, 66, 4, 0, 4}, {"wave", AdaptivePolicy, 74, 7, 1, 7}} {
		load := func(name string) []byte {
			b, err := os.ReadFile("testdata/" + tc.name + "/" + name)
			if err != nil {
				t.Fatal(err)
			}
			return b
		}
		var cases []Case
		if err := json.Unmarshal(load("period.json"), &cases); err != nil {
			t.Fatal(err)
		}
		parts[tc.name] = cases
		if err := validateSplits(parts); err != nil {
			t.Fatal(err)
		}
		grades := func(name string) Labels {
			v, err := labels(load(name+".txt"), cases)
			if err != nil {
				t.Fatal(err)
			}
			return v
		}
		a, b, key := grades("a"), grades("b"), grades("resolved")
		for id, first := range a {
			if first != b[id] {
				if id != "wave02" {
					t.Fatal(id)
				}
				v, err := labels(load("judgments.txt"), cases[1:2])
				if err != nil {
					t.Fatal(err)
				}
				first = v[id]
			}
			if key[id] != first {
				t.Fatal(id)
			}
		}
		policy, err := tc.build()
		if err != nil {
			t.Fatal(err)
		}
		r := contrastReport{Groups: map[string]*Metrics{}}
		dec := json.NewDecoder(bytes.NewReader(load("measure.jsonl")))
		dec.DisallowUnknownFields()
		calls, post := 0, 0
		for _, c := range cases {
			var m struct {
				Begin  string
				Repeat int
			}
			var row sequenceRecord
			if dec.Decode(&m) != nil || m.Begin != c.ID || m.Repeat != 0 || dec.Decode(&row) != nil || row.ElapsedUS <= 0 {
				t.Fatal(c.ID)
			}
			calls += len(row.Result.Steps)
			ds, err := row.Result.replay(c, policy)
			if err != nil {
				t.Fatal(err)
			}
			r.add(c, key[c.ID], ds)
			for i, d := range ds {
				if !validContrastDecision(c.Targets[i].State, d.Choice, key[c.ID].Targets[i]) {
					t.Fatal(c.ID, i)
				}
				t.Log(tc.name, c.ID, i, d.Choice, d.Reasons)
			}
			if tc.name == "wave" {
				checked, err := row.Result.replay(c, focused(policy))
				if err != nil {
					t.Fatal(err)
				}
				for i, x := range checked {
					if x.Choice == "A" || x.Choice == "B" {
						if !key[c.ID].Valid(c, i, int(x.Choice[0]-'A')) {
							t.Fatal("missed distractor", c.ID, i)
						}
						post++
					}
				}
			}
		}
		r.finish()
		cells := 0
		for k, v := range r.Groups {
			if strings.HasPrefix(k, "cell/") && v.Correct*5 >= v.Total {
				cells++
			}
		}
		all := r.Groups["all"]
		if dec.Decode(new(any)) != io.EOF || calls != tc.calls || all.Eligible != 28 || all.Correct != tc.correct || all.Wrong != tc.wrong || cells != tc.cells || tc.name == "wave" && post != 7 {
			t.Fatal(tc.name, calls, all, cells, post)
		}
	}
}

// These are development regressions. Hyperparameter selection used the
// same folds. Never treat them as independent estimates of deployment risk.
func TestScreenDevelopment(t *testing.T) {
	cases, err := ContrastDevelopment()
	if err != nil {
		t.Fatal(err)
	}
	obs, err := readContrast(developmentReads, cases, 1)
	if err != nil {
		t.Fatal(err)
	}
	keys, err := developmentLabels()
	if err != nil {
		t.Fatal(err)
	}
	type counts struct{ correct, wrong, calls int }
	var totals, full [4]counts
	for _, omit := range []string{"train", "calibrate", "select", "audit", "new", "hold", "final", ""} {
		w, err := fitRidge(cases, obs, keys, omit)
		if err != nil {
			t.Fatal(err)
		}
		policies := []Policy{w.choose, w.contextual, w.adaptive, focused(w.adaptive)}
		var fold [4]counts
		for n, c := range cases {
			if !strings.HasPrefix(c.ID, omit) {
				continue
			}
			for j, policy := range policies {
				counter := &fold[j]
				d, err := policy.sequence(c, func(s bool, i, col int, a, b string, qa bool) (Readout, error) {
					counter.calls++
					return obs[n].Result.lookup(s, i, col, a, b, qa)
				})
				if err != nil {
					t.Fatal(err)
				}
				for i, v := range d {
					if v.Choice != "A" && v.Choice != "B" {
						continue
					}
					if keys[c.ID].Valid(c, i, int(v.Choice[0]-'A')) {
						counter.correct++
					} else {
						counter.wrong++
						t.Log("wrong", omit, c.ID, i, j)
					}
				}
			}
		}
		if omit == "" {
			full = fold
			continue
		}
		for j, c := range fold {
			totals[j].calls += c.calls
			totals[j].correct += c.correct
			totals[j].wrong += c.wrong
		}
		t.Log(omit, fold)
	}
	t.Log("folds", totals, "full fit", full)
	if totals[0] != (counts{75, 0, 1175}) || totals[1] != (counts{68, 0, 882}) || totals[2] != (counts{88, 0, 730}) || totals[3] != (counts{88, 0, 730}) || full[1].correct != 70 || full[2].correct != 90 || full[1].wrong+full[2].wrong+full[3].wrong != 0 {
		t.Fatal("development decision changed")
	}
}
