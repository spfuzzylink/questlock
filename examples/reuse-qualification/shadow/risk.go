package shadow

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"strings"
)

// RiskReport replays two separate test families on synthetic probes.
// Pass is a numerical screen only. Neither phase authorizes serving.
type RiskReport struct {
	SyntheticOnly                                  bool
	SelectionAlpha, AuditAlpha                     float64
	SelectionZeroErrorNeeded, AuditZeroErrorNeeded int
	Selection                                      []RiskDecision
	DiagnosticIndex                                *int
	Audit                                          RiskDecision
}

type RiskDecision struct {
	Model      string
	K          int
	Calibrated bool
	Threshold  float64
	Groups     map[string]RiskGroup
	Pass       bool
}

type RiskGroup struct {
	Exploratory                                bool
	Total, Eligible, Served, Wrong             int
	Coverage, ConditionalError                 *float64
	FirstServed, FirstWrong                    int
	Alpha                                      float64
	PValue, Upper                              *float64
	RejectUnsafe                               bool
	NoSupport, InsufficientSupport, KnownError bool
	CoverageShortfall, CoverageInfeasible      bool
}

// ReplayRisk reads only the frozen study and an optional validated dense trace.
func ReplayRisk(w io.Writer, dir string) error {
	s, err := Load()
	if err != nil {
		return err
	}
	var dense Dense
	if dir != "" {
		var tr Trace
		var grades []Grade
		if err := canonical(filepath.Join(dir, "trace.json"), &tr); err != nil {
			return err
		}
		if err := canonical(filepath.Join(dir, "grades.json"), &grades); err != nil {
			return err
		}
		if _, err := tr.Validate(s, grades); err != nil {
			return err
		}
		if len(tr.Cosines) != len(s.All()) {
			return fmt.Errorf("incomplete embeddings")
		}
		dense = tr.Cosines
	}
	return json.NewEncoder(w).Encode(learnThenTest(Score(s, dense)))
}

// learnThenTest consumes a complete Score result. Preserve the grid order,
// including unsafe and empty points. Never choose another policy on audit.
func learnThenTest(r Report) RiskReport {
	out := RiskReport{SyntheticOnly: true, SelectionAlpha: r.SelectionAlpha, AuditAlpha: r.AuditAlpha,
		SelectionZeroErrorNeeded: r.SelectionZeroErrorNeeded, AuditZeroErrorNeeded: r.AuditZeroErrorNeeded}
	for i, p := range r.Grid {
		d := testPoint(p, r.SelectionAlpha)
		for _, probe := range r.Selection {
			if probe.Model == p.Model && probe.K == p.K {
				d.bySource(probe.Attempts, p.Returned)
			}
		}
		out.Selection = append(out.Selection, d)
		if q := r.Locked; q != nil && p.Model == q.Model && p.K == q.K && p.Calibrated == q.Calibrated && p.Threshold == q.Threshold {
			out.DiagnosticIndex = &i
		}
	}
	out.Audit = testPoint(r.Audit, r.AuditAlpha)
	out.Audit.bySource(r.AuditAttempts, r.Audit.Returned)
	return out
}

// Attribute an opportunity to the final pick before thresholding. These
// post-ranking groups are descriptive only. Do not reselect the first target.
func (d *RiskDecision) bySource(attempts []ProbeAttempt, returned []string) {
	served := map[string]bool{}
	for _, id := range returned {
		served[id] = true
	}
	counts := map[string]*Metrics{}
	for _, a := range attempts {
		for _, suffix := range []string{"/A", "/B"} {
			k := "source/" + a.Org + suffix
			if counts[k] == nil {
				counts[k] = new(Metrics)
			}
		}
		if a.Prediction == nil {
			continue
		}
		key := fmt.Sprintf("source/%s/%c", a.Org, 'A'+a.Prediction.Pick)
		counts[key].add(a, served[a.ID])
	}
	for k, m := range counts {
		m.finish(.05)
		g := testGroup(*m, .05)
		g.Exploratory = true
		d.Groups[k] = g
	}
}

func testPoint(p Point, alpha float64) RiskDecision {
	d := RiskDecision{Model: p.Model, K: p.K, Calibrated: p.Calibrated, Threshold: p.Threshold,
		Groups: map[string]RiskGroup{}, Pass: true}
	for key, m := range p.Groups {
		if !strings.HasPrefix(key, "cell/") {
			g := testGroup(*m, .05)
			g.Exploratory = true
			d.Groups[key] = g
		}
	}
	// The required family is fixed even if a cell is absent.
	for family := range strings.FieldsSeq(families) {
		for _, traffic := range []string{"ordinary", "challenge"} {
			key := "cell/" + family + "/" + traffic
			var m Metrics
			if v := p.Groups[key]; v != nil {
				m = *v
			}
			g := testGroup(m, alpha)
			d.Groups[key] = g
			if !g.RejectUnsafe || g.KnownError || g.CoverageShortfall || g.CoverageInfeasible {
				d.Pass = false
			}
		}
	}
	return d
}

func testGroup(m Metrics, alpha float64) RiskGroup {
	n, x := m.FirstServed, m.FirstWrong
	g := RiskGroup{Total: m.Total, Eligible: m.Eligible, Served: m.Served, Wrong: m.Wrong, ConditionalError: m.ConditionalError,
		FirstServed: n, FirstWrong: x, Alpha: alpha, KnownError: m.Wrong > 0,
		CoverageShortfall: m.Total == 0 || 5*m.Served < m.Total, CoverageInfeasible: 5*m.Eligible < m.Total,
		NoSupport: n == 0, InsufficientSupport: n < needed(alpha)}
	if m.Total > 0 {
		coverage := float64(m.Served) / float64(m.Total)
		g.Coverage = &coverage
	}
	if n == 0 {
		return g
	}
	p := binomialCDF(x, n, .01)
	upper := riskUpper(x, n, alpha)
	g.PValue, g.Upper = &p, &upper
	g.RejectUnsafe = p <= alpha
	return g
}

// Sum masses in log space to avoid losing the initial term near p=1.
func binomialCDF(x, n int, p float64) float64 {
	if x == n || p == 0 {
		return 1
	}
	if p == 1 {
		return 0
	}
	q := math.Log1p(-p)
	logMass := float64(n) * q
	sum := math.Exp(logMass)
	for k := 1; k <= x; k++ {
		logMass += math.Log(float64(n-k+1)/float64(k)) + math.Log(p) - q
		sum += math.Exp(logMass)
	}
	return min(sum, 1)
}

// Exact one-sided Clopper-Pearson endpoint for n > 0.
func riskUpper(x, n int, alpha float64) float64 {
	if x == n {
		return 1
	}
	if x == 0 {
		return -math.Expm1(math.Log(alpha) / float64(n))
	}
	lo, hi := 0., 1.
	for range 60 {
		mid := (lo + hi) / 2
		if binomialCDF(x, n, mid) > alpha {
			lo = mid
		} else {
			hi = mid
		}
	}
	return hi
}
