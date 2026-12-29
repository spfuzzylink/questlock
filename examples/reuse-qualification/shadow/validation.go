package shadow

import (
	"encoding/hex"
	"fmt"
	"math"
	"strings"
)

// Grade binds a blind assessment to one question and one exact answer. A
// generic refusal can be correct on one target and a failure on another.
type Grade struct {
	ID, Hash             string
	First, Second, Final bool
	Reason               string
}

func (e Event) valid(kind, planned string) bool {
	if planned == "blocked" {
		return e == (Event{Status: "blocked"})
	}
	if e.Status == "unattempted" {
		return e == (Event{Status: "unattempted"})
	}
	if e.In < 0 || e.Out < 0 || e.In > 1<<20 || e.Out > 1<<20 || e.MS < 0 || e.WaitMS < 0 || e.WaitMS > e.MS || math.IsNaN(e.MS+e.WaitMS) || math.IsInf(e.MS+e.WaitMS, 0) {
		return false
	}
	if e.Status == "error" {
		return true
	}
	if e.Status != "complete" || e.MS <= 0 {
		return false
	}
	if kind == "index" {
		return e.In > 0 && e.Out == 0 && e.Hash == "" && e.Choice == ""
	}
	if kind == "control" {
		return e.Hash == "" && e.In <= 16384 && e.Out <= 512 && len(e.Choice) == 1 && strings.Contains("ABF?", e.Choice)
	}
	if _, err := hex.DecodeString(e.Hash); err != nil || len(e.Hash) != 64 {
		return false
	}
	if kind == "exact" {
		return e.In == 0 && e.Out == 0 && e.WaitMS == 0 && e.Choice == ""
	}
	if e.In < 1 || e.In > 8192 || e.Out < 1 {
		return false
	}
	if kind == "joint" {
		return e.Out <= 16 && len(e.Choice) == 1 && strings.Contains("ABMRF?", e.Choice) && (e.Choice == "?" || digest([]byte(e.Choice)) == e.Hash)
	}
	return e.Choice == "" && e.Out <= 192
}

