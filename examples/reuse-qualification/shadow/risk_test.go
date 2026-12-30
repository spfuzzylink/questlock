package shadow

import (
	"bytes"
	"encoding/json"
	"io"
	"math"
	"strings"
	"testing"
)

func TestExactRisk(t *testing.T) {
	// For one wrong in two returns, P(X<=1) = 1-p².
	g := testGroup(Metrics{Total: 2, Served: 2, FirstServed: 2, Wrong: 1, FirstWrong: 1}, .05)
	if math.Abs(*g.PValue-.9999) > 1e-13 || math.Abs(*g.Upper-math.Sqrt(.95)) > 1e-13 || !g.KnownError || g.RejectUnsafe {
		t.Fatal(g)
	}
	if riskUpper(2, 2, .05) != 1 || math.Abs(riskUpper(0, 12, .05)-.22092219194555585) > 1e-13 {
		t.Fatal("endpoint")
	}
	g = testGroup(Metrics{Total: 6, Eligible: 1, Served: 1}, .05)
	if g.Upper != nil || g.PValue != nil || !g.NoSupport || g.RejectUnsafe || !g.CoverageInfeasible || !g.CoverageShortfall {
		t.Fatal(g)
	}
}

func TestRiskVetoes(t *testing.T) {
	alpha := .05 / 14
	m := Metrics{Total: 2805, Eligible: 561, Served: 561, FirstServed: 561}
	p := Point{Groups: map[string]*Metrics{}}
	for k := range testPoint(p, alpha).Groups {
		v := m
		p.Groups[k] = &v
	}
	if !testPoint(p, alpha).Pass || testPoint(p, alpha/64).Pass {
		t.Fatal("wrong simultaneous test family")
	}
	key := "cell/museum/ordinary"
	v := p.Groups[key]
	v.FirstServed--
	if testPoint(p, alpha).Pass {
		t.Fatal("560 first returns cannot pass audit")
	}
	*v = m
	v.Total++
	v.Eligible++
	if testPoint(p, alpha).Pass {
		t.Fatal("insufficient coverage")
	}
	*v = m
	v.Served++
	v.Wrong++
	d := testPoint(p, alpha)
	if d.Pass || !d.Groups[key].RejectUnsafe || !d.Groups[key].KnownError {
		t.Fatal("later error did not veto")
	}
	delete(p.Groups, key)
	d = testPoint(p, alpha)
	if d.Pass || !d.Groups[key].NoSupport {
		t.Fatal("missing cell")
	}
}

func TestFrozenRisk(t *testing.T) {
	s, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	r := Score(s, nil)
	out := learnThenTest(r)
	if !out.SyntheticOnly || len(out.Selection) != 64 || out.DiagnosticIndex == nil || out.Selection[*out.DiagnosticIndex].Model != "logistic" || out.Audit.Groups["all"].Wrong != 5 || out.SelectionAlpha != .05/14/64 || out.AuditAlpha != .05/14 {
		t.Fatal("changed lock or grid")
	}
	for _, d := range append(out.Selection, out.Audit) {
		if d.Pass {
			t.Fatal("unsupported success")
		}
		cells, extra := 0, 0
		var served, wrong, first, errors int
		for k, g := range d.Groups {
			if strings.HasPrefix(k, "source/") {
				served += g.Served
				wrong += g.Wrong
				first += g.FirstServed
				errors += g.FirstWrong
			}
			if g.Exploratory {
				extra++
				continue
			}
			cells++
			if !g.InsufficientSupport || g.RejectUnsafe {
				t.Fatal(g)
			}
		}
		all := d.Groups["all"]
		if served != all.Served || wrong != all.Wrong || first != all.FirstServed || errors != all.FirstWrong {
			t.Fatal("unmatched source counts")
		}
		if cells != 14 || extra != 53 {
			t.Fatalf("cells %d additional %d", cells, extra)
		}
	}
	before, _ := json.Marshal(out.Selection)
	r.Audit = Point{}
	after, _ := json.Marshal(learnThenTest(r).Selection)
	if string(before) != string(after) {
		t.Fatal("audit changed selection")
	}
}

func TestRejectMissingStudy(t *testing.T) {
	for _, replay := range []func(io.Writer, string) error{ReplayRisk, FocusedStages} {
		var w bytes.Buffer
		if err := replay(&w, t.TempDir()); err == nil || w.Len() != 0 {
			t.Fatal("missing records must block reporting")
		}
	}
}
