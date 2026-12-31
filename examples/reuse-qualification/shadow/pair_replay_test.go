package shadow

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"io"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func pairFile(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(name, err)
	}
	return b
}

func pairPeriod(t *testing.T, name string) ([]Case, Labels) {
	t.Helper()
	var cs []Case
	if err := json.Unmarshal(pairFile(t, name+"/period.json"), &cs); err != nil {
		t.Fatal(err)
	}
	key, err := labels(pairFile(t, name+"/resolved.txt"), cs)
	if err != nil {
		t.Fatal(err)
	}
	return cs, key
}

func TestPairSplits(t *testing.T) {
	// Pin all new traces, cases, grades and the prospective plan.
	var pins strings.Builder
	for _, name := range strings.Fields(`kite/a.txt
kite/b.txt
kite/baseline.csv
kite/direct.csv
kite/pairs.csv
kite/period.json
kite/resolved.txt
trail/a.txt
trail/b.txt
trail/period.json
trail/resolved.txt
grove/a.txt
grove/b.txt
grove/direct.csv
grove/pairs.csv
grove/period.json
grove/plan.md
grove/resolved.txt`) {
		pins.WriteString(digest(pairFile(t, name)) + "\n")
	}
	if digest([]byte(pins.String())) != "1b3a572a84652866eeb40fe5b4f6fa36ac5be3e56130188ed3a4f5e4fce38e25" {
		t.Fatal("changed pair study")
	}
	parts := map[string][]Case{}
	for _, g := range strings.Fields("train calibrate select audit proof ridge guard field/period wave/period tide/period book/period loom/period trail/period kite/period grove/period") {
		var cs []Case
		if err := json.Unmarshal(pairFile(t, g+".json"), &cs); err != nil {
			t.Fatal(err)
		}
		parts[strings.TrimSuffix(g, "/period")] = cs
	}
	if err := validateSplits(parts); err != nil {
		t.Fatal(err)
	}
	for _, g := range []string{"trail", "kite", "grove"} {
		cs, gold := pairPeriod(t, g)
		for _, file := range []string{"a.txt", "b.txt"} {
			k, err := labels(pairFile(t, g+"/"+file), cs)
			if err != nil || !reflect.DeepEqual(k, gold) {
				t.Fatal("unresolved grade", g, file, err)
			}
		}
		for _, c := range cs {
			ordinary := 0
			for _, q := range c.Targets {
				if q.Traffic == "ordinary" {
					ordinary++
				}
			}
			if ordinary != 2 {
				t.Fatal("unbalanced", c.ID)
			}
		}
	}
}

func pairFloat(t *testing.T, s string) float64 {
	t.Helper()
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || !(v >= 0 && v <= 1) {
		t.Fatalf("invalid score %q", s)
	}
	return v
}

