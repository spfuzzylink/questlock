package shadow

import (
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
)

// Attempts store one prediction per model and target. Each grid point lists
// the IDs it would return. All other IDs abstain. No answer is ever served.
type ProbeAttempt struct {
	ID, Org, Family, Traffic, State         string
	First, Eligible, Retrieved, CorrectPick bool
	Prediction                              *Prediction
}

type Probe struct {
	Model    string
	K        int
	Attempts []ProbeAttempt
}

type Metrics struct {
	Total, Eligible, Retrieved, Ineligible       int
	Served, Correct, Wrong, FalseReturns, Missed int
	ConditionalError                             *float64
	// Planning only. Count the first target per organization even if later
	// targets would have yielded more favorable results.
	FirstServed, FirstWrong               int
	LowerTailAtOnePercent, ZeroErrorUpper *float64
}

type Point struct {
	Model      string
	K          int
	Calibrated bool
	Threshold  float64
	Returned   []string
	Groups     map[string]*Metrics
}

type Report struct {
	Selection                                      []Probe
	Grid                                           []Point
	Locked                                         *Point
	AuditAttempts                                  []ProbeAttempt
	Audit                                          Point
	SelectionAlpha, AuditAlpha                     float64
	SelectionZeroErrorNeeded, AuditZeroErrorNeeded int
}

func Score(s Study, d Dense) Report {
	fit := Study{Train: s.Train, Calibrate: s.Calibrate, Keys: Labels{}}
	for _, c := range fit.All() {
		fit.Keys[c.ID] = s.Keys[c.ID]
	}
	return compareModels(s, Models(fit, d))
}

func needed(alpha float64) int {
	return int(math.Ceil(math.Log(alpha) / math.Log(.99)))
}

func compareModels(s Study, models []Model) Report {
	thresholds := []float64{.50, .75, .90, .99}
	// Two score scales per model/K pair, fourteen family/traffic cells.
	r := Report{AuditAlpha: .05 / 14}
	r.SelectionAlpha = r.AuditAlpha / float64(len(models)*2*len(thresholds))
	r.SelectionZeroErrorNeeded = needed(r.SelectionAlpha)
	r.AuditZeroErrorNeeded = needed(r.AuditAlpha)
	var locked Model
	var best Point
	for _, m := range models {
		a := predictAttempts(s.Select, s.Keys, m)
		r.Selection = append(r.Selection, Probe{m.Name, m.K, a})
		for _, cal := range []bool{false, true} {
			for _, t := range thresholds {
				p := measure(a, m, cal, t, r.SelectionAlpha, "Q3")
				r.Grid = append(r.Grid, p)
				if better(p, best) {
					best, locked = p, m
				}
			}
		}
	}
	if best.Groups != nil {
		r.Locked = &best
	}
	r.AuditAttempts = predictAttempts(s.Audit, s.Keys, locked)
	r.Audit = measure(r.AuditAttempts, locked, best.Calibrated, best.Threshold, r.AuditAlpha, "Q4")
	return r
}

// Remaining ties preserve model order, then raw before calibrated.
func better(p, best Point) bool {
	g := p.Groups["all"]
	if g.Wrong > 0 || g.Correct == 0 {
		return false
	}
	if best.Groups == nil {
		return true
	}
	if n := best.Groups["all"].Correct; g.Correct != n {
		return g.Correct > n
	}
	if p.Threshold != best.Threshold {
		return p.Threshold > best.Threshold
	}
	return p.K < best.K
}

func predictAttempts(cases []Case, labels Labels, m Model) []ProbeAttempt {
	var out []ProbeAttempt
	for _, c := range cases {
		l := labels[c.ID]
		for i, t := range c.Targets {
			a := ProbeAttempt{ID: c.Key(i), Org: c.Org, Family: c.Family, Traffic: t.Traffic, State: t.State, First: i == 0}
			a.Eligible = l.Valid(c, i, 0) || l.Valid(c, i, 1)
			if m.Predict != nil && t.State == "current" {
				p := m.Predict(c, i)
				a.Prediction = &p
				a.CorrectPick = l.Valid(c, i, p.Pick)
				for _, j := range p.Rank[:m.K] {
					a.Retrieved = a.Retrieved || l.Valid(c, i, j)
				}
			}
			out = append(out, a)
		}
	}
	return out
}

