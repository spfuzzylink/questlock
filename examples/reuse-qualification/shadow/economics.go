package shadow

import (
	"bytes"
	"fmt"
	"io"
	"maps"
	"math"
	"slices"
)

func percentiles(times []float64) string {
	if len(times) == 0 {
		return "—"
	}
	slices.Sort(times)
	n := len(times)
	return fmt.Sprintf("%.1f/%.1f", times[(n-1)/2], times[(95*n-1)/100])
}

type observations struct {
	count           map[string]int
	in, out         int64
	ms, wait, queue []float64
}

func (o *observations) record(e Event) {
	if o.count == nil {
		o.count = map[string]int{}
	}
	o.count[e.Status]++
	o.in += e.In
	o.out += e.Out
	if e.Status == "complete" {
		o.ms = append(o.ms, e.MS)
		o.wait = append(o.wait, e.WaitMS)
	}
}

// Use the ratio of paired totals. Cluster sizes can differ after mandatory stops.
type cluster struct {
	n     int
	delta float64
}

func savings(groups []cluster) (float64, string) {
	var total, n float64
	for _, g := range groups {
		total += g.delta
		n += float64(g.n)
	}
	mean := total / n
	if len(groups) != 14 {
		return mean, "—"
	}
	var ss float64
	for _, g := range groups {
		residual := g.delta - float64(g.n)*mean
		ss += residual * residual
	}
	return mean, fmt.Sprintf("%.2f", mean-1.771*math.Sqrt(14*ss/13)/n)
}

type quality struct {
	all, eligible, retrieved, served, wrong, falseHit, clarified, missing, ok, n, regressed int
}

func (q *quality) add(c Case, i int, l Label, choice string, pick int, good, fresh bool) {
	q.all++
	if c.Targets[i].State == "denied" || c.Targets[i].State == "pending" {
		return
	}
	q.n++
	if good {
		q.ok++
	} else if fresh {
		q.regressed++
	}
	if l.Targets[i] == 'M' {
		q.missing++
		if good {
			q.clarified++
		}
	}
	eligible := l.Valid(c, i, 0) || l.Valid(c, i, 1)
	if eligible {
		q.eligible++
		if pick == -1 || pick >= 0 && l.Valid(c, i, pick) {
			q.retrieved++
		}
	}
	if choice == "A" || choice == "B" {
		q.served++
		if !good {
			q.wrong++
		}
		if !eligible {
			q.falseHit++
		}
	}
}

func work(e Event) int64 { return e.In + 4*e.Out }

type comparison struct {
	groups                  map[string]*quality
	first, checks, fallback int64
	calls, failed           int
	deltas                  map[int][]cluster
}

func (m *comparison) evaluate(s Study, tr Trace, trials []Trial, correct map[string]bool, policy string) bool {
	freshOnly := policy == "fresh"
	m.groups = map[string]*quality{"all": {}}
	m.deltas = map[int][]cluster{}
	for j, c := range s.Audit {
		label := s.Keys[c.ID]
		var pair cluster
		diff := 0
		for i, t := range c.Targets {
			k := 4*j + i
			a := trials[k]
			e, pick := a.Joint, -1
			if policy == "factorized" {
				e, pick = tr.Controls[k].Check, tr.Controls[k].Pick
			}
			if freshOnly {
				pick = -2
			}
			fresh := correct[a.ID+"/"+a.Fresh.Hash]
			good, choice := fresh, "F"
			if t.State != "denied" && t.State != "pending" {
				if a.Fresh.Status != "complete" || a.Exact.Status != "complete" {
					return false
				}
				if !freshOnly && t.State == "current" && !(policy == "cost-aware" && Skip(c, i, tr.Cosines[c.ID])) {
					if e.Status != "complete" {
						return false
					}
					choice = e.Choice
					m.checks += work(e)
					pair.delta -= float64(work(e))
				}
				m.first += work(a.Fresh)
				pair.delta += float64(work(a.Fresh))
				pair.n++
				if !fresh {
					m.failed++
					diff++
				}
				switch choice {
				case "A", "B":
					good = label.Valid(c, i, int(choice[0]-'A'))
				case "M", "R":
					good = label.Targets[i] == choice[0]
				default:
					m.calls++
					m.fallback += work(a.Fresh)
					pair.delta -= float64(work(a.Fresh))
				}
				if !good {
					diff--
				}

			}
			for _, key := range []string{"all", c.Family + "/" + t.Traffic} {
				if m.groups[key] == nil {
					m.groups[key] = &quality{}
				}
				m.groups[key].add(c, i, label, choice, pick, good, fresh)
			}
		}
		if !freshOnly {
			for _, e := range tr.Index[len(tr.Index)-len(s.Audit)+j].Calls {
				pair.delta -= .1 * float64(e.In)
			}
		}
		for _, p := range []int{0, 500, 5000} {
			m.deltas[p] = append(m.deltas[p], cluster{pair.n, pair.delta + float64(p*diff)})
		}
	}
	return true
}

