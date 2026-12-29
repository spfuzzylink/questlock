package shadow

import "strings"

// Measurements never contain an answer or an embedding. Hash binds the private
// fresh result to its subsequent blind review and the real exact repeat.
type Event struct {
	Status     string
	In, Out    int64
	Hash       string `json:",omitempty"`
	Choice     string `json:",omitempty"`
	MS, WaitMS float64
}
type Trial struct {
	Profile, ID         string
	Worker              int
	QueueMS             float64
	Fresh, Exact, Joint Event
}
type Control struct {
	ID                  string
	Pick                int
	SourceIn, SourceOut int64
	Check               Event
}
type Index struct {
	ID    string
	Calls [6]Event
}
type Trace struct {
	Index             []Index
	Cosines           Dense
	Attempts          []Trial
	Controls          []Control
	WallMS            map[string]int64
	MinAvailableBytes int64
}

func Plan(s Study) Trace {
	tr := Trace{Cosines: Dense{}, WallMS: map[string]int64{}}
	for _, c := range s.All() {
		row := Index{ID: c.ID}
		for j := range row.Calls {
			row.Calls[j].Status = "unattempted"
			if j >= 2 && c.Targets[j-2].State != "current" {
				row.Calls[j].Status = "blocked"
			}
		}
		tr.Index = append(tr.Index, row)
	}
	for _, profile := range []string{"idle-1", "idle-2", "loaded-1", "loaded-2"} {
		for n, c := range s.Audit {
			for i, t := range c.Targets {
				a := Trial{Profile: profile, ID: c.Key(i), Worker: 1}
				if profile[len(profile)-1] == '2' {
					a.Worker += n % 2
				}
				a.Fresh.Status = "unattempted"
				if t.State == "denied" || t.State == "pending" {
					a.Fresh.Status = "blocked"
				}
				a.Exact.Status = a.Fresh.Status
				a.Joint.Status = "unattempted"
				if t.State != "current" {
					a.Joint.Status = "blocked"
				}
				tr.Attempts = append(tr.Attempts, a)
				if profile == "idle-1" {
					tr.Controls = append(tr.Controls, Control{ID: a.ID, Pick: -1, Check: a.Joint})
				}
			}
		}
	}
	return tr
}

// Skip is a cost veto only. It cannot turn a blocked candidate into a hit.
func Skip(c Case, i int, sim Similarity) bool {
	if c.Targets[i].State != "current" {
		return true
	}
	h := Hybrid(c, i, sim)
	return max(h[0], h[1]) < 0.25 || len(strings.Fields(c.Sources[0].A)) < 18 && len(strings.Fields(c.Sources[1].A)) < 18
}
