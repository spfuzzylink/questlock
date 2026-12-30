package shadow

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// TestFocusedComparison verifies the fixed matched comparison offline. All
// four profiles use the same cases. Only the first informs coverage.
func TestFocusedComparison(t *testing.T) {
	const dir = "testdata/tide/"
	load := func(path string) []byte {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	parts := map[string][]Case{}
	for _, name := range []string{"field", "wave", "tide"} {
		var group []Case
		if err := json.Unmarshal(load("testdata/"+name+"/period.json"), &group); err != nil {
			t.Fatal(err)
		}
		parts[name] = group
	}
	if err := validateSplits(parts); err != nil {
		t.Fatal(err)
	}
	cs := parts["tide"]
	grades := func(path string, subset []Case) Labels {
		v, err := labels(load(dir+path+".txt"), subset)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	a, b, keys := grades("a", cs), grades("b", cs), grades("resolved", cs)
	judge := grades("judgments", []Case{cs[7], cs[11]})
	for id, x := range a {
		if x != b[id] {
			x = judge[id]
		}
		if x != keys[id] {
			t.Fatal("unresolved label", id)
		}
	}
	p, err := FocusedPolicy()
	if err != nil {
		t.Fatal(err)
	}
	r := contrastReport{Groups: map[string]*Metrics{}, Work: map[string]*encoderWork{}, Decisions: map[string][4]ContrastDecision{}}
	checks, err := r.checks(load(dir+"measure.jsonl"), cs, keys, p)
	if err != nil {
		t.Fatal(err)
	}
	var calls int64
	for name, w := range r.Work {
		calls += w.QACalls + w.NLICalls
		t.Log(name, *w)
	}
	if calls > 1456 {
		t.Fatal("read cap")
	}
	t.Log("proposals", *r.Groups["all"])
	var tr ContrastFresh
	var outcomes []Grade
	if err := canonical(dir+"trace.json", &tr); err != nil {
		t.Fatal(err)
	}
	if err := canonical(dir+"grades.json", &outcomes); err != nil {
		t.Fatal(err)
	}
	r.Profiles, err = CompareContrast(cs, keys, tr, outcomes, checks)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.includeDevelopment(cs, keys, tr, outcomes, checks); err != nil {
		t.Fatal(err)
	}
	r.quality(cs, keys, tr, outcomes)
	r.finish()
	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("matched", string(data))
	m := r.Groups["all"]
	if calls != 488 || m.Eligible != 29 || m.Correct != 6 || m.Wrong != 0 || m.Missed != 23 || m.FirstServed != 1 {
		t.Fatal("changed verification result", m, calls)
	}
	for _, profile := range r.Profiles {
		if profile.Permitted != 54 || profile.FreshCorrect != 45 || profile.Correct != 46 || profile.Required != 2 || profile.Clarified != 0 || profile.Regressions != 0 || profile.Savings[1].LowerMS >= 0 {
			t.Fatal("changed matched outcome", profile)
		}
	}
	if r.Status != "blocked" {
		t.Fatal("synthetic result must stay blocked")
	}
}

// Pin exact cases, independent grades, resolutions and measurements. Any
// correction requires an explicit decision about which results it invalidates.
func TestScreenEvidence(t *testing.T) {
	h := sha256.New()
	for _, group := range []string{"field", "wave", "tide"} {
		paths, err := filepath.Glob(filepath.Join("testdata", group, "*"))
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range paths {
			b, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			fmt.Fprintln(h, filepath.ToSlash(path))
			fmt.Fprintln(h, digest(b))
		}
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != "ac1b2c414d396efd0c0e6f83c81aa38c7fea42d250432341dae75845aea9560d" {
		t.Fatal("changed prospective evidence")
	}
}
