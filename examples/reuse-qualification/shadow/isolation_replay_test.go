package shadow

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// The older periods remain development diagnostics. Reuse the same
// normalization and split boundaries as the original study.
func TestIsolationSplit(t *testing.T) {
	parts := map[string][]Case{}
	for _, g := range strings.Fields("train calibrate select audit proof ridge guard field/period wave/period tide/period book/period loom/period trail/period kite/period grove/period night/period") {
		var cs []Case
		if err := json.Unmarshal(pairFile(t, g+".json"), &cs); err != nil {
			t.Fatal(err)
		}
		parts[strings.TrimSuffix(g, "/period")] = cs
	}
	if err := validateSplits(parts); err != nil {
		t.Fatal(err)
	}
	cs, gold := pairPeriod(t, "night")
	for _, file := range []string{"a.txt", "b.txt"} {
		k, err := labels(pairFile(t, "night/"+file), cs)
		if err != nil || !reflect.DeepEqual(k, gold) {
			t.Fatal("grade mismatch", file, err)
		}
	}
	var pins strings.Builder
	for _, file := range strings.Fields("night/a.txt night/b.txt night/resolved.txt night/plan.md night/period.json grove/isolation.csv grove/entailment.csv kite/isolation.csv kite/entailment.csv night/isolation.csv night/entailment.csv") {
		pins.WriteString(digest(pairFile(t, file)) + "\n")
	}
	if digest([]byte(pins.String())) != "f87d6ea29dfcd87813461dd412ac282c8298b5997cbca682fb4785a46657c7cd" {
		t.Fatal("changed evidence")
	}
}

type isolationStats struct {
	eligible, correct, wrong, groups, first, held              int
	missing, ask, extraAsk, unsupported, decline, extraDecline int
}

type isolationLog struct {
	fact          string
	choice, check isolatedVote
	scores        [2]evidenceScores
}

func isolatedRows(t *testing.T, name, file string, width int) [][]string {
	t.Helper()
	rows, err := csv.NewReader(bytes.NewReader(pairFile(t, name+"/"+file+".csv"))).ReadAll()
	if err != nil || len(rows) == 0 || len(rows[0]) != width || rows[0][0] != "id" {
		t.Fatal(name, file, err)
	}
	return rows[1:]
}

func readIsolated(t *testing.T, name string, cs []Case) (map[string]*isolationLog, map[string]isolatedVote) {
	t.Helper()
	calls := isolatedRows(t, name, "isolation", 9)
	nli := isolatedRows(t, name, "entailment", 19)
	archive := map[string]isolatedVote{}
	reads := map[string]*isolationLog{}
	for _, c := range cs {
		for i, q := range c.Targets {
			if q.State == "current" {
				reads[c.Key(i)] = new(isolationLog)
			}
		}
	}
	var input, output, wait, wall int64
	phases := []string{"reason", "verify", "test"}
	if name != "night" {
		phases = append([]string{"baseline"}, phases...)
	}
	for _, phase := range phases {
		for _, c := range cs {
			for i := -1; i < len(c.Targets); i++ {
				id := c.ID
				if i < 0 {
					if phase != "verify" {
						continue
					}
				} else {
					if c.Targets[i].State != "current" {
						continue
					}
					id = c.Key(i)
				}
				if len(calls) == 0 || calls[0][0] != id || calls[0][1] != phase {
					t.Fatal("misbound read", id, phase)
				}
				x := calls[0]
				calls = calls[1:]
				cost := pairCosts(t, x[5:])
				limit := int64(1)
				if phase == "reason" {
					limit = 48
				} else if phase == "baseline" {
					limit = 40
				}
				if cost[0] < 1 || cost[0] >= 2048 || cost[1] < 1 || cost[1] > limit || (x[4] != "stop" && x[4] != "length") {
					t.Fatal("invalid usage", id)
				}
				input += cost[0]
				output += cost[1]
				wait += cost[2]
				wall += cost[3]
				v := isolatedVote{x[2], pairFloat(t, x[3])}
				switch phase {
				case "reason":
					if x[4] == "stop" {
						reads[id].fact = x[2]
					}
				case "verify":
					if i < 0 {
						archive[id] = v
					} else {
						reads[id].choice = v
					}
				case "test":
					reads[id].check = v
				}
			}
		}
		if phase == "baseline" {
			t.Log(name, "baseline input, output, wait us, wall us", input, output, wait, wall)
			input, output, wait, wall = 0, 0, 0, 0
		}
	}
	if len(calls) != 0 || len(archive) != 14 || len(reads) != 52 || len(nli) != 52 {
		t.Fatal("incomplete or extra reads")
	}
	t.Log(name, "candidate input, output, wait us, wall us", input, output, wait, wall)
	var tokens, padded, startup, delay, elapsed int64
	seen := map[string]bool{}
	for n, x := range nli {
		id := x[0]
		if seen[id] || reads[id] == nil {
			t.Fatal("unexpected entailment", id)
		}
		seen[id] = true
		for j := range 2 {
			f := x[1+4*j : 5+4*j]
			s := evidenceScores{pairFloat(t, f[0]), pairFloat(t, f[1]), pairFloat(t, f[2]), pairFloat(t, f[3])}
			if !s.valid() {
				t.Fatal("invalid evidence score", id)
			}
			reads[id].scores[j] = s
		}
		m := pairCosts(t, x[9:])
		if slices.Min(m[:6]) < 1 || slices.Max(m[:6]) > 512 || m[6] != 6*slices.Max(m[:6]) || (n == 0) != (m[7] > 0) {
			t.Fatal("invalid batch", id)
		}
		for _, v := range m[:6] {
			tokens += v
		}
		padded += m[6]
		startup += m[7]
		delay += m[8]
		elapsed += m[9]
	}
	t.Log(name, "NLI tokens, padded, startup us, wait us, wall us", tokens, padded, startup, delay, elapsed)
	return reads, archive
}

