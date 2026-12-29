package shadow

import "testing"

func observed(s Study) (Trace, []Grade) {
	tr := Plan(s)
	for j, row := range tr.Index {
		for k, e := range row.Calls {
			if e.Status != "blocked" {
				tr.Index[j].Calls[k] = Event{Status: "complete", In: 11, MS: 1}
			}
		}
		tr.Cosines[row.ID] = Similarity{}
	}
	var grades []Grade
	for j := range tr.Attempts {
		a := &tr.Attempts[j]
		if a.Fresh.Status == "blocked" {
			continue
		}
		h := digest([]byte("No evidence"))
		a.Fresh = Event{Status: "complete", Hash: h, In: 100, Out: 3, MS: 2}
		a.Exact = Event{Status: "complete", Hash: h, MS: 1}
		if a.Joint.Status != "blocked" {
			a.Joint = Event{Status: "complete", Choice: "F", Hash: digest([]byte("F")), In: 100, Out: 2, MS: 2}
		}
		if a.Profile == "idle-1" {
			grades = append(grades, Grade{ID: a.ID, Hash: h, First: true, Second: true, Final: true})
		}
	}
	for j := range tr.Controls {
		r := &tr.Controls[j]
		if r.Check.Status == "blocked" {
			continue
		}
		r.Check = Event{Status: "complete", In: 100, Out: 12, MS: 1, Choice: "F"}
		c := s.Audit[j/4]
		h := Hybrid(c, j%4, tr.Cosines[c.ID])
		r.Pick = 0
		if h[1] > h[0] {
			r.Pick = 1
		}
	}
	return tr, grades
}

func TestTraceValidation(t *testing.T) {
	s, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	tr, g := observed(s)
	if _, err = tr.Validate(s, g); err != nil {
		t.Fatal(err)
	}
	if _, err = tr.Validate(s, g[1:]); err == nil {
		t.Fatal("accepted partial grading")
	}
	if _, err = tr.Validate(s, append(g, g[0])); err == nil {
		t.Fatal("accepted duplicate grade")
	}
	for name, f := range map[string]func(*Trace, []Grade){
		"grade":   func(_ *Trace, g []Grade) { g[0].Hash = digest([]byte("tampered")) },
		"partial": func(t *Trace, _ []Grade) { t.Attempts = t.Attempts[1:] },
		"worker":  func(t *Trace, _ []Grade) { t.Attempts[0].Worker++ },
		"replay":  func(t *Trace, _ []Grade) { t.Attempts[0].Exact.Hash = digest([]byte("wrong")) },
		"usage":   func(t *Trace, _ []Grade) { t.Attempts[0].Exact.In = 3 },
		"missing": func(t *Trace, _ []Grade) { t.Attempts[0].Fresh.In = 0 },
		"verdict": func(t *Trace, _ []Grade) { t.Attempts[0].Joint.Choice = "B" },
		"unauthorized": func(t *Trace, _ []Grade) {
			for i, a := range t.Attempts {
				if a.Fresh.Status == "blocked" {
					t.Attempts[i].Fresh = t.Attempts[0].Fresh
					break
				}
			}
		},
		"candidate":  func(t *Trace, _ []Grade) { t.Controls[0].Pick = 1 - t.Controls[0].Pick },
		"index":      func(t *Trace, _ []Grade) { delete(t.Cosines, t.Index[0].ID) },
		"cosine":     func(t *Trace, _ []Grade) { t.Cosines[t.Index[0].ID] = Similarity{Pair: 1.1} },
		"unfinished": func(t *Trace, _ []Grade) { t.Index[0].Calls[0].Status = "error" },
	} {
		tr, g := observed(s)
		f(&tr, g)
		if _, err = tr.Validate(s, g); err == nil {
			t.Errorf("accepted %s", name)
		}
	}
}
func TestStoppedTrace(t *testing.T) {
	s, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	tr := Plan(s)
	tr.Index[0].Calls[0].Status = "error"
	if _, err = tr.Validate(s, nil); err != nil {
		t.Fatal(err)
	}
	if !Skip(Case{Targets: []Target{{State: "pending"}}}, 0, Similarity{}) {
		t.Fatal("pending work")
	}
}

// A peer can finish its in-flight request after a stop. A serialized worker
// cannot advance to the next request or retry the failed one.
func TestStoppedWorkerCannotContinue(t *testing.T) {
	s, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	tr, g := observed(s)
	plan := Plan(s)
	n := 3 * 56
	tr.Controls = plan.Controls
	copy(tr.Attempts[n+1:], plan.Attempts[n+1:])
	tr.Attempts[n].Joint = Event{Status: "error"}
	full, _ := observed(s)
	// The peer's first target is pending. Its next request can be in flight.
	peer := n + 5
	if full.Attempts[peer].Exact.Status != "complete" || full.Attempts[peer].Worker == tr.Attempts[n].Worker {
		t.Fatal("fixture must exercise an actual concurrent completion")
	}
	tr.Attempts[peer] = full.Attempts[peer]
	if _, err = tr.Validate(s, g); err != nil {
		t.Fatalf("in-flight peer: %v", err)
	}
	tr.Attempts[n+1] = full.Attempts[n+1]
	if _, err = tr.Validate(s, g); err == nil {
		t.Fatal("accepted later work on stopped worker")
	}
}
