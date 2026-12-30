package shadow

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type stageTimes struct {
	TotalMS  float64
	P50P95MS [2]float64
	samples  []float64
}

func (t *stageTimes) add(ms float64) {
	t.TotalMS += ms
	t.samples = append(t.samples, ms)
	t.P50P95MS = contrastTimes(t.samples)
}

type stageGroup struct {
	Requests, Proposed, Fallbacks   int
	QwenInput, QwenOutput, TargetUS int64
	AvoidedMS, FallbackMS           float64
	Fresh, Queue, TargetReads       stageTimes
}

type stageProfile struct {
	ContrastProfile
	IncludingDevelopment           []ContrastSavings
	Reader                         *encoderWork
	UnallocatedOverheadUS          int64
	SourceReadsPerOrg, ExactRepeat stageTimes
	Targets                        map[string]*stageGroup
}

// FocusedStages replays the frozen tide directory offline. All measurements
// are validated together before using indices to attribute individual reads.
func FocusedStages(w io.Writer, dir string) error {
	var evidence bytes.Buffer
	raw := map[string][]byte{}
	for _, name := range []string{"period.json", "resolved.txt", "measure.jsonl", "trace.json", "grades.json"} {
		f, err := os.Open(filepath.Join(dir, name))
		if err != nil {
			return err
		}
		b, err := io.ReadAll(io.LimitReader(f, (4<<20)+1))
		f.Close()
		if len(b) > 4<<20 {
			return fmt.Errorf("oversized %s", name)
		}
		if err != nil {
			return err
		}
		raw[name] = b
		fmt.Fprintln(&evidence, digest(b))
	}
	if digest(evidence.Bytes()) != "8fbcfe260ba1ae666d20d23019ea8a4d29679a01c01a3de2f05e277e672572e3" {
		return fmt.Errorf("changed tide observations")
	}
	var cases []Case
	var tr ContrastFresh
	var grades []Grade
	for file, dest := range map[string]any{"period.json": &cases, "trace.json": &tr, "grades.json": &grades} {
		if err := json.Unmarshal(raw[file], dest); err != nil {
			return err
		}
	}
	keys, err := labels(raw["resolved.txt"], cases)
	if err != nil {
		return err
	}
	policy, err := FocusedPolicy()
	if err != nil {
		return err
	}
	r := contrastReport{Groups: map[string]*Metrics{}, Work: map[string]*encoderWork{}, Decisions: map[string][4]ContrastDecision{}}
	checks, err := r.checks(raw["measure.jsonl"], cases, keys, policy)
	if err != nil {
		return err
	}
	r.Profiles, err = CompareContrast(cases, keys, tr, grades, checks)
	if err != nil {
		return err
	}
	if err = r.includeDevelopment(cases, keys, tr, grades, checks); err != nil {
		return err
	}
	r.finish()
	out := struct {
		Status                           string
		DevelopmentUS, MinAvailableBytes int64
		Profiles                         []stageProfile
	}{r.Status, r.DevelopmentUS, tr.MinAvailableBytes, nil}

	// checks validated the same bytes and order. Retain per-target read
	// durations here without changing the original matched report format.
	dec := json.NewDecoder(bytes.NewReader(raw["measure.jsonl"]))
	for rep, p := range r.Profiles {
		reader := r.Work[p.Profile]
		s := stageProfile{ContrastProfile: p, IncludingDevelopment: r.IncludingDevelopment[p.Profile], Reader: reader,
			UnallocatedOverheadUS: p.CostUS - reader.SourceUS - reader.TargetUS - reader.WaitUS,
			Targets:               map[string]*stageGroup{}}
		for j, c := range cases {
			var row sequenceRecord
			if err := dec.Decode(new(json.RawMessage)); err != nil {
				return err
			}
			if err := dec.Decode(&row); err != nil {
				return err
			}
			var source int64
			var target [4]int64
			for _, step := range row.Result.Steps {
				if step.Source {
					source += step.Value.US
				} else {
					target[step.Index] += step.Value.US
				}
			}
			s.SourceReadsPerOrg.add(float64(source) / 1000)
			first := true
			k := rep*len(cases) + j
			for i, t := range c.Targets {
				a := tr.Attempts[4*k+i]
				if a.Fresh.Status == "blocked" {
					continue
				}
				name := t.State
				if t.State == "current" {
					name = "changed"
					if t.Change == "paraphrase" {
						name = "later_paraphrase"
						if first {
							name = "first_paraphrase"
							first = false
						}
					}
				}
				if s.Targets[name] == nil {
					s.Targets[name] = new(stageGroup)
				}
				g := s.Targets[name]
				g.Requests++
				g.QwenInput += a.Fresh.In
				g.QwenOutput += a.Fresh.Out
				g.Fresh.add(a.Fresh.MS)
				g.Queue.add(a.QueueMS)
				g.TargetUS += target[i]
				g.TargetReads.add(float64(target[i]) / 1000)
				s.ExactRepeat.add(a.Exact.MS)
				if checks[k].Decisions[i] == "F" {
					g.Fallbacks++
					g.FallbackMS += a.Fresh.MS
				} else {
					g.Proposed++
					g.AvoidedMS += a.Fresh.MS
				}
			}
		}
		out.Profiles = append(out.Profiles, s)
	}
	return json.NewEncoder(w).Encode(out)
}
