package shadow

import (
	"bytes"
	"encoding/json"
	"errors"
	"maps"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestContrastDev(t *testing.T) {
	cases, err := ContrastDevelopment()
	if err != nil {
		t.Fatal(err)
	}
	labels, err := developmentLabels()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("testdata/contrast-dev.jsonl")
	if err != nil || digest(data) != "d70423bff27fff4a21df2364756086d26b59ebf21fa1ca761a0f81139f15a3db" {
		t.Fatal("changed development data")
	}
	rows, err := readContrast(data, cases, 1)
	if err != nil {
		t.Fatal(err)
	}
	expected := [10][2]int{{53, 5}, {44, 2}, {40, 1}, {36, 0}, {35, 0}, {35, 0}, {32, 0}, {31, 0}, {29, 0}, {24, 0}}
	first := -1.
	for n, floor := range []float64{0, .001, .01, .05, .07, .1, .25, .5, .8, .9} {
		var yes, bad int
		for k, c := range cases {
			for i, tar := range c.Targets {
				d, err := decide(c, i, floor, rows[k].Result.lookup)
				if err != nil {
					t.Fatal(err)
				}
				if d.Choice == "A" || d.Choice == "B" {
					j := int(d.Choice[0] - 'A')
					if labels[c.ID].Valid(c, i, j) {
						yes++
					} else {
						bad++
						if floor == 0 {
							t.Log(c.ID, d.Scores[j], c.Sources[j], tar.Q)
						}
					}
				}
			}
		}
		if expected[n] != [2]int{yes, bad} {
			t.Errorf("development point %g changed: %d correct %d wrong", floor, yes, bad)
		}
		if first < 0 && bad == 0 && yes > 0 {
			first = floor
		}
		t.Log(floor, yes, bad)
	}
	if first != contrastFloor {
		t.Fatal("unexpected floor")
	}
}

func TestContrastFreeze(t *testing.T) {
	cs, err := ContrastCases()
	if err != nil {
		t.Fatal(err)
	}
	ridge, err := RidgeCases()
	if err != nil {
		t.Fatal(err)
	}
	for path, pin := range map[string]string{
		"testdata/ridge-first.txt":    "6110a59be90d120a7b6476d45f4ee434624920faf2bf05a99f326549ea3454b9",
		"testdata/ridge-second.txt":   "51230c646a4a49eae89ebd90457c8ee7147d4a87a998aded1ccc4a0eee49d9e3",
		"testdata/ridge-resolved.txt": "9c4d6528665142d3e73b997b8433f3465197c18dec179a067d0e2cf03eb8f0de",
		"contrast_model.go":           "a277c4b5e288882273d85b1f4d298a0f9c9607830e5371d8e24233b92b3ab868",
		"contrast/plan.md":            "7f1c3df9ae15441ec816babfcb04d74b8e761034b3c4664c3c3d30d8e0a92685",
		"testdata/proof-first.txt":    "41cd5c0714cff1b7e4d872a308c094a0f5cb5c54e468f22fe58aabb8c47aaf88",
		"testdata/proof-second.txt":   "2be98b828b3eceeb563fc6ea48de62ed5e077fb7d9e7c72eebdaf1fa7b614a12",
		"testdata/proof-resolved.txt": "d72ce2ac2d2476e2f9c06ef28aa04d7ef3acb06c1bd24676c0fa80aa4f1d3ad4",
	} {
		data, err := os.ReadFile(path)
		if err != nil || digest(data) != pin {
			t.Fatal("changed frozen input", path)
		}
		if strings.HasSuffix(path, ".txt") {
			cases, period := cs, "proof"
			if strings.Contains(path, "ridge") {
				cases, period = ridge, "ridge"
			}
			got, err := labels(data, cases)
			if err != nil {
				t.Fatal(err)
			}
			resolved, _ := fixtures.ReadFile("testdata/" + period + "-resolved.txt")
			want, err := labels(resolved, cases)
			if err != nil || !maps.Equal(got, want) {
				t.Fatal("unresolved reviews")
			}
		}
	}
}

func TestContrastBoundaries(t *testing.T) {
	if !unverifiedChange("Who approves the refund?", "Who receives the refund Mira approves?") ||
		!unverifiedChange("Who sends the kiln inspection report?", "Who gets the kiln inspection report?") ||
		!unverifiedChange("Does Sam owe Ace?", "Does Ace owe Sam?") ||
		!unverifiedChange("How many days before departure?", "How many hours before departure?") {
		t.Fatal("role or unit reversal not rejected")
	}
	if literalSupport(Source{A: "20"}, "A $20 fee", Readout{Start: 3, End: 5}) ||
		literalSupport(Source{A: "20"}, "A 20% fee", Readout{Start: 2, End: 4}) ||
		literalSupport(Source{A: "20 or more"}, "A 20 fee", Readout{Start: 2, End: 4}) ||
		!literalSupport(Source{A: "€20."}, "A €20 fee", Readout{Start: 2, End: 5}) {
		t.Fatal("literal support changed")
	}
	for _, v := range []Readout{{Start: -1, End: 1, Tokens: 2, US: 1}, {Start: 0, End: 3, Tokens: 3, US: 1}, {Start: 0, End: 1, Tokens: 513, US: 1}, {Start: 0, End: 1, Tokens: 4, US: 0}, {Start: 0, End: 1, Tokens: 3, US: 1, Score: math.NaN()}} {
		if v.valid("π") {
			t.Fatal("invalid interval or observation accepted")
		}
	}
}

func TestContrastSequence(t *testing.T) {
	c := Case{ID: "control", Evidence: "Lee approves refunds.", Sources: []Source{{"Who is the reviewer for refunds?", "Lee"}, {"Where is the desk?", "upstairs"}}, Targets: []Target{{State: "denied"}, {State: "pending"}, {State: "expired"}, {State: "revised"}}}
	noRead := func(_, _ string, _ bool) (Readout, int64, error) {
		t.Fatal("unexpected inference")
		return Readout{}, 0, nil
	}
	empty, err := Policy(strictPolicy).ReadSequential(c, noRead)
	if err != nil {
		t.Fatal(err)
	}
	ds, err := empty.replay(c, strictPolicy)
	if err != nil || ds[0].Choice != "D" || ds[1].Choice != "P" || ds[2].Choice != "F" || ds[3].Choice != "F" {
		t.Fatal("incorrect stops", ds, err)
	}
	for i := 0; i < 2; i++ {
		c.Targets[i] = Target{Q: "Who approves a refund?", State: "current"}
	}
	fail := errors.New("inference unavailable")
	if _, err := Policy(strictPolicy).ReadSequential(c, func(_, _ string, _ bool) (Readout, int64, error) { return Readout{}, 0, fail }); !errors.Is(err, fail) {
		t.Fatal("missing stop")
	}
	calls := 0
	seq, err := Policy(strictPolicy).ReadSequential(c, func(a, b string, qa bool) (Readout, int64, error) {
		calls++
		v := Readout{Tokens: 10, US: 50, Score: .96}
		if qa {
			v.End = 3
			if a == c.Sources[1].Q {
				v.Score = -2
			}
		}
		return v, 1000, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	d, err := seq.replay(c, strictPolicy)
	if err != nil || d[0].Choice != "A" || d[1].Choice != "A" || calls != 6 {
		t.Fatal("source not shared within case", calls, d, err)
	}
	for _, steps := range [][]ContrastStep{seq.Steps[1:], seq.Steps[:len(seq.Steps)-1], append(slices.Clone(seq.Steps), seq.Steps[0])} {
		bad := seq
		bad.Steps = steps
		if _, err := bad.replay(c, strictPolicy); err == nil {
			t.Fatal("accepted incomplete or extra read")
		}
	}
	c.Sources[1] = c.Sources[0]
	d, err = Policy(strictPolicy).sequence(c, func(_ bool, _, _ int, _, _ string, qa bool) (Readout, error) {
		v := Readout{Tokens: 10, US: 50, Score: .96}
		if qa {
			v.End = 3
		}
		return v, nil
	})
	if err != nil || d[0].Choice != "F" || d[0].Reasons[0] != "competing" {
		t.Fatal("accepted competing candidates", d, err)
	}
}

func TestContrastEarlyExitMatchesEager(t *testing.T) {
	cases, err := ContrastDevelopment()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile("testdata/contrast-dev.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := readContrast(data, cases, 1)
	if err != nil {
		t.Fatal(err)
	}
	var used, all int
	for k, c := range cases {
		r := rows[k].Result
		for _, row := range r.Sources {
			all += len(row)
		}
		for _, row := range r.Targets {
			all += len(row)
		}
		ds, err := Policy(strictPolicy).sequence(c, func(source bool, i, j int, a, b string, qa bool) (Readout, error) {
			used++
			var first, second string
			switch {
			case source && j == 0:
				first, second = c.Evidence, c.Sources[i].A
			case source && j == 1:
				first, second = c.Sources[i].Q, c.Evidence
			case source && j == 2:
				first, second = c.Sources[i].Q, c.Sources[i].A
			case !source && j == 0:
				first, second = c.Targets[i].Q, c.Evidence
			case !source && j%2 == 1:
				first, second = c.Targets[i].Q, c.Sources[j/2].A
			case !source:
				first, second = c.Targets[i].Q, c.Sources[j/2-1].Q
			}
			if a != first || b != second || qa != (source && j > 0 || !source && (j == 0 || j%2 == 1)) {
				t.Fatal("changed reader inputs", c.ID, i, j)
			}
			return r.lookup(source, i, j, a, b, qa)
		})
		if err != nil {
			t.Fatal(err)
		}
		for i, d := range ds {
			want, err := decide(c, i, contrastFloor, r.lookup)
			if err != nil || want != d {
				t.Fatal("early exit changed selection", c.ID, i)
			}
		}
	}
	t.Logf("required %d of %d reads", used, all)
	if all != 2572 || used >= all {
		t.Fatal("unexpected work")
	}
}

func TestContrastOutOfFold(t *testing.T) {
	cs, err := ContrastDevelopment()
	if err != nil {
		t.Fatal(err)
	}
	keys, err := developmentLabels()
	if err != nil {
		t.Fatal(err)
	}
	rows, err := readContrast(developmentReads, cs, 1)
	if err != nil {
		t.Fatal(err)
	}
	var good, bad, observed int
	for _, part := range []string{"train", "calibrate", "select", "audit", "new", "hold", "final"} {
		w, err := fitRidge(cs, rows, keys, part)
		if err != nil {
			t.Fatal(err)
		}
		for k, c := range cs {
			if !strings.HasPrefix(c.ID, part) {
				continue
			}
			for i := range c.Targets {
				observed++
				d, err := w.choose(c, i, rows[k].Result.lookup)
				if err != nil {
					t.Fatal(err)
				}
				if d.Choice == "A" || d.Choice == "B" {
					if keys[c.ID].Valid(c, i, int(d.Choice[0]-'A')) {
						good++
					} else {
						bad++
						t.Log("wrong", c.ID, i)
					}
				}
			}
		}
	}
	t.Log("out of fold", observed, good, bad)
	if observed != 408 || good != 75 || bad != 0 {
		t.Fatal("development regression")
	}
}

func TestRidgeVetoes(t *testing.T) {
	for _, pair := range [][2]string{
		{"Who approves the refund?", "Who receives the refund Mira approves?"},
		{"What did the buyer send to the seller?", "What did the seller send to the buyer?"},
		{"Who sends the kiln inspection report?", "Who gets the kiln inspection report?"},
		{"In French, who signs the form?", "Who signs off on the form?"},
		{"How much for three devices?", "How much for two devices?"},
	} {
		if !ridgeChange(pair[0], pair[1]) {
			t.Error("missed changed intent", pair)
		}
	}
	for _, a := range []string{"$4", "20%", "15 minutes", "£24", "-17"} {
		if ridgeSupport("The fee is €4.", a, a, a, .999) {
			t.Error("accepted an unsupported amount", a)
		}
	}
}

func TestRidgeFreeze(t *testing.T) {
	for name, pin := range map[string]string{
		"contrast_fit.go":   "9c7e1dcb9562fd308145a7d9bae301d0dc96efa74c7cdda7eee490184fedeca7",
		"contrast_ridge.go": "9c7a5a86c5f96b7c94122eb83ee179ecae9932dd3d2b4bef35f52b111231a2ea",
		"contrast/ridge.md": "7f7aa29085346e8ed65b0a2fae4256a5abd667c7899caa9c68be64b82622064d",
	} {
		b, err := os.ReadFile(name)
		if err != nil || digest(b) != pin {
			t.Fatal("changed ridge policy", name)
		}
	}
}

func TestContrastTraceInvalid(t *testing.T) {
	dir := "../../../docs/benchmarks/reuse-qualification/contrast"
	data, err := os.ReadFile(dir + "/encoder.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	cs, err := ContrastCases()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := fixtures.ReadFile("testdata/proof-resolved.txt")
	if err != nil {
		t.Fatal(err)
	}
	keys, err := labels(raw, cs)
	if err != nil {
		t.Fatal(err)
	}
	validate := func(b []byte) error {
		r := contrastReport{Work: map[string]*encoderWork{}, Decisions: map[string][4]ContrastDecision{}, Groups: map[string]*Metrics{}}
		_, err := r.checks(b, cs, keys, strictPolicy)
		return err
	}
	if err := validate(data); err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string][2]string{
		"order":     {`"Repeat":0`, `"Repeat":1`},
		"duplicate": {`"Repeat":0`, `"Repeat":1,"Repeat":0`},
		"omission":  {`,"Repeat":0`, ""},
		"unknown":   {`"Repeat":0`, `"Repeat":0,"Extra":"field"`},
		"timing":    {`"ElapsedUS":6873`, `"ElapsedUS":1`},
		"read":      {`"Source":false`, `"Source":true`},
		"tokens":    {`"Tokens":68`, `"Tokens":513`},
	} {
		b := bytes.Replace(data, []byte(change[0]), []byte(change[1]), 1)
		if bytes.Equal(b, data) || validate(b) == nil {
			t.Error("accepted corrupt trace", name)
		}
	}
	if validate(append(slices.Clone(data), '[', ']')) == nil || validate(data[:len(data)/2]) == nil {
		t.Fatal("accepted incomplete or trailing observation")
	}
}

func TestContrastReplayFromPublicFiles(t *testing.T) {
	for _, folder := range []string{"contrast", "ridge", "guard"} {
		var out bytes.Buffer
		if err := ReplayContrast(&out, "../../../docs/benchmarks/reuse-qualification/"+folder, map[string]string{"contrast": "--report", "ridge": "--ridge-report", "guard": "--guard-report"}[folder]); err != nil {
			t.Fatal(err)
		}
		var r contrastReport
		if err := json.Unmarshal(out.Bytes(), &r); err != nil {
			t.Fatal(err)
		}
		g := r.Groups["all"]
		if folder == "guard" {
			if r.Status != "blocked" || r.Stopped == nil || r.Stopped.Completed != 14 || r.Stopped.FreshCorrect != 12 || r.Stopped.Deferred != 1 || r.Stopped.Unattempted != 201 || r.Stopped.Blocked != 8 || len(r.Profiles) != 0 || len(r.IncludingDevelopment) != 0 || r.PostStop == nil || r.PostStop.Completed != 25 || r.PostStop.FreshCorrect != 23 || r.PostStop.Incomplete != 1 || r.PostStop.Output != 1116 || r.PostStop.Input != 4298 || r.PostStop.Unattempted != 190 || g.Total != 56 || g.Served != 6 || g.Correct != 6 || g.Eligible != 27 || len(r.Decisions) != 56 || len(r.Work) != 4 {
				t.Fatal("partial study treated as complete")
			}
			continue
		}
		if r.Status != "blocked" || len(r.Work) != 4 || len(r.Profiles) != 4 || len(r.Quality) != 4 || len(r.Decisions) != 56 || g.Total != 56 || r.IndependentServedRequired != 561 {
			t.Fatalf("bad replay %s", folder)
		}
		if folder == "contrast" && (g.Eligible != 28 || g.Served != 1 || g.Wrong != 0 || g.FirstServed != 0 || g.ZeroErrorUpper != nil) {
			t.Fatal("changed sports result")
		}
		for _, p := range r.Profiles {
			work := r.Work[p.Profile]
			if p.Permitted != 54 || p.Denied != 1 || p.Pending != 1 || p.CorrectReturns != g.Correct || p.WrongReturns != g.Wrong || work.QACalls < 1 || work.NLICalls < 1 || work.PeakRSS <= 0 {
				t.Fatal("changed profile accounting", folder, p)
			}
			var reviewed, correct int
			for key, cell := range r.Quality[p.Profile] {
				if strings.HasPrefix(key, "cell/") {
					reviewed += cell.Permitted
					correct += cell.PolicyCorrect
				}
			}
			if reviewed != p.Permitted || correct != p.Correct {
				t.Fatal("quality mismatch")
			}
		}
	}
}

func TestContrastDevelopmentAmortization(t *testing.T) {
	f := syntheticContrast()
	ps, err := f.compare()
	if err != nil {
		t.Fatal(err)
	}
	var r contrastReport
	if err := r.includeDevelopment(f.cases, f.keys, f.trace, f.grades, f.checks); err != nil {
		t.Fatal(err)
	}
	if r.DevelopmentUS != 49522102 {
		t.Fatalf("development run %d us", r.DevelopmentUS)
	}
	for _, p := range ps {
		for i, actual := range r.IncludingDevelopment[p.Profile] {
			expected := p.Savings[i].MeanMS - 49522.102/(4*54)
			if math.Abs(actual.MeanMS-expected) > 1e-8 {
				t.Fatal("development cost omitted or charged more than once")
			}
		}
	}
}

func TestGuardedQualifiers(t *testing.T) {
	cs, err := RidgeCases()
	if err != nil {
		t.Fatal(err)
	}
	c := cs[10]
	if !conflictingQualifier(c.Evidence, c.Sources[1].Q, c.Targets[1].Q) || conflictingQualifier(c.Evidence, c.Sources[0].Q, c.Targets[1].Q) {
		t.Fatal("entitlement conflict")
	}
	if !conflictingQualifier("Staff cabins are heated. Public cabins are closed.", "When do staff cabins open?", "Can I use the public cabin?") {
		t.Fatal("unseen qualifier")
	}
	if conflictingQualifier("Staff cabins are heated. Public cabins are closed.", "Where is the staff cabin?", "Are staff cabins heated?") {
		t.Fatal("same qualifier blocked")
	}
}

// The railway run is consumed. Reuse its scalar reads solely as a regression
// test. It is neither a fresh evaluation nor a measurement of the new cost.
func TestGuardedRailRegression(t *testing.T) {
	cs, err := RidgeCases()
	if err != nil {
		t.Fatal(err)
	}
	policy, err := GuardedPolicy()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("../../../docs/benchmarks/reuse-qualification/ridge/encoder.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	rows := bytes.Split(raw, []byte("\n"))
	var good, bad int
	b, _ := fixtures.ReadFile("testdata/ridge-resolved.txt")
	k, err := labels(b, cs)
	if err != nil {
		t.Fatal(err)
	}
	for n, c := range cs {
		var r sequenceRecord
		if err := json.Unmarshal(rows[n*2+1], &r); err != nil {
			t.Fatal(err)
		}
		original := c.ID
		c.ID = "guard-control"
		ds, err := policy.sequence(c, func(source bool, i, j int, _, _ string, _ bool) (Readout, error) {
			for _, step := range r.Result.Steps {
				if step.Source == source && step.Index == i && step.Column == j {
					return step.Value, nil
				}
			}
			return Readout{}, errors.New("no matching read")
		})
		if err != nil {
			t.Fatal(err)
		}
		for i, d := range ds {
			if n == 10 && i == 1 && (d.Choice != "F" || d.Reasons[1] != "conflicting qualifier") {
				t.Fatal(d)
			}
			if d.Choice == "A" || d.Choice == "B" {
				if k[original].Valid(c, i, int(d.Choice[0]-'A')) {
					good++
				} else {
					bad++
				}
			}
		}
	}
	t.Log(good, bad)
	if bad != 0 {
		t.Fatal("known unsafe proposal")
	}
}

func TestGuardedFreeze(t *testing.T) {
	cs, err := GuardCases()
	if err != nil {
		t.Fatal(err)
	}
	reviews := map[string]Labels{}
	for path, pin := range map[string]string{
		"contrast_guard.go":           "9318c9636e4fee32acbfe8072ea09f1e40ea7b1f00bfcf70bebc8bede0c7ce41",
		"contrast_read.go":            "36670caa0014026e78586655c18fd1f61926d13d739b3556dd70d45032d5a88e",
		"contrast/guard.md":           "ef34674e79268b79d988bea9c3ca8d50bfe5811a6768361dff96b566a92b83fa",
		"testdata/guard-first.txt":    "92da550c1342ac146a806800e8a0755830a31be66989f31d884b23e74f772980",
		"testdata/guard-second.txt":   "db20cbcd80f5e6da8f845af2fe90c1d551bdf1d77096d6dbba419d28313ad030",
		"testdata/guard-resolved.txt": "57590e73bb3c50e72d4aa64bffc31450a8fe0a55aea0788835ea18c7c3b1f6c3",
	} {
		d, err := os.ReadFile(path)
		if err != nil || digest(d) != pin {
			t.Fatal("changed guard input", path)
		}
		if strings.HasSuffix(path, ".txt") {
			reviews[path], err = labels(d, cs)
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	var disputes int
	for _, c := range cs {
		a, b, final := reviews["testdata/guard-first.txt"][c.ID], reviews["testdata/guard-second.txt"][c.ID], reviews["testdata/guard-resolved.txt"][c.ID]
		if a != b {
			disputes++
		}
		if final != a {
			t.Fatal("unexpected adjudication", c.ID)
		}
	}
	if disputes != 2 {
		t.Fatal("expected two disagreements")
	}
}

func TestGuardedLimit(t *testing.T) {
	cs, err := GuardCases()
	if err != nil {
		t.Fatal(err)
	}
	c := cs[0]
	calls := 0
	p := Policy(func(c Case, i int, read reader) (ContrastDecision, error) {
		for k := range 5 {
			_, err := read(false, i, k, "test", "context", false)
			if errors.Is(err, errGuardLimit) {
				return ContrastDecision{Choice: "F"}, nil
			}
			if err != nil {
				return ContrastDecision{}, err
			}
		}
		return ContrastDecision{Choice: "A"}, nil
	})
	d, err := p.sequence(c, func(_ bool, _, _ int, _, _ string, _ bool) (Readout, error) {
		calls++
		return Readout{Score: .8, Tokens: 1, US: 1}, nil
	})
	if err != nil || calls != 13 || d[2].Choice != "F" || d[3].Choice != "F" {
		t.Fatal(d, calls, err)
	}
}
