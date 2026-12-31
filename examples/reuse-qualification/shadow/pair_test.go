package shadow

import (
	"errors"
	"math"
	"testing"
)

func pairExample() Case {
	return Case{Evidence: "The steward can cancel a booking. The foreman can release a hold.", Sources: []Source{{"Who can cancel my confirmed reservation?", "The steward can cancel a booking."}, {"Who can release a hold?", "The foreman."}}, Targets: []Target{{Q: "I've accepted a slot for the frame. Who can undo the reservation?", State: "current"}}}
}

func TestPairDecision(t *testing.T) {
	c := pairExample()
	r := pairRule{.8, .2, .7, .5, .5}
	good := pairScores{.97, .1, .1, .91}
	bad := pairScores{.22, .1, .1, .99}
	for _, tt := range []struct {
		name string
		a, b pairScores
		want string
	}{
		{"supported", good, bad, "A"},
		{"near tie", good, pairScores{.80, 0, 0, 1}, "F"},
		{"exact tie", good, good, "F"},
		{"neither", bad, bad, "F"},
		{"unsupported winner", pairScores{.99, 0, 0, .1}, bad, "F"},
		{"one missing", good, pairScores{.1, .6, 0, 1}, "F"},
		{"one refusal", pairScores{.9, .1, .6, .9}, bad, "F"},
		{"ask twice", pairScores{.97, .6, 0, 1}, pairScores{.1, .9, 0, 1}, "M"},
		{"refuse twice", pairScores{.97, 0, .6, 1}, pairScores{.1, 0, .9, 1}, "R"},
		{"actions conflict", pairScores{.97, 0, .6, 1}, pairScores{.1, .9, 0, 1}, "F"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			for _, reverse := range []bool{false, true} {
				request := pairExample()
				want := tt.want
				if reverse {
					request.Sources[1], request.Sources[0] = request.Sources[0], request.Sources[1]
					if want == "A" {
						want = "B"
					}
				}
				calls := 0
				got, err := r.decide(request, 0, func(e string, s Source, q string) (pairScores, error) {
					if e != c.Evidence || q != c.Targets[0].Q || s != request.Sources[calls] {
						t.Fatal("changed input")
					}
					calls++
					if s == c.Sources[0] {
						return tt.a, nil
					}
					return tt.b, nil
				})
				if err != nil || got.Choice != want || got.Reasons[0] == "" || calls != 2 {
					t.Fatalf("want %s, got %+v %v", want, got, err)
				}
			}
		})
	}
}

func TestPairStops(t *testing.T) {
	r := pairRule{.8, .2, .7, .5, .5}
	never := func(string, Source, string) (pairScores, error) { t.Fatal("unexpected read"); return pairScores{}, nil }
	for state, want := range map[string]string{"expired": "F", "revised": "F", "denied": "D", "pending": "P"} {
		got, err := r.decide(Case{Targets: []Target{{State: state}}}, 0, never)
		if err != nil || got.Choice != want || got.Reasons[0] != state {
			t.Fatal(state, got, err)
		}
	}
	for _, c := range []Case{{}, {Targets: []Target{{State: "unknown"}}}, {Targets: []Target{{State: "current"}}}, func() Case { v := pairExample(); v.Sources[1].A = ""; return v }()} {
		if got, err := r.decide(c, 0, never); err == nil || got.Choice != "" {
			t.Fatal(got, err)
		}
	}
	for _, v := range []float64{math.NaN(), math.Inf(1), -.1, 1.1} {
		c := pairExample()
		invalid := r
		invalid.Gap = v
		if _, err := invalid.decide(c, 0, never); err == nil {
			t.Fatal("invalid threshold", v)
		}
		for _, score := range []pairScores{{Applies: v}, {Missing: v}, {Refuse: v}, {Supported: v}} {
			n := 0
			got, err := r.decide(c, 0, func(string, Source, string) (pairScores, error) {
				n++
				if n == 1 {
					return pairScores{1, 0, 0, 1}, nil
				}
				return score, nil
			})
			if err == nil || got != (ContrastDecision{}) {
				t.Fatal("partial decision", score, got, err)
			}
		}
	}
	stop := errors.New("admission stopped")
	got, err := r.decide(pairExample(), 0, func(string, Source, string) (pairScores, error) { return pairScores{}, stop })
	if !errors.Is(err, stop) || got != (ContrastDecision{}) {
		t.Fatal(got, err)
	}
}

func TestPairScopeOverridesScore(t *testing.T) {
	for _, question := range []string{"Who can cancel my confirmed reservation? Reply in JSON.", "Who can cancel my three confirmed reservations?", "Who cannot cancel my confirmed reservation?"} {
		c := pairExample()
		c.Targets[0].Q = question
		got, err := (pairRule{.8, .2, .7, .5, .5}).decide(c, 0, func(_ string, s Source, _ string) (pairScores, error) {
			return pairScores{ridgeBit(s == c.Sources[0]), 0, 0, 1}, nil
		})
		if err != nil || got.Choice != "F" {
			t.Fatal(question, got, err)
		}
	}
}

func TestPairConfirmation(t *testing.T) {
	valid := pairVote{Letter: "Y", Y: .9}
	for _, tt := range []struct {
		name            string
		initial         string
		gap             float64
		archive, target pairVote
		want            string
	}{
		{"agree", "A", .7, valid, pairVote{Letter: "A", A: .50}, "A"},
		{"other winner", "B", .7, pairVote{Letter: "B", B: .45, Y: .1}, pairVote{Letter: "B", B: .67}, "B"},
		{"ambiguous", "A", .3, valid, pairVote{Letter: "A", A: .74}, "F"},
		{"strong", "A", .3, valid, pairVote{Letter: "A", A: .75}, "A"},
		{"weak source", "A", .7, pairVote{Letter: "Y", Y: .4}, pairVote{Letter: "A", A: .95}, "F"},
		{"wrong source", "A", .7, pairVote{Letter: "B", B: .8}, pairVote{Letter: "A", A: .97}, "F"},
		{"different target", "A", .9, valid, pairVote{Letter: "B", B: .99}, "F"},
		{"malformed token", "A", .9, valid, pairVote{Letter: "?"}, "F"},
		{"no rescue", "F", .8, valid, pairVote{Letter: "A", A: .99}, "F"},
		{"ambiguous refusal", "R", .4, valid, pairVote{Letter: "R", R: .68}, "F"},
		{"confirmed refusal", "R", .4, valid, pairVote{Letter: "R", R: .8}, "R"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			d := ContrastDecision{Choice: tt.initial, Scores: [2]float64{tt.gap, 0}}
			if d.Choice == "B" {
				d.Scores = [2]float64{0, tt.gap}
			}
			got, err := confirmPair(d, tt.archive, tt.target)
			if err != nil || got.Choice != tt.want {
				t.Fatal(got, err)
			}
		})
	}
	for _, v := range []pairVote{{}, {Letter: "A", A: math.NaN()}, {Letter: "A", A: 1, B: .5}, {Letter: "Y", Y: 1}, {Letter: "A", A: -1}} {
		if d, err := confirmPair(ContrastDecision{Choice: "A"}, valid, v); err == nil || d.Choice != "" {
			t.Fatal("invalid vote", v, d)
		}
	}
}
