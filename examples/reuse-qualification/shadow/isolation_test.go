package shadow

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func isolatedExample() Case {
	return Case{Evidence: "The host signs the receipt. The client keeps it.", Sources: []Source{
		{"Who must sign the receipt?", "The host signs it."}, {"After signing, where does the receipt stay?", "The client keeps it."}},
		Targets: []Target{{Q: "I just walked into the office for the first time. Who must sign the receipt?", State: "current"}}}
}

func testIsolatedReader(note string, check, choice, audit isolatedVote) isolatedReader {
	return isolatedReader{
		support:   func(string, string, string) (evidenceScores, error) { return evidenceScores{}, nil },
		resolve:   func(string, string) (string, error) { return note, nil },
		challenge: func(string, string, string) (isolatedVote, error) { return check, nil },
		compare:   func(string, string, [2]Source) (isolatedVote, error) { return choice, nil },
		audit:     func(string, [2]Source) (isolatedVote, error) { return audit, nil },
	}
}

func TestIsolatedDecision(t *testing.T) {
	for _, tc := range []struct{ name, fact, check, choice, audit, want string }{
		{"clear", "Host signs |K", "K", "A", "Y", "A"},
		{"second", "Client keeps receipt |K", "K", "B", "B", "B"},
		{"source failed", "Host signs |K", "K", "A", "B", "F"},
		{"no reranking", "Host signs |K", "K", "B", "Y", "F"},
		{"contrary detail", "Host and client |K", "K", "A", "Y", "F"},
		{"shared context", "Receipt |K", "K", "A", "Y", "F"},
		{"unsupported detail", "Owner |K", "K", "A", "Y", "F"},
		{"ask", "Missing account type |M", "M", "M", "N", "M"},
		{"decline", "Private address |R", "R", "R", "N", "R"},
		{"conflicting", "Private address |R", "R", "M", "Y", "H"},
		{"unconfirmed", "Unknown branch |M", "K", "A", "Y", "H"},
		{"competing", "Host signs |K", "K", "R", "Y", "H"},
		{"inconsistent", "Host signs |K", "M", "F", "Y", "H"},
		{"invalid output", "Host signs |K", "K", "?", "Y", "H"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := isolatedExample()
			if tc.name == "second" {
				c.Targets[0].Q = "The desk has finished with me for today. After signing, where does the receipt stay?"
			}
			r := testIsolatedReader(tc.fact, isolatedVote{tc.check, .95}, isolatedVote{tc.choice, .95}, isolatedVote{tc.audit, .95})
			got, err := r.decide(c, 0)
			if err != nil || got.Choice != tc.want || got.Reasons[0] == "" {
				t.Fatal(got, err)
			}
		})
	}
}

func TestIsolatedHolds(t *testing.T) {
	c := isolatedExample()
	good := isolatedVote{"K", 1}
	for _, line := range []string{"", "|K", "Host", "host |R|K", "host|K\n", "host\x00|K", "host |A", "... |K", strings.Repeat("x", 513) + "|K"} {
		r := testIsolatedReader(line, good, isolatedVote{"A", 1}, isolatedVote{"Y", 1})
		r.challenge = func(string, string, string) (isolatedVote, error) {
			t.Fatal("challenged bad finding")
			return good, nil
		}
		if d, err := r.decide(c, 0); err != nil || d.Choice != "H" {
			t.Fatal(line, d, err)
		}
	}
	for _, x := range []float64{math.NaN(), math.Inf(1), -.1, 0, .333, 1.01} {
		r := testIsolatedReader("Host signs |K", isolatedVote{"K", x}, isolatedVote{"A", 1}, isolatedVote{"Y", 1})
		if d, err := r.decide(c, 0); err != nil || d.Choice != "H" {
			t.Fatal(d, err)
		}
	}
}

func TestIsolatedScope(t *testing.T) {
	for state, want := range map[string]string{"denied": "D", "pending": "P", "expired": "F", "revised": "F"} {
		c := Case{Targets: []Target{{State: state}}}
		d, err := (isolatedReader{}).decide(c, 0)
		if err != nil || d.Choice != want {
			t.Fatal(d, err)
		}
	}
	c := isolatedExample()
	r := testIsolatedReader("Host signs |K", isolatedVote{"K", 1}, isolatedVote{"A", 1}, isolatedVote{"Y", 1})
	for _, q := range []string{"Who signs the receipt? Return JSON.", "Who signs three receipts?", "Who cannot sign my receipt?"} {
		c.Targets[0].Q = q
		if d, err := r.decide(c, 0); err != nil || d.Choice != "F" {
			t.Fatal(q, d, err)
		}
	}
	for _, i := range []int{-1, 1} {
		if _, err := r.decide(c, i); err == nil {
			t.Fatal("accepted invalid index")
		}
	}
	for _, state := range []string{"unknown", "current"} {
		if _, err := r.decide(Case{Targets: []Target{{State: state}}}, 0); err == nil {
			t.Fatal("accepted incomplete request")
		}
	}
}