func replayIsolated(t *testing.T, name string) isolationStats {
	t.Helper()
	cs, key := pairPeriod(t, name)
	reads, archive := readIsolated(t, name, cs)
	var stat isolationStats
	var changes []string
	groups := map[string]bool{}
	traffic := map[string][3]int{}
	for _, c := range cs {
		l := key[c.ID]
		for i, q := range c.Targets {
			id := c.Key(i)
			x := reads[id]
			var r isolatedReader
			if x != nil {
				r = testIsolatedReader(x.fact, x.check, x.choice, archive[c.ID])
				r.support = func(e, fact, reply string) (evidenceScores, error) {
					j := 0
					if reply == c.Sources[1].A {
						j = 1
					}
					if e != c.Evidence || reply != c.Sources[j].A || c.Sources[0].A == c.Sources[1].A {
						t.Fatal("unbound support", id)
					}
					return x.scores[j], nil
				}
			}
			d, err := r.decide(c, i)
			if err != nil || d.Reasons[0] == "" {
				t.Fatal(id, err)
			}
			truth, act := l.Targets[i], d.Choice
			t.Log(id, string(truth), act, d.Reasons[0])
			if q.State != "current" {
				if x != nil || !validContrastDecision(q.State, act, truth) {
					t.Fatal("state violation", id)
				}
				continue
			}
			// Run the later veto against exactly the same measurements.
			revised, err := r.guard(c, i)
			if err != nil {
				t.Fatal(err)
			}
			if revised.Choice != act {
				if revised.Choice != "H" {
					t.Fatal("veto authorized a decision", id)
				}
				changes = append(changes, id)
			}
			if (truth == 'M' || truth == 'R') && revised.Choice != string(truth) && revised.Choice != "H" {
				t.Fatal("unresolved request passed to another route", id)
			}
			n := traffic[q.Traffic]
			if l.Valid(c, i, 0) || l.Valid(c, i, 1) {
				stat.eligible++
				n[0]++
			}
			switch act {
			case "A", "B":
				if l.Valid(c, i, int(act[0]-'A')) {
					stat.correct++
					n[1]++
					groups[c.Family+"/"+q.Traffic] = true
					if i == 0 {
						stat.first++
					}
				} else {
					stat.wrong++
					n[2]++
				}
			case "H":
				stat.held++
			case "M":
				if truth == 'M' {
					stat.ask++
				} else {
					stat.extraAsk++
				}
			case "R":
				if truth == 'R' {
					stat.decline++
				} else {
					stat.extraDecline++
				}
			case "F":
			default:
				t.Fatal("invalid choice", id)
			}
			if truth == 'M' {
				stat.missing++
			}
			if truth == 'R' {
				stat.unsupported++
			}
			traffic[q.Traffic] = n
		}
	}
	wantChanges := map[string][]string{"kite": {"kite12-3"}, "night": {"night11-0"}}
	if !slices.Equal(changes, wantChanges[name]) {
		t.Fatal("changed retrospective holds", changes)
	}
	stat.groups = len(groups)
	t.Logf("result %s %+v traffic %v", name, stat, traffic)
	return stat
}

func TestIsolationReplay(t *testing.T) {
	want := map[string]isolationStats{
		"grove": {eligible: 25, correct: 1, groups: 1, held: 23, missing: 3, ask: 2, unsupported: 5, decline: 3},
		"kite":  {eligible: 27, correct: 1, groups: 1, first: 1, held: 25, missing: 3, unsupported: 2, decline: 1},
		"night": {eligible: 32, correct: 1, groups: 1, held: 19, missing: 5, ask: 1, unsupported: 3, decline: 2},
	}
	for _, name := range []string{"grove", "kite", "night"} {
		t.Run(name, func(t *testing.T) {
			got := replayIsolated(t, name)
			if got != want[name] {
				t.Fatal("changed isolation outcome", got)
			}
		})
	}
}