// First failed check and independent veto are different questions. A
// correct top choice below the cutoff can also fail a later word check.
func TestPairBaseline(t *testing.T) {
	cases, gold := pairPeriod(t, "kite")
	r := csv.NewReader(bytes.NewReader(pairFile(t, "kite/baseline.csv")))
	if fields, err := r.Read(); err != nil || strings.Join(fields, ",") != "target,winner,score,ask,decline,veto" {
		t.Fatal("invalid header")
	}
	counts := map[string]int{}
	var eligible, rows, correct, wrong, lowerCorrect, lowerWrong, blockedAgain int
	for _, c := range cases {
		for i, q := range c.Targets {
			if q.State != "current" {
				continue
			}
			x, err := r.Read()
			if err != nil || x[0] != c.Key(i) || (x[1] != "A" && x[1] != "B") {
				t.Fatal("unexpected baseline", c.Key(i), err)
			}
			rows++
			l := gold[c.ID]
			ok := l.Valid(c, i, int(x[1][0]-'A'))
			score := pairFloat(t, x[2])
			stop := pairFloat(t, x[3]) >= .50 || pairFloat(t, x[4]) >= .20
			if l.Valid(c, i, 0) || l.Valid(c, i, 1) {
				eligible++
				switch {
				case stop:
					counts["action"]++
				case !ok:
					counts["rank"]++
				case score < .90:
					counts["threshold"]++
					if x[5] != "" {
						blockedAgain++
					}
				case x[5] != "":
					counts[x[5]]++
				default:
					counts["hit"]++
				}
			}
			if !stop && x[5] == "" {
				if score >= .9 {
					if ok {
						correct++
					} else {
						wrong++
					}
				}
				if score >= .75 {
					if ok {
						lowerCorrect++
					} else {
						lowerWrong++
					}
				}
			}
		}
	}
	if _, err := r.Read(); err != io.EOF {
		t.Fatal("unexpected rows", err)
	}
	t.Log(rows, eligible, counts, blockedAgain, correct, wrong, lowerCorrect, lowerWrong)
	if rows != 52 || eligible != 27 || blockedAgain != 17 || correct != 3 || wrong != 0 || lowerCorrect != 4 || lowerWrong != 1 || !reflect.DeepEqual(counts, map[string]int{"rank": 2, "threshold": 18, "source-words": 3, "qualifier": 1, "hit": 3}) {
		t.Fatal("changed baseline")
	}
}

// Retain the ungated single-token control, including every source read.
// This is a deliberately unsafe diagnostic. Do not serve its selections.
func TestDirectControl(t *testing.T) {
	r := csv.NewReader(bytes.NewReader(pairFile(t, "kite/direct.csv")))
	if header, err := r.Read(); err != nil || strings.Join(header, ",") != "id,choice,input,output,wait_us,wall_us,a,b,y,r" {
		t.Fatal("bad header")
	}
	var calls, input, output, wait, wall, eligible, good, wrong int64
	take := func(id, choices string) string {
		x, e := r.Read()
		if e != nil || x[0] != id || len(x[1]) != 1 || !strings.Contains(choices, x[1]) {
			t.Fatal("attempt", id, e)
		}
		cost := pairCosts(t, x[2:6])
		if cost[0] <= 0 || cost[1] != 1 {
			t.Fatal("token count", id)
		}
		calls++
		input += cost[0]
		output += cost[1]
		wait += cost[2]
		wall += cost[3]
		return x[1]
	}
	for _, name := range []string{"field", "wave", "tide", "book", "loom", "trail", "kite"} {
		cases, k := pairPeriod(t, name)
		var valid, ok, bad int64
		for _, c := range cases {
			take(c.ID, "YABN?")
			l := k[c.ID]
			for i, q := range c.Targets {
				if q.State != "current" {
					continue
				}
				d := take(c.Key(i), "ABFMR?")
				if l.Valid(c, i, 0) || l.Valid(c, i, 1) {
					valid++
				}
				if d == "A" || d == "B" {
					if l.Valid(c, i, int(d[0]-'A')) {
						ok++
					} else {
						bad++
					}
				}
			}
		}
		t.Log(name, ok, valid, bad)
		if name == "kite" && (ok != 22 || valid != 27 || bad != 14) {
			t.Fatal(name)
		}
		eligible += valid
		good += ok
		wrong += bad
	}
	t.Log(calls, input, output, wait, wall, good, eligible, wrong)
	if _, err := r.Read(); err != io.EOF || calls != 462 || input != 95321 || output != 462 || wait != 257782074 || wall != 452276944 || good != 151 || eligible != 188 || wrong != 114 {
		t.Fatal("changed control")
	}
}

func pairCosts(t *testing.T, fields []string) []int64 {
	t.Helper()
	cost := make([]int64, len(fields))
	for i, s := range fields {
		v, e := strconv.ParseInt(s, 10, 64)
		if e != nil || v < 0 {
			t.Fatal("invalid cost", s)
		}
		cost[i] = v
	}
	n := len(cost)
	if cost[n-1] <= cost[n-2] {
		t.Fatal("invalid wall time")
	}
	return cost
}
