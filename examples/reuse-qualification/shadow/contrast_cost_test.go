package shadow

import (
	"fmt"
	"math"
	"testing"
)

type contrastFixture struct {
	cases  []Case
	keys   Labels
	trace  ContrastFresh
	grades []Grade
	checks []ContrastCheck
}

func (f contrastFixture) compare() ([]ContrastProfile, error) {
	return CompareContrast(f.cases, f.keys, f.trace, f.grades, f.checks)
}

// Entirely synthetic, including answers, checks and timings. The last
// organization has two permitted calls and no current source.
func syntheticContrast() contrastFixture {
	f := contrastFixture{keys: Labels{}}
	for j := range 14 {
		c := Case{ID: fmt.Sprintf("proof%02d", j+1), Org: fmt.Sprintf("group%d", j), Sources: make([]Source, 2)}
		states := [4]string{"current", "current", "current", "current"}
		l := Label{"YY", "AMXR"}
		if j == 13 {
			states = [4]string{"expired", "revised", "denied", "pending"}
			l.Targets = "FMDP"
		}
		for _, state := range states {
			c.Targets = append(c.Targets, Target{State: state})
		}
		f.keys[c.ID] = l
		f.cases = append(f.cases, c)
	}
	plan := Plan(Study{Audit: f.cases})
	f.trace = ContrastFresh{plan.Attempts, plan.WallMS, 2 << 30}
	for n := range f.trace.Attempts {
		a := &f.trace.Attempts[n]
		f.trace.WallMS[a.Profile] = 6500
		if n%4 == 0 {
			d := [4]string{"A", "F", "F", "F"}
			j := n / 4 % 14
			if j == 13 {
				d = [4]string{"F", "F", "D", "P"}
			}
			f.checks = append(f.checks, ContrastCheck{ID: f.cases[j].ID, Profile: a.Profile, Decisions: d, CostUS: 10000})
			if a.Profile == "loaded-1" && j%2 == 1 {
				a.QueueMS = 500
			}
		}
		a.Joint = Event{Status: "blocked"}
		if a.Fresh.Status == "blocked" {
			continue
		}
		h := digest([]byte("synthetic " + a.ID))
		a.Fresh = Event{Status: "complete", Hash: h, In: 20, Out: 3, MS: 100, WaitMS: 2}
		a.Exact = Event{Status: "complete", Hash: h, MS: 7}
		if n < 56 {
			f.grades = append(f.grades, Grade{ID: a.ID, Hash: h, First: true, Second: true, Final: true})
		}
	}
	f.checks[0].ColdUS = 112000
	return f
}

func TestContrastCost(t *testing.T) {
	f := syntheticContrast()
	profiles, err := f.compare()
	if err != nil || len(profiles) != 4 {
		t.Fatal(err, len(profiles))
	}
	// Thirteen clusters save 100 - 10 - 2 ms, the last pays 10 + 2 ms.
	mean := 1132.0 / 54
	ss := 13*math.Pow(88-4*mean, 2) + math.Pow(-12-2*mean, 2)
	lower := mean - 1.771*math.Sqrt(14*ss/13)/54
	for _, p := range profiles {
		if p.Permitted != 54 || p.Denied != 1 || p.Pending != 1 || p.CorrectReturns != 13 || p.WrongReturns != 0 ||
			p.Clarified != 14 || p.Required != 14 || p.FreshCorrect != 54 || p.Correct != 54 || p.Input != 1080 || p.Output != 162 ||
			p.CostUS != 140000 || p.ColdMS != 28 || p.FreshMS != 5400 || p.AvoidedMS != 1300 || p.WallMS != 6500 ||
			p.Fresh != [2]float64{100, 100} || p.Exact != [2]float64{7, 7} || p.Wait != [2]float64{2, 2} || len(p.Savings) != 3 {
			t.Fatalf("wrong profile %+v", p)
		}
		queue := [2]float64{}
		if p.Profile == "loaded-1" {
			queue[1] = 500
		}
		if p.Queue != queue {
			t.Fatal(p.Queue)
		}
		for i, s := range p.Savings {
			if s.PenaltyMS != []int{0, 500, 5000}[i] || s.FirstProfitableN != 2 ||
				math.Abs(s.MeanMS-mean) > 1e-9 || math.Abs(s.LowerMS-lower) > 1e-9 {
				t.Fatalf("wrong cluster comparison %+v", s)
			}
		}
	}
}

func TestContrastCostQuality(t *testing.T) {
	f := syntheticContrast()
	// A second answer to the same target receives its own negative grade.
	a := &f.trace.Attempts[0]
	a.Fresh.Hash = digest([]byte("different answer"))
	a.Exact.Hash = a.Fresh.Hash
	if _, err := f.compare(); err == nil {
		t.Fatal("accepted changed answer without separate review")
	}
	f.grades = append(f.grades, Grade{ID: a.ID, Hash: a.Fresh.Hash, Reason: "wrong actor"})
	f.keys[f.cases[1].ID] = Label{"NY", "AMXR"}
	f.checks[2].Decisions[0] = "B"
	profiles, err := f.compare()
	if err != nil {
		t.Fatal(err)
	}
	p := profiles[0]
	if p.FreshCorrect != 53 || p.Correct != 52 || p.Gains != 1 || p.Regressions != 2 ||
		p.CorrectReturns != 11 || p.WrongReturns != 2 || profiles[1].Gains != 0 ||
		p.Savings[1].MeanMS != 632.0/54 || p.Savings[2].MeanMS != -3868.0/54 || p.Savings[2].FirstProfitableN != 0 {
		t.Fatalf("quality changes not charged correctly %+v", p)
	}
	// A reused answer never resolves a required clarification.
	f.checks[0].Decisions[1] = "A"
	profiles, err = f.compare()
	if err != nil || profiles[0].Clarified != 13 || profiles[0].Required != 14 {
		t.Fatal("missing clarification", err)
	}
}