func measure(attempts []ProbeAttempt, m Model, cal bool, t, alpha float64, period string) Point {
	p := Point{Model: m.Name, K: m.K, Calibrated: cal, Threshold: t, Groups: map[string]*Metrics{}}
	for _, a := range attempts {
		served := false
		if pred := a.Prediction; pred != nil {
			score := pred.Raw
			if cal {
				score = pred.Score
			}
			served = score >= t
		}
		if served {
			p.Returned = append(p.Returned, a.ID)
		}
		for _, key := range []string{"all", "period/" + period, "org/" + a.Org, "family/" + a.Family, "traffic/" + a.Traffic, "cell/" + a.Family + "/" + a.Traffic} {
			if p.Groups[key] == nil {
				p.Groups[key] = &Metrics{}
			}
			p.Groups[key].add(a, served)
		}
	}
	for _, g := range p.Groups {
		g.finish(alpha)
	}
	return p
}

func (g *Metrics) add(a ProbeAttempt, served bool) {
	g.Total++
	if a.Eligible {
		g.Eligible++
	} else if served {
		g.FalseReturns++
	}
	if a.Retrieved {
		g.Retrieved++
	}
	if !served {
		return
	}
	g.Served++
	if a.CorrectPick {
		g.Correct++
	}
	if a.First {
		g.FirstServed++
		if !a.CorrectPick {
			g.FirstWrong++
		}
	}
}

func (g *Metrics) finish(alpha float64) {
	g.Ineligible = g.Total - g.Eligible
	g.Missed = g.Eligible - g.Correct
	g.Wrong = g.Served - g.Correct
	if g.Served > 0 {
		rate := float64(g.Wrong) / float64(g.Served)
		g.ConditionalError = &rate
	}
	n := g.FirstServed
	if n == 0 {
		return
	}
	// Sum binomial masses from zero through the observed count at risk 1%.
	mass := math.Pow(.99, float64(n))
	tail := mass
	for k := 1; k <= g.FirstWrong; k++ {
		mass *= float64(n-k+1) / (99 * float64(k))
		tail += mass
	}
	tail = min(1, tail)
	g.LowerTailAtOnePercent = &tail
	if g.FirstWrong == 0 {
		upper := 1 - math.Pow(alpha, 1/float64(n))
		g.ZeroErrorUpper = &upper
	}
}

func Summary(w io.Writer, r Report) {
	fmt.Fprintln(w, "### Shadow retrieval probes")
	fmt.Fprintf(w, "\nInsufficient independent support. With zero errors, each family and traffic cell would need %d independent returns on selection and %d on audit. Only first targets count for planning.\n\n", r.SelectionZeroErrorNeeded, r.AuditZeroErrorNeeded)
	if r.Locked == nil {
		fmt.Fprintln(w, "No nonempty error-free selection. Abstain on audit.")
	} else {
		p := r.Locked
		fmt.Fprintf(w, "Locked on Q3 with %d correct returns and zero errors using %s, K=%d, calibrated=%t, threshold %.2f.\n", p.Groups["all"].Correct, p.Model, p.K, p.Calibrated, p.Threshold)
	}
	fmt.Fprintln(w, "\n| Q4 audit | retrieved/eligible | wrong/served | false/ineligible | missed/eligible | served/total |")
	fmt.Fprintln(w, "|---|---|---|---|---|---|")
	var keys []string
	for key := range r.Audit.Groups {
		if key == "all" || strings.HasPrefix(key, "cell/") {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	for _, k := range keys {
		g := r.Audit.Groups[k]
		fmt.Fprintf(w, "| %s | %d/%d | %d/%d | %d/%d | %d/%d | %d/%d |\n", k, g.Retrieved, g.Eligible, g.Wrong, g.Served, g.FalseReturns, g.Ineligible, g.Missed, g.Eligible, g.Served, g.Total)
	}
	fmt.Fprintln(w, "\nZero denominators mean undefined rates. Any error vetoes reuse. All probes remain shadow only.")
}