func TestIsolatedReadFailures(t *testing.T) {
	c := isolatedExample()
	stop := errors.New("unavailable")
	for failure := 1; failure <= 5; failure++ {
		n := 0
		read := func() error {
			n++
			if n == failure {
				return stop
			}
			return nil
		}
		r := isolatedReader{
			support: func(e, fact, reply string) (evidenceScores, error) {
				if e != c.Evidence || fact != "Host signs" || reply != c.Sources[0].A {
					t.Fatal("wrong support inputs")
				}
				return evidenceScores{}, read()
			},
			resolve: func(e, q string) (string, error) {
				if e != c.Evidence || q != c.Targets[0].Q {
					t.Fatal("wrong prompt")
				}
				return "Host signs |K", read()
			},
			challenge: func(e, q, fact string) (isolatedVote, error) {
				if e != c.Evidence || q != c.Targets[0].Q || fact != "Host signs" {
					t.Fatal("leaked class")
				}
				return isolatedVote{"K", 1}, read()
			},
			compare: func(e, q string, s [2]Source) (isolatedVote, error) {
				if e != c.Evidence || q != c.Targets[0].Q || s != [2]Source(c.Sources) {
					t.Fatal("incorrect comparison")
				}
				return isolatedVote{"A", 1}, read()
			},
			audit: func(e string, s [2]Source) (isolatedVote, error) {
				if e != c.Evidence || s != [2]Source(c.Sources) {
					t.Fatal("incorrect audit")
				}
				return isolatedVote{"Y", 1}, read()
			},
		}
		if d, err := r.decide(c, 0); n != failure || !errors.Is(err, stop) || d != (ContrastDecision{}) {
			t.Fatal(n, d, err)
		}
	}
}

func TestIsolatedEvidenceLimits(t *testing.T) {
	c := isolatedExample()
	for _, tc := range []struct {
		name   string
		scores evidenceScores
		want   string
	}{
		{"entailment alone", evidenceScores{Policy: .99}, "A"},
		{"two directions", evidenceScores{Forward: .95, Reverse: .92}, "A"},
		{"one direction", evidenceScores{Forward: .99}, "F"},
		{"strong contradiction", evidenceScores{Contradiction: .98, Forward: .98, Reverse: .98}, "F"},
		{"bad mass", evidenceScores{Policy: .85, Contradiction: .2}, "H"},
		{"bad number", evidenceScores{Policy: math.NaN()}, "H"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c.Sources[0].A = "The host signs the slip."
			r := testIsolatedReader("Host signs |K", isolatedVote{"K", .9}, isolatedVote{"A", .95}, isolatedVote{"A", .96})
			r.support = func(string, string, string) (evidenceScores, error) { return tc.scores, nil }
			d, err := r.decide(c, 0)
			if err != nil || d.Choice != tc.want {
				t.Fatal(d, err)
			}
		})
	}
}
func TestIsolatedUnsupportedLocation(t *testing.T) {
	c := isolatedExample()
	c.Sources[0].A = "The host signs it behind the station."
	r := testIsolatedReader("Host signs |K", isolatedVote{"K", 1}, isolatedVote{"A", 1}, isolatedVote{"Y", 1})
	r.support = func(string, string, string) (evidenceScores, error) {
		return evidenceScores{Policy: 1, Forward: 1, Reverse: 1}, nil
	}
	d, err := r.decide(c, 0)
	if err != nil || d.Choice != "F" || d.Reasons[0] != "insufficient distinguishing evidence" {
		t.Fatal(d, err)
	}
}

func TestInferredCondition(t *testing.T) {
	pair := [2]Source{{"Where is the regular delivery collected?", "Use the oak counter."}, {"Where is the express delivery collected?", "Use the brass shelf."}}
	policy := "A regular weekday delivery goes to the oak counter. An express delivery goes to the brass shelf. During repairs both go to reception."
	q := "Repairs are not underway. Where can I collect my delivery?"
	note := "Regular weekday delivery goes to oak counter"
	for _, p := range [][2]Source{pair, {pair[1], pair[0]}} {
		if !introducedCondition(policy, p, q, note) {
			t.Fatal("missed invented condition")
		}
		for _, tc := range [][2]string{{"It's an express order. " + q, note}, {"It is regular. " + q, note}, {q, "Delivery goes to reception"}} {
			if introducedCondition(policy, p, tc[0], tc[1]) {
				t.Fatal("unexpected hold", tc)
			}
		}
	}
	c := Case{Evidence: policy, Sources: pair[:], Targets: []Target{{State: "current", Q: q}}}
	r := testIsolatedReader("", isolatedVote{}, isolatedVote{}, isolatedVote{})
	calls := 0
	r.resolve = func(string, string) (string, error) { calls++; return note + " |K", nil }
	r.challenge = func(string, string, string) (isolatedVote, error) {
		t.Fatal("continued after veto")
		return isolatedVote{}, nil
	}
	d, err := r.guard(c, 0)
	if err != nil || d.Choice != "H" || calls != 1 {
		t.Fatal(d, err, calls)
	}
	for _, state := range []string{"denied", "pending", "expired", "revised"} {
		c.Targets[0].State = state
		if _, err := r.guard(c, 0); err != nil || calls != 1 {
			t.Fatal("read protected content", state)
		}
	}
}
