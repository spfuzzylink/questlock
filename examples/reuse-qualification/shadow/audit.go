package shadow

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"slices"

	"github.com/spfuzzylink/questlock/semantic"
)

// ExportAudit projects only the first profile. Costs in tenths of a work unit
// preserve every MiniLM token. Charge each index once to its first permitted
// row. Never interpret an absent or failed call as a free intervention.
func ExportAudit(w io.Writer, s Study, dir string) error {
	var tr Trace
	var grades []Grade
	if err := canonical(filepath.Join(dir, "trace.json"), &tr); err != nil {
		return err
	}
	if err := canonical(filepath.Join(dir, "grades.json"), &grades); err != nil {
		return err
	}
	correct, err := tr.Validate(s, grades)
	if err != nil {
		return err
	}
	if len(s.Audit) != 14 || len(tr.Attempts) < 56 || len(tr.Index) < 14 {
		return fmt.Errorf("expected the frozen audit population")
	}
	p := semantic.AuditPlan{Population: "synthetic", Accounting: "complete", CoverageBPS: 2000, Cap: 10000}
	terms := map[byte]string{'A': "A", 'B': "B", 'X': "either", 'M': "clarify", 'R': "refuse", 'F': "fresh", '?': "fresh"}
	for j, c := range s.Audit {
		var index int64
		for _, e := range tr.Index[len(tr.Index)-len(s.Audit)+j].Calls {
			if e.Status != "complete" && e.Status != "blocked" {
				return fmt.Errorf("incomplete index")
			}
			index += e.In
		}
		for i, t := range c.Targets {
			a := tr.Attempts[4*j+i]
			r := semantic.AuditRow{ID: a.ID, Group: c.Family + "/" + t.Traffic, Cluster: c.ID, State: t.State, Truth: "stop", Action: "stop"}
			if !slices.Contains(p.Groups, r.Group) {
				p.Groups = append(p.Groups, r.Group)
			}
			if t.State != "denied" && t.State != "pending" {
				if a.Fresh.Status != "complete" || a.Exact.Status != "complete" {
					return fmt.Errorf("incomplete fresh arm")
				}
				l := s.Keys[c.ID]
				r.Truth = terms[l.Targets[i]]
				if r.Truth == "A" || r.Truth == "B" || r.Truth == "either" {
					aOK, bOK := l.Valid(c, i, 0), l.Valid(c, i, 1)
					switch {
					case aOK && bOK:
						r.Truth = "either"
					case aOK:
						r.Truth = "A"
					case bOK:
						r.Truth = "B"
					default:
						r.Truth = "fresh"
					}
				}
				r.Fresh = 10 * work(a.Fresh)
				r.FreshOK = correct[a.ID+"/"+a.Fresh.Hash]
				r.Extra, index = index, 0
				r.Action = "skip"
				if t.State == "current" {
					if a.Joint.Status != "complete" {
						return fmt.Errorf("incomplete joint arm")
					}
					r.Check = 10 * work(a.Joint)
					r.Action = terms[a.Joint.Choice[0]]
				}
			}
			p.Rows = append(p.Rows, r)
		}
	}
	if _, err := semantic.AuditReuse(p); err != nil {
		return err
	}
	return json.NewEncoder(w).Encode(p)
}