func (tr Trace) Validate(s Study, grades []Grade) (map[string]bool, error) {
	plan := Plan(s)
	if len(tr.Attempts) != len(plan.Attempts) || len(tr.Index) != len(plan.Index) || len(tr.Controls) != len(plan.Controls) {
		return nil, fmt.Errorf("incomplete study plan")
	}
	if len(tr.Cosines) > len(tr.Index) {
		return nil, fmt.Errorf("extra similarity")
	}
	done := true
	indexed := 0
	for j, row := range tr.Index {
		p := plan.Index[j]
		if row.ID != p.ID {
			return nil, fmt.Errorf("index order %d", j)
		}
		sim, present := tr.Cosines[row.ID]
		for i, e := range row.Calls {
			if !e.valid("index", p.Calls[i].Status) || (!done && e.Status != "unattempted" && e.Status != "blocked") {
				return nil, fmt.Errorf("invalid index %s/%d", row.ID, i)
			}
			if e.Status != "complete" && e.Status != "blocked" {
				done = false
			}
			if i >= 2 {
				for _, v := range sim.Target[i-2] {
					if !(v >= -1 && v <= 1) || e.Status == "blocked" && v != 0 {
						return nil, fmt.Errorf("invalid target cosine %s", row.ID)
					}
				}
			}
		}
		if done != present || !(sim.Pair >= -1 && sim.Pair <= 1) {
			return nil, fmt.Errorf("missing or invalid index %s", row.ID)
		}
		if present {
			indexed++
		}
	}
	if indexed != len(tr.Cosines) {
		return nil, fmt.Errorf("unknown similarity")
	}
	expected := map[string]bool{}
	usage := map[string][2]int64{}
	profilesComplete := true
	// At most two workers may finish independent jobs from a loaded pair.
	// A failure must never be followed by a later batch or profile.
	stoppedAt := -1
	stoppedWorker := map[int]bool{}
	for j, a := range tr.Attempts {
		p := plan.Attempts[j]
		if a.ID != p.ID || a.Profile != p.Profile || a.Worker != p.Worker || a.QueueMS < 0 ||
			!a.Fresh.valid("fresh", p.Fresh.Status) || !a.Exact.valid("exact", p.Exact.Status) || !a.Joint.valid("joint", p.Joint.Status) {
			return nil, fmt.Errorf("invalid trial %d", j)
		}
		if a.Fresh.Status == "blocked" {
			continue
		}
		batch := j / 4
		if strings.HasPrefix(a.Profile, "loaded-") {
			batch -= batch % 2
		}
		if (stoppedWorker[a.Worker] || stoppedAt >= 0 && batch > stoppedAt) && a.Fresh.Status != "unattempted" {
			return nil, fmt.Errorf("continued after stop %d", j)
		}
		if !done && a.Fresh.Status != "unattempted" || a.Fresh.Status != "complete" && a.Exact.Status != "unattempted" ||
			a.Exact.Status == "complete" && a.Fresh.Hash != a.Exact.Hash ||
			a.Exact.Status != "complete" && a.Joint.Status != "unattempted" && a.Joint.Status != "blocked" {
			return nil, fmt.Errorf("invalid replay chain %d", j)
		}
		if a.Exact.Status != "complete" || (a.Joint.Status != "complete" && a.Joint.Status != "blocked") {
			profilesComplete = false
			stoppedWorker[a.Worker] = true
		}
		if !profilesComplete && stoppedAt < 0 {
			stoppedAt = batch
		}
		if a.Fresh.Status == "complete" {
			expected[a.ID+"/"+a.Fresh.Hash] = true
		}
		cost := usage[a.Profile]
		cost[0] += a.Fresh.In + a.Joint.In
		cost[1] += a.Fresh.Out + a.Joint.Out
		if cost[0] > 100000 || cost[1] > 6400 {
			return nil, fmt.Errorf("profile exceeds budget")
		}
		usage[a.Profile] = cost
	}
	var input, output int64
	for j, r := range tr.Controls {
		p := plan.Controls[j]
		if p.ID != r.ID || !r.Check.valid("control", p.Check.Status) || r.SourceIn < 0 || r.SourceOut < 0 || r.SourceIn > r.Check.In || r.SourceOut > r.Check.Out {
			return nil, fmt.Errorf("invalid control %d", j)
		}
		if r.Check.Status == "blocked" || r.Check.Status == "unattempted" {
			if r != p {
				return nil, fmt.Errorf("unexpected control work %d", j)
			}
			if r.Check.Status == "unattempted" {
				profilesComplete = false
			}
			continue
		}
		if !profilesComplete {
			return nil, fmt.Errorf("control after incomplete work")
		}
		c := s.Audit[j/4]
		h := Hybrid(c, j%4, tr.Cosines[c.ID])
		want := 0
		if h[1] > h[0] {
			want = 1
		}
		if r.Pick != want || r.Check.Choice == "A" && want != 0 || r.Check.Choice == "B" && want != 1 {
			return nil, fmt.Errorf("wrong control candidate %d", j)
		}
		input += r.Check.In
		output += r.Check.Out
		if r.Check.Status != "complete" {
			profilesComplete = false
		}
	}
	if input > 124288 || output > 7168 {
		return nil, fmt.Errorf("control exceeds budget")
	}
	out := map[string]bool{}
	for _, g := range grades {
		k := g.ID + "/" + g.Hash
		if !expected[k] || (!g.Final || g.First != g.Second) && strings.TrimSpace(g.Reason) == "" || g.First == g.Second && g.First != g.Final {
			return nil, fmt.Errorf("unexpected or inconsistent grade %s", g.ID)
		}
		out[k] = g.Final
		delete(expected, k)
	}
	if len(expected) > 0 {
		return nil, fmt.Errorf("missing independent review")
	}
	return out, nil
}
