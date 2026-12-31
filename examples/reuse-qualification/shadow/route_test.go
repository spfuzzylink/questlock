package shadow

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
)

// The traces retain every local call but only the output class. No worker,
// network, model weights or private task receipts are needed for replay.
type diagnosticCost struct{ calls, input, cached, output, us int64 }

func diagnosticTrace(t *testing.T, name, pin string) func(string, string, *diagnosticCost) string {
	t.Helper()
	data, err := os.ReadFile("testdata/" + name + ".csv")
	if err != nil || digest(data) != pin {
		t.Fatal("changed diagnostic", name, err)
	}
	rows, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
	if err != nil || len(rows) == 0 || strings.Join(rows[0], ",") != "mode,id,result,input,cache_read,output,elapsed_us" {
		t.Fatal("trace schema", err)
	}
	rows = rows[1:]
	t.Cleanup(func() {
		if len(rows) != 0 {
			t.Error("unmatched observations", len(rows))
		}
	})
	return func(mode, id string, cost *diagnosticCost) string {
		t.Helper()
		if len(rows) == 0 || rows[0][0] != mode || rows[0][1] != id {
			t.Fatal("missing or misaligned row", mode, id)
		}
		row := rows[0]
		rows = rows[1:]
		var v [4]int64
		for i, s := range row[3:] {
			value, err := strconv.ParseInt(s, 10, 64)
			if err != nil || value < 0 {
				t.Fatal("usage", id)
			}
			v[i] = value
		}
		if v[0] < v[1] || v[2] == 0 || v[3] == 0 {
			t.Fatal("usage", id)
		}
		cost.calls++
		cost.input += v[0]
		cost.cached += v[1] // subset of input
		cost.output += v[2]
		cost.us += v[3]
		return row[2]
	}
}

func TestClarificationPrompts(t *testing.T) {
	next := diagnosticTrace(t, "condition", "e8540557655dbbdefa49f17968f612d1925aee092b3d1e7378e9c7942e83b2da")
	type counts struct {
		hits, extra, invalidNeed, invalidOther int
		cost                                   diagnosticCost
	}
	for _, run := range []struct {
		mode string
		want counts
	}{
		{"batch", counts{8, 74, 6, 76, diagnosticCost{56, 12425, 4974, 172, 34810403}}},
		{"ask", counts{1, 5, 3, 26, diagnosticCost{208, 35104, 27520, 929, 93346766}}},
		{"letter", counts{11, 92, 0, 0, diagnosticCost{208, 33232, 25565, 416, 84338169}}},
	} {
		var got counts
		conditionCases(t, func(c Case, k Label) {
			var current []int
			for i, q := range c.Targets {
				if q.State == "current" {
					current = append(current, i)
				}
			}
			var answers string
			if run.mode == "batch" {
				answers = next(run.mode, c.ID, &got.cost)
				// A missing or extra letter loses alignment for the entire batch.
				if len(answers) != len(current) {
					answers = strings.Repeat("?", len(current))
				}
			} else {
				for _, i := range current {
					a := next(run.mode, c.Key(i), &got.cost)
					if len(a) != 1 {
						t.Fatal("multiple codes", c.Key(i))
					}
					answers += a
				}
			}
			for j, i := range current {
				need := k.Targets[i] == 'M'
				switch answers[j] {
				case 'M':
					if need {
						got.hits++
					} else {
						got.extra++
					}
				case 'N':
				case 'W', '?':
					if (answers[j] == 'W') != (run.mode == "ask") {
						t.Fatal("format", c.Key(i))
					}
					if need {
						got.invalidNeed++
					} else {
						got.invalidOther++
					}
				default:
					t.Fatal("unknown code", c.Key(i))
				}
			}
		})
		t.Log(run.mode, got)
		if got != run.want {
			t.Fatal("changed diagnostics", run.mode)
		}
	}
}