// EconomicReport consumes validated, aligned observations and independent fresh grades.
func EconomicReport(w io.Writer, s Study, tr Trace, correct map[string]bool) error {
	var b, detail bytes.Buffer
	obs := map[string]*observations{}
	record := func(name string, e Event) {
		if obs[name] == nil {
			obs[name] = &observations{}
		}
		obs[name].record(e)
	}
	var fixed, index int64
	ready := true
	for j, row := range tr.Index {
		for k, e := range row.Calls {
			name := "MiniLM development"
			if j >= len(tr.Index)-len(s.Audit) {
				name = "MiniLM audit lookup"
				if k < 2 {
					name = "MiniLM audit index"
					fixed += e.In
				}
				index += e.In
				ready = ready && (e.Status == "complete" || e.Status == "blocked")
			}
			record(name, e)
		}
	}
	profiles := map[string][]Trial{}
	for _, a := range tr.Attempts {
		if _, ok := correct[a.ID+"/"+a.Fresh.Hash]; a.Fresh.Status == "complete" && !ok {
			return fmt.Errorf("missing fresh grade for %s %s", a.Profile, a.ID)
		}
		profiles[a.Profile] = append(profiles[a.Profile], a)
		record(a.Profile+" first", a.Fresh)
		record(a.Profile+" exact", a.Exact)
		record(a.Profile+" joint", a.Joint)
		if a.Fresh.Status == "complete" {
			o := obs[a.Profile+" first"]
			o.queue = append(o.queue, a.QueueMS)
		}
	}
	var source int64
	for _, c := range tr.Controls {
		record("idle-1 factorized", c.Check)
		source += c.SourceIn + 4*c.SourceOut
	}

	fmt.Fprintf(&b, "\n### Observed shadow work\n\nMinimum available bytes %d. Wall ms %v. Times are completed-event p50/p95 ms including admission. Queue is separate. Counts show complete/blocked/error/unattempted. Missing usage remains unknown.\n\n", tr.MinAvailableBytes, tr.WallMS)
	fmt.Fprintln(&b, "| Phase | Counts | Input/output | Time | Admission | Queue |\n|---|---|---|---|---|---|")
	for _, name := range slices.Sorted(maps.Keys(obs)) {
		o := obs[name]
		fmt.Fprintf(&b, "| %s | %d/%d/%d/%d | %d/%d | %s | %s | %s |\n", name, o.count["complete"], o.count["blocked"], o.count["error"], o.count["unattempted"], o.in, o.out, percentiles(o.ms), percentiles(o.wait), percentiles(o.queue))
	}
	stops := map[string]int{"denied": 0, "pending": 0}
	for _, c := range s.Audit {
		for _, t := range c.Targets {
			if _, ok := stops[t.State]; ok {
				stops[t.State]++
			}
		}
	}
	fmt.Fprintf(&b, "\nStops per profile include %d denied and %d pending requests.\n", stops["denied"], stops["pending"])
	fmt.Fprintf(&b, "\n### Matched first requests\n\nUnits are Qwen input + 4 × output + 0.1 × MiniLM input. Index construction costs %.1f of %.1f audit embedding units. Factorized checks include %d source units. Existing answers are sunk. The observed exact repeat is common to both arms and adds no savings. Denied and pending requests count toward coverage only. Incomplete comparisons are withheld.\n\n", float64(fixed)/10, float64(index)/10, source)
	fmt.Fprintln(&b, "| Profile | Policy | First calls | Check units | Fresh calls/units | Correct | Lost correct |\n|---|---|---|---|---|---|---|")
	var costs bytes.Buffer
	fmt.Fprintln(&costs, "\n| Profile | Policy | Failure penalty | Baseline | Alternative | Saved/request | Lower 95% | First profitable N |\n|---|---|---|---|---|---|---|---|")
	fmt.Fprintln(&detail, "\n<details><summary>Quality by family and traffic</summary>\n\nZero denominators are undefined. Joint reads both candidates. Retrieval precedes the cost veto. Clarifications include graded fresh fallbacks.\n\n| Profile | Policy | Group | Retrieved/eligible | Wrong/served | False/permitted ineligible | Missed/eligible | Served/all | Clarified/required | Correct/permitted | Lost correct |\n|---|---|---|---|---|---|---|---|---|---|---|")
	for _, profile := range slices.Sorted(maps.Keys(profiles)) {
		for _, policy := range []string{"fresh", "joint", "cost-aware", "factorized"} {
			if policy == "factorized" && profile != "idle-1" {
				continue
			}
			freshOnly := policy == "fresh"
			full := freshOnly || ready
			fixedCost, emb := fixed, index
			if freshOnly {
				fixedCost, emb = 0, 0
			}
			if policy == "factorized" {
				fixedCost += 10 * source
			}
			var m comparison
			full = full && m.evaluate(s, tr, profiles[profile], correct, policy) && m.groups["all"].n > 0
			if !full {
				fmt.Fprintf(&b, "| %s | %s | incomplete | — | — | — | — |\n", profile, policy)
				continue
			}
			g := m.groups["all"]
			fmt.Fprintf(&b, "| %s | %s | %d | %d | %d/%d | %d | %d |\n", profile, policy, g.n, m.checks, m.calls, m.fallback, g.ok, g.regressed)
			for _, key := range slices.Sorted(maps.Keys(m.groups)) {
				q := m.groups[key]
				fmt.Fprintf(&detail, "| %s | %s | %s | %d/%d | %d/%d | %d/%d | %d/%d | %d/%d | %d/%d | %d/%d | %d |\n", profile, policy, key, q.retrieved, q.eligible, q.wrong, q.served, q.falseHit, q.n-q.eligible, q.eligible-q.served+q.wrong, q.eligible, q.served, q.all, q.clarified, q.missing, q.ok, q.n, q.regressed)
			}
			if freshOnly {
				continue
			}
			for _, p := range []int{0, 500, 5000} {
				base := 10 * (m.first + int64(m.failed*p))
				alt := 10*(m.checks+m.fallback+int64((g.n-g.ok)*p)) + emb
				mean, lower := savings(m.deltas[p])
				n := "—"
				if recurring := base - alt + fixedCost; recurring > 0 {
					n = fmt.Sprint(1 + fixedCost*int64(g.n)/recurring)
				}
				fmt.Fprintf(&costs, "| %s | %s | %d | %.1f | %.1f | %.2f | %s | %s |\n", profile, policy, p, float64(base)/10, float64(alt)/10, mean, lower, n)
			}
		}
	}
	b.Write(costs.Bytes())
	fmt.Fprintln(&b, "\nLower estimates use 14 paired organization totals with t = 1.771 and are descriptive. Profitability assumes the same mix and one index and source verification cycle. Training and human costs remain outside these estimates. No billing or human acceptance measured. Insufficient independent evidence for any deployment.")
	b.Write(detail.Bytes())
	fmt.Fprintln(&b, "\n</details>")
	_, err := b.WriteTo(w)
	return err
}
