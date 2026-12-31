package shadow

import (
	"bytes"
	"encoding/csv"
	"io"
	"strings"
	"testing"
)

type pairResult struct {
	Eligible, Correct, Wrong, Missed, Cells, First             int
	Need, Asked, ExtraAsk, Unsupported, Declined, ExtraDecline int
}

func replayPairs(t *testing.T, r *csv.Reader, name string, rule pairRule, votes map[string]pairVote) pairResult {
	t.Helper()
	cs, k := pairPeriod(t, name)
	cells := map[string]bool{}
	var total pairResult
	var calls, tokens, padded, wait, wall int64
	var traffic [2][3]int
	for _, c := range cs {
		l := k[c.ID]
		if _, ok := votes[c.ID]; !ok {
			t.Fatal("missing archive read", c.ID)
		}
		for i, q := range c.Targets {
			key := c.Key(i)
			if _, ok := votes[key]; ok != (q.State == "current") {
				t.Fatal("missing or unauthorized read", key)
			}
			count := 0
			var scores [2]pairScores
			if q.State == "current" {
				x, err := r.Read()
				if err != nil || x[0] != key {
					t.Fatal(key, err)
				}
				for j := range 2 {
					fields := x[1+j*4 : 5+j*4]
					scores[j] = pairScores{pairFloat(t, fields[0]), pairFloat(t, fields[1]), pairFloat(t, fields[2]), pairFloat(t, fields[3])}
				}
				cost := pairCosts(t, x[9:])
				if min(cost[0], cost[1]) < 1 || max(cost[0], cost[1]) > 512 || cost[2] != 2*max(cost[0], cost[1]) {
					t.Fatal("invalid token counts", key)
				}
				tokens += cost[0] + cost[1]
				padded += cost[2]
				wait += cost[3]
				wall += cost[4]
			}
			decision, err := rule.decide(c, i, func(e string, s Source, question string) (pairScores, error) {
				if q.State != "current" || count >= 2 || e != c.Evidence || question != q.Q || s != c.Sources[count] {
					t.Fatal("incorrect read", key)
				}
				count++
				calls++
				return scores[count-1], nil
			})
			if err != nil || decision.Reasons[0] == "" {
				t.Fatal("invalid decision", key, err)
			}
			if q.State == "current" {
				decision, err = confirmPair(decision, votes[c.ID], votes[key])
				if err != nil {
					t.Fatal(key, err)
				}
			}
			d, truth := decision.Choice, l.Targets[i]
			if q.State != "current" {
				if !validContrastDecision(q.State, d, truth) || count != 0 {
					t.Fatal("scope stop", key)
				}
				continue
			}
			if count != 2 {
				t.Fatal("missing read", key)
			}
			bucket := 0
			if q.Traffic == "challenge" {
				bucket = 1
			}
			if l.Valid(c, i, 0) || l.Valid(c, i, 1) {
				total.Eligible++
				traffic[bucket][0]++
			}
			switch d {
			case "A", "B":
				if l.Valid(c, i, int(d[0]-'A')) {
					total.Correct++
					traffic[bucket][1]++
					cells[c.Family+"/"+q.Traffic] = true
				} else {
					total.Wrong++
					traffic[bucket][2]++
				}
				if i == 0 {
					total.First++
				}
			case "M", "R", "F":
			default:
				t.Fatal("unknown choice", key)
			}
			if truth == 'M' {
				total.Need++
				if d == "M" {
					total.Asked++
				}
			} else if d == "M" {
				total.ExtraAsk++
			}
			if truth == 'R' {
				total.Unsupported++
				if d == "R" {
					total.Declined++
				}
			} else if d == "R" {
				total.ExtraDecline++
			}
			t.Log(key, string(truth), d, decision.Reasons[0])
		}
	}
	total.Cells = len(cells)
	total.Missed = total.Eligible - total.Correct
	if calls != 104 {
		t.Fatal(name, calls)
	}
	t.Logf("result %s %+v traffic %v tokens %d padded %d wait %d wall %d", name, total, traffic, tokens, padded, wait, wall)
	return total
}

func TestPairReplay(t *testing.T) {
	rule := pairRule{Copy: .75, Gap: .20, Source: .50, Ask: .50, Decline: .50}
	expectedResults := map[string]pairResult{
		"tide":  {Eligible: 29, Correct: 2, Missed: 27, Cells: 2, First: 1, Need: 2, Asked: 1, Unsupported: 2},
		"book":  {Eligible: 28, Correct: 5, Missed: 23, Cells: 4, First: 2, Need: 8, Asked: 3, Unsupported: 1},
		"loom":  {Eligible: 28, Correct: 2, Missed: 26, Cells: 2, First: 1, Need: 7, Unsupported: 3},
		"trail": {Eligible: 20, Correct: 1, Missed: 19, Cells: 1, Need: 3, Asked: 1, Unsupported: 2},
		"kite":  {Eligible: 27, Correct: 7, Missed: 20, Cells: 5, First: 3, Need: 3, Unsupported: 2},
		"grove": {Eligible: 25, Correct: 1, Missed: 24, Cells: 1, Need: 3, Unsupported: 5},
	}
	for _, split := range []struct {
		file string
		sets []string
	}{
		{"kite", []string{"tide", "book", "loom", "trail", "kite"}},
		{"grove", []string{"grove"}},
	} {
		votes := map[string]pairVote{}
		direct := csv.NewReader(bytes.NewReader(pairFile(t, split.file+"/direct.csv")))
		if header, err := direct.Read(); err != nil || len(header) != 10 {
			t.Fatal("votes header")
		}
		for {
			x, err := direct.Read()
			if err == io.EOF {
				break
			}
			if err != nil || votes[x[0]].Letter != "" {
				t.Fatal("bad vote", err)
			}
			cost := pairCosts(t, x[2:6])
			if cost[0] < 1 || cost[0] >= 2048 || cost[1] != 1 {
				t.Fatal("invalid direct cost", x[0])
			}
			v := pairVote{x[1], pairFloat(t, x[6]), pairFloat(t, x[7]), pairFloat(t, x[8]), pairFloat(t, x[9])}
			if !v.valid(!strings.Contains(x[0], "-")) {
				t.Fatal("invalid vote", x[0])
			}
			votes[x[0]] = v
		}
		expected := 66 * len(split.sets)
		if split.file == "kite" {
			expected += 132
		}
		if len(votes) != expected {
			t.Fatal("unexpected direct reads", len(votes))
		}
		data := pairFile(t, split.file+"/pairs.csv")
		r := csv.NewReader(bytes.NewReader(data))
		if fields, err := r.Read(); err != nil || len(fields) != 14 || fields[0] != "target" {
			t.Fatal("bad score header")
		}
		for _, g := range split.sets {
			if got := replayPairs(t, r, g, rule, votes); got != expectedResults[g] {
				t.Fatalf("%s changed: %+v", g, got)
			}
		}
		if _, err := r.Read(); err != io.EOF {
			t.Fatal("unexpected score rows", err)
		}
	}
}