// Compare the original order with a second call with the two source
// pairs swapped. Non-agreement is unresolved and earns no credit.
func TestOrderSensitivity(t *testing.T) {
	next := diagnosticTrace(t, "order", "9b8ce95e9901d02f8dd081c9d4dcc1cfb4659b294fb6acd9d901a5450fda2cef")
	var cost diagnosticCost
	type scores struct{ correct, wrong, clarified, extra, refused, unsupported, fresh int }
	var first, both, kept, one, alone scores
	var unstable, invalid int
	conditionCases(t, func(c Case, k Label) {
		for i, q := range c.Targets {
			if q.State != "current" {
				continue
			}
			id := c.Key(i)
			read := func(j int) byte {
				a := next("order", fmt.Sprintf("%s-%d", id, j), &cost)
				if len(a) != 1 || !strings.Contains("ABCDE?", a) {
					t.Fatal("bad result", id)
				}
				if a == "?" {
					invalid++
				}
				if j == 1 && (a == "A" || a == "B") {
					return 'A' + 'B' - a[0]
				}
				return a[0]
			}
			score := func(d byte, s *scores) {
				y := k.Targets[i]
				switch d {
				case 'A', 'B':
					if (d == y || y == 'X') && k.Sources[d-'A'] == 'Y' {
						s.correct++
					} else {
						s.wrong++
					}
				case 'C':
					s.fresh++
				case 'D':
					if y == 'M' {
						s.clarified++
					} else {
						s.extra++
					}
				case 'E':
					if y == 'R' {
						s.refused++
					} else {
						s.unsupported++
					}
				}
			}
			a, b := read(0), read(1)
			score(a, &first)
			var allowed []byte
			var veto [2]string
			for j := range c.Sources {
				option := byte('A' + j)
				veto[j] = agreementVeto(c.Evidence, c.Sources[j], c.Sources[1-j], q.Q)
				if veto[j] == "" {
					allowed = append(allowed, option)
					if option == a {
						score(a, &one)
					}
				}
			}
			if len(allowed) == 1 {
				score(allowed[0], &alone)
			}
			if a != b || a == '?' {
				unstable++
				continue
			}
			score(a, &both)
			if a == 'A' || a == 'B' {
				j := int(a - 'A')
				why := veto[j]
				t.Log(id, "agreed", string(a), "veto", why)
				if why == "" {
					score(a, &kept)
				}
			}
		}
	})
	t.Log("kept", kept, "one", one, "alone", alone)
	t.Logf("first %+v both %+v unresolved %d malformed %d cost %+v", first, both, unstable, invalid, cost)

	if first != (scores{52, 14, 1, 6, 8, 30, 97}) || both != (scores{34, 9, 0, 3, 7, 26, 69}) || unstable != 60 || invalid != 0 || cost != (diagnosticCost{416, 160470, 118639, 832, 176813492}) {
		t.Fatal("order analysis changed")
	}
	if kept != (scores{correct: 4}) || one != (scores{correct: 5}) || alone != (scores{correct: 9, wrong: 4}) {
		t.Fatal("post hoc veto results changed")
	}
}

func TestClauseBinding(t *testing.T) {
	evidence := "A red permit requires the west office. A blue permit requires the east office."
	pick := Source{"Where do I take a red permit?", "The west office."}
	rival := Source{"Where do I take a blue permit?", "The east office."}
	if bindingVeto(evidence, pick, rival, pick.Q) != "" || bindingVeto(evidence, pick, rival, rival.Q) != "new policy term" {
		t.Fatal("wrong subject")
	}
	pick.A = "The east office."
	if bindingVeto(evidence, pick, rival, pick.Q) != "unbound answer term" {
		t.Fatal("rival clause supplied the answer")
	}
	pick.A = "The south office."
	if bindingVeto(evidence, pick, rival, pick.Q) != "unbound answer term" {
		t.Fatal("absent location")
	}
}