func TestContrastCostAllFresh(t *testing.T) {
	f := syntheticContrast()
	for i := range f.checks {
		f.checks[i].Decisions[0] = "F"
	}
	profiles, err := f.compare()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range profiles {
		if p.AvoidedMS != 0 || p.CorrectReturns+p.WrongReturns != 0 || p.FreshCorrect != p.Correct {
			t.Fatalf("fresh-only fallback changed quality %+v", p)
		}
		for _, s := range p.Savings {
			if s.MeanMS != -168.0/54 || s.FirstProfitableN != 0 {
				t.Fatalf("missing cost on abstention %+v", s)
			}
		}
	}
}

func TestContrastCostRejectsUnmatchedWork(t *testing.T) {
	for name, change := range map[string]func(*contrastFixture){
		"cases":            func(f *contrastFixture) { f.cases = f.cases[:13] },
		"org":              func(f *contrastFixture) { f.cases[1].Org = f.cases[0].Org },
		"targets":          func(f *contrastFixture) { f.cases[0].Targets = nil },
		"label":            func(f *contrastFixture) { f.keys[f.cases[0].ID] = Label{"YN", "A"} },
		"state":            func(f *contrastFixture) { f.cases[0].Targets[0].State = "unknown" },
		"check":            func(f *contrastFixture) { f.checks = f.checks[:55] },
		"profile":          func(f *contrastFixture) { f.checks[1].Profile = "loaded-2" },
		"order":            func(f *contrastFixture) { f.checks[1].ID = f.checks[0].ID },
		"cost":             func(f *contrastFixture) { f.checks[2].CostUS = 0 },
		"overflow":         func(f *contrastFixture) { f.checks[2].CostUS = math.MaxInt64 },
		"startup":          func(f *contrastFixture) { f.checks[0].ColdUS = 0 },
		"repeated startup": func(f *contrastFixture) { f.checks[14].ColdUS = 100 },
		"decision":         func(f *contrastFixture) { f.checks[0].Decisions[0] = "?" },
		"expired":          func(f *contrastFixture) { f.checks[13].Decisions[0] = "A" },
		"revised":          func(f *contrastFixture) { f.checks[13].Decisions[1] = "B" },
		"denied":           func(f *contrastFixture) { f.checks[13].Decisions[2] = "F" },
		"pending":          func(f *contrastFixture) { f.checks[13].Decisions[3] = "D" },
		"grade":            func(f *contrastFixture) { f.grades = f.grades[1:] },
		"duplicate":        func(f *contrastFixture) { f.grades = append(f.grades, f.grades[0]) },
		"hash":             func(f *contrastFixture) { f.grades[0].Hash = f.grades[1].Hash },
		"review":           func(f *contrastFixture) { f.grades[0].First = false },
		"final":            func(f *contrastFixture) { f.grades[0].Final = false; f.grades[0].Reason = "reversed both" },
		"memory":           func(f *contrastFixture) { f.trace.MinAvailableBytes = 0 },
		"wall":             func(f *contrastFixture) { f.trace.WallMS["idle-1"] = 100 },
		"attempts":         func(f *contrastFixture) { f.trace.Attempts = f.trace.Attempts[:223] },
		"worker":           func(f *contrastFixture) { f.trace.Attempts[1].Worker = 2 },
		"queue":            func(f *contrastFixture) { f.trace.Attempts[1].QueueMS = math.NaN() },
		"wait":             func(f *contrastFixture) { f.trace.Attempts[1].Fresh.WaitMS = 101 },
		"joint":            func(f *contrastFixture) { f.trace.Attempts[1].Joint.Status = "unattempted" },
		"blocked":          func(f *contrastFixture) { f.trace.Attempts[55].Fresh = f.trace.Attempts[0].Fresh },
		"error":            func(f *contrastFixture) { f.trace.Attempts[1].Fresh.Status = "error" },
		"unattempted":      func(f *contrastFixture) { f.trace.Attempts[1].Exact = Event{Status: "unattempted"} },
		"replay":           func(f *contrastFixture) { f.trace.Attempts[1].Exact.Hash = f.trace.Attempts[0].Fresh.Hash },
		"exact usage":      func(f *contrastFixture) { f.trace.Attempts[1].Exact.In = 1 },
		"ledger": func(f *contrastFixture) {
			for i := range 54 {
				f.trace.Attempts[i].Fresh.In = 2000
			}
		},
	} {
		f := syntheticContrast()
		change(&f)
		if p, err := f.compare(); err == nil || p != nil {
			t.Errorf("accepted %s", name)
		}
	}
}
