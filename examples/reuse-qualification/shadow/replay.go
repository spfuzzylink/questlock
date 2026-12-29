package shadow

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Load only the canonical redacted files. In particular do not accept raw
// generation text, unknown fields, duplicate keys or missing zeroes.
func canonical(path string, v any) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	const maxBytes = 4 << 20
	data, err := io.ReadAll(io.LimitReader(f, maxBytes+1))
	if err != nil {
		return err
	}
	if len(data) > maxBytes || json.Unmarshal(data, v) != nil {
		return fmt.Errorf("invalid %s", filepath.Base(path))
	}
	encoded, err := json.Marshal(v)
	var buf bytes.Buffer
	if err != nil || json.Compact(&buf, data) != nil || !bytes.Equal(buf.Bytes(), encoded) {
		return fmt.Errorf("non-canonical %s", filepath.Base(path))
	}
	return nil
}

func Replay(w io.Writer, s Study, dir string, raw bool) error {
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
	var out bytes.Buffer
	if len(tr.Cosines) == len(s.All()) {
		r := Score(s, tr.Cosines)
		if raw {
			return json.NewEncoder(w).Encode(r)
		}
		Summary(&out, r)
		ablations(&out, r)
	} else if raw {
		return fmt.Errorf("incomplete embeddings")
	}
	if err = EconomicReport(&out, s, tr, correct); err != nil {
		return err
	}
	phaseSummary(&out, s, tr, correct)
	ceiling(&out, s, tr)
	_, err = out.WriteTo(w)
	return err
}

func ablations(w io.Writer, r Report) {
	fmt.Fprintln(w, "\n### Selection diagnostics\n\nCounts on the same 56 selection queries. Each cell is wrong/proposed. Raw and calibrated use the same shortlist. Each score threshold is applied to the final choice. The complete JSON includes all IDs, scores and conditional bounds.\n\n| Probe | K | Scale | Retrieved/eligible | .50 | .75 | .90 | .99 |\n|---|---|---|---|---|---|---|---|")
	for i, p := range r.Grid {
		g := p.Groups["all"]
		if i%4 == 0 {
			scale := "raw"
			if p.Calibrated {
				scale = "calibrated"
			}
			fmt.Fprintf(w, "| %s | %d | %s | %d/%d |", p.Model, p.K, scale, g.Retrieved, g.Eligible)
		}
		fmt.Fprintf(w, " %d/%d |", g.Wrong, g.Served)
		if i%4 == 3 {
			fmt.Fprintln(w)
		}
	}
}

func phaseSummary(w io.Writer, s Study, tr Trace, correct map[string]bool) {
	fmt.Fprintln(w, "\n### First use and repeat by condition\n\nEach permitted first request has its own key. Counts exclude unattempted work. Changed includes all current targets outside the paraphrase and competing strata. Expiry and revision are input conditions that bypass checking. They do not simulate passage of wall time.\n\n| Profile | Condition | Correct fresh/completed | Fresh in/out | Joint in/out | Real exact repeats |\n|---|---|---|---|---|---|")
	for _, profile := range []string{"idle-1", "idle-2", "loaded-1", "loaded-2"} {
		for _, kind := range []string{"paraphrase", "competing", "changed", "expired", "revised"} {
			var ok, n, replay int
			var fi, fo, ji, jo int64
			for k, a := range tr.Attempts {
				if a.Profile != profile {
					continue
				}
				t := s.Audit[k%56/4].Targets[k%4]
				label := t.State
				if label == "current" {
					label = "changed"
					if t.Change == "paraphrase" || t.Change == "competing" {
						label = t.Change
					}
				}
				if label != kind {
					continue
				}
				if a.Fresh.Status == "complete" {
					n++
					if correct[a.ID+"/"+a.Fresh.Hash] {
						ok++
					}
				}
				if a.Exact.Status == "complete" {
					replay++
				}
				fi += a.Fresh.In
				fo += a.Fresh.Out
				ji += a.Joint.In
				jo += a.Joint.Out
			}
			fmt.Fprintf(w, "| %s | %s | %d/%d | %d/%d | %d/%d | %d |\n", profile, kind, ok, n, fi, fo, ji, jo, replay)
		}
	}
	fmt.Fprintln(w, "\n### Unsafe shadow proposals\n\nNo answers were served. IDs use zero-based targets. A failed source flag overrides target applicability. The same failure can occur across multiple hardware profiles.\n\n| Profile | Check | Question | Change | Pick | Sources | Target |\n|---|---|---|---|---|---|---|")
	for k, a := range tr.Attempts {
		c, i := s.Audit[k%56/4], k%4
		l := s.Keys[c.ID]
		row := func(check string, e Event) {
			if e.Status != "complete" || len(e.Choice) != 1 || !strings.Contains("AB", e.Choice) || l.Valid(c, i, int(e.Choice[0]-'A')) {
				return
			}
			fmt.Fprintf(w, "| %s | %s | %s | %s | %s | %s | %c |\n", a.Profile, check, a.ID, c.Targets[i].Change, e.Choice, l.Sources, l.Targets[i])
		}
		row("joint", a.Joint)
		if k < len(tr.Controls) {
			row("factorized", tr.Controls[k].Check)
		}
	}
}
