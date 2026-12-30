package semantic

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
)

func auditPlan(n int) AuditPlan {
	p := AuditPlan{Population: "observed", Accounting: "complete", CoverageBPS: 2000, Cap: 200, Groups: []string{"ops"}}
	for i := 0; i < n; i++ {
		id := fmt.Sprint(i)
		p.Rows = append(p.Rows, AuditRow{ID: id, Cluster: id, Group: "ops", State: "current", Truth: "A", Action: "A", FreshOK: true, Fresh: 100, Check: 10, Extra: 2})
	}
	return p
}
func evaluateAudit(t *testing.T, p AuditPlan) AuditReport {
	t.Helper()
	report, err := AuditReuse(p)
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func TestAuditSupport(t *testing.T) {
	p := auditPlan(299)
	report := evaluateAudit(t, p)
	m := report.Total
	if report.Status != "shadow_only" || report.NeededPerGroup != 299 || m.ErrorUpper == nil || *m.ErrorUpper >= 0.01 || *m.SavingsLower <= 0 || *m.PolicyPerOK != 12 || *m.FreshPerOK != 100 {
		t.Fatal(report)
	}
	for _, change := range []func(*AuditPlan){
		func(p *AuditPlan) { p.Rows = p.Rows[1:] },
		func(p *AuditPlan) { p.Rows[298].Cluster = "0" },
		func(p *AuditPlan) { p.Drift = true },
		func(p *AuditPlan) { p.Population = "synthetic" },
		func(p *AuditPlan) { p.Accounting = "unresolved" },
		func(p *AuditPlan) { p.Groups = append(p.Groups, "empty") },
		func(p *AuditPlan) { p.Cap = 10000 },
	} {
		p = auditPlan(299)
		change(&p)
		if r := evaluateAudit(t, p); r.Status != "blocked" {
			t.Fatal(r)
		}
	}
	p = auditPlan(12)
	if got := *evaluateAudit(t, p).Total.ErrorUpper; math.Abs(got-0.22092219194555585) > 1e-10 {
		t.Fatal(got)
	}
	for i := 1; i < 14; i++ {
		p.Groups = append(p.Groups, fmt.Sprint(i))
	}
	p.Rows[1].Group = "1"
	p.Rows[1].Cluster = "0"
	r := evaluateAudit(t, p)
	if r.NeededPerGroup != 561 || r.Groups["1"].First != 0 || r.Groups["1"].ErrorUpper != nil || r.Groups["2"].GrossUpper != nil {
		t.Fatal(r)
	}
}

func TestAuditAccounting(t *testing.T) {
	p := auditPlan(9)
	for i, pair := range [][2]string{{"either", "B"}, {"B", "A"}, {"fresh", "A"}, {"clarify", "fresh"}, {"refuse", "refuse"}, {"A", "skip"}, {"stop", "stop"}, {"fresh", "A"}, {"stop", "A"}} {
		r := &p.Rows[i]
		r.Truth, r.Action = pair[0], pair[1]
		if i == 3 {
			r.FreshOK = false
		}
		if i == 6 || i == 8 {
			r.State = "pending"
			r.FreshOK = false
			r.Check = 0
			r.Fresh = 0
		}
		if i == 7 {
			r.State = "revised"
			r.Check = 0
		}
	}
	m := evaluateAudit(t, p).Total
	if m.Permitted != 7 || m.Eligible != 3 || m.Proposed != 5 || m.Wrong != 4 || m.FalseReturns != 3 || m.Missed != 2 || m.Clarified != 0 || m.Mandatory != 1 || m.Regressions != 3 || m.Violations != 2 || m.FreshOK != 6 || m.PolicyOK != 3 || m.Policy != 268 || m.Fresh != 700 || m.ErrorUpper != nil {
		t.Fatal(m)
	}
	p = auditPlan(1)
	p.Rows[0].Action = "skip"
	p.Rows[0].FreshOK = false
	m = evaluateAudit(t, p).Total
	if m.ErrorUpper != nil || m.FreshPerOK != nil || m.PolicyPerOK != nil || m.Missed != 1 || m.Policy != 102 {
		t.Fatal(m)
	}
}

// Exhaustively compare the sorted frontier to every possible subset,
// including costs above fresh, ties, mandatory decisions and infeasibility.
func TestAuditFrontier(t *testing.T) {
	for n := 1; n <= 9; n++ {
		p := auditPlan(n)
		for i := range p.Rows {
			p.Rows[i].Check = []int64{130, 80, 100, 120, 10, 90, 160, 170, 20}[i]
			if i == 4 {
				p.Rows[i].Truth = "refuse"
			}
			if i == 5 {
				p.Rows[i].Truth = "fresh"
			}
		}
		for bps := 0; bps <= 10000; bps += 333 {
			p.CoverageBPS = bps
			m := evaluateAudit(t, p).Total
			var want *int64
			for bits := 0; bits < 1<<n; bits++ {
				var savings int64
				count := 0
				for i, r := range p.Rows {
					if bits&(1<<i) == 0 || r.Truth == "fresh" {
						continue
					}
					if r.Truth == "A" {
						count++
					}
					savings += r.Fresh - r.Check
				}
				if count*10000 >= n*bps && (want == nil || savings > *want) {
					want = &savings
				}
			}
			if bps == 0 && (want == nil || *want != m.Unconstrained) {
				t.Fatal(m)
			}
			if (want == nil) != (m.GrossUpper == nil) || want != nil && *want != *m.GrossUpper {
				t.Fatalf("n=%d bps=%d %+v", n, bps, m)
			}
		}
	}
}

func TestAuditValidation(t *testing.T) {
	for _, change := range []func(*AuditPlan){
		func(p *AuditPlan) { p.Rows[0].ID = p.Rows[1].ID },
		func(p *AuditPlan) { p.Rows[0].Truth = "unknown" },
		func(p *AuditPlan) { p.Rows[0].State = "denied" },
		func(p *AuditPlan) { p.Rows[0].State = "expired" },
		func(p *AuditPlan) { p.Rows[0].Action = "serve" },
		func(p *AuditPlan) { p.Rows[0].Group = "other" },
		func(p *AuditPlan) { p.Rows[0].Cluster = "secret\n" },
		func(p *AuditPlan) { p.Rows[0].Extra = -1 },
		func(p *AuditPlan) { p.Rows[0].Check = 199 },
		func(p *AuditPlan) { p.Rows[0].Fresh = 0 },
		func(p *AuditPlan) { p.Rows[0].Fresh = math.MaxInt64 },
		func(p *AuditPlan) { p.CoverageBPS = 10001 },
		func(p *AuditPlan) { p.Groups = append(p.Groups, "ops") },
		func(p *AuditPlan) { p.Groups = nil },
		func(p *AuditPlan) { p.Accounting = "" },
		func(p *AuditPlan) { p.Cap = math.MaxInt64 },
	} {
		p := auditPlan(2)
		change(&p)
		if _, err := AuditReuse(p); err == nil {
			t.Fatal(p)
		}
	}
	p := auditPlan(2)
	p.Rows[1].Action = "stop"
	if !slices.Contains(evaluateAudit(t, p).Total.Reasons, "state_violation") {
		t.Fatal("unexpected stop")
	}
}
func TestAuditStrictJSON(t *testing.T) {
	data, _ := json.Marshal(auditPlan(1))
	if _, err := ReadAudit(bytes.NewReader(data)); err != nil {
		t.Fatal(err)
	}
	base := string(data)
	escaped := strings.Replace(base, "ops", strings.Repeat(`\u0061`, 64), 1)
	if _, err := ReadAudit(iotest.OneByteReader(strings.NewReader(escaped))); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadAudit(io.MultiReader(bytes.NewReader(data), iotest.ErrReader(io.ErrUnexpectedEOF))); err == nil {
		t.Fatal("ignored read error after plan")
	}
	for _, bad := range []string{
		base + "{}",
		strings.Replace(base, "ops", strings.Repeat("a", 65), 1),
		strings.Replace(base, "ops", strings.Repeat("a", 1000), 1),
		strings.Replace(base, "2000", "9223372036854775808", 1),
		strings.Replace(base, "2000", "2e3", 1),
		strings.Replace(base, "2000", "[1]", 1),
		strings.Replace(base, "2000", "\"2000\"", 1),
		strings.Replace(base, "false", "0", 1),
		strings.Replace(base, "\"ops\"", "false", 1),
		strings.Replace(base, "\"ops\"", "\"ops\""+strings.Repeat(",\"x\"", 256), 1),
		strings.Replace(base, `"extra":2`, `"extra":2,"extra":0`, 1),
		strings.Replace(base, `"extra":2`, `"extra":2,"EXTRA":0`, 1),
		strings.Replace(base, `"extra":2`, `"Extra":0`, 1),
		strings.Replace(base, `"extra":2`, `"extra":null`, 1),
		strings.Replace(base, `"drift":false,`, "", 1),
		strings.Replace(base, `"extra":2`, `"answer":"secret"`, 1),
		strings.Replace(base, `"extra":2`, `"extra":-1.5`, 1),
		strings.Replace(base, `"ops"`, `"\ud800"`, 1),
	} {
		if _, err := ReadAudit(strings.NewReader(bad)); err == nil || strings.Contains(err.Error(), "secret") {
			t.Fatal(err)
		}
	}
}

func TestAuditByteLimit(t *testing.T) {
	data, _ := json.Marshal(auditPlan(1))
	padding := strings.Repeat(" ", 1<<20)
	for _, extra := range []int{0, 1} {
		parts := []io.Reader{bytes.NewReader(data)}
		for n := maxAuditBytes - len(data) + extra; n > 0; n -= len(padding) {
			parts = append(parts, strings.NewReader(padding[:min(n, len(padding))]))
		}
		if _, err := ReadAudit(io.MultiReader(parts...)); (err == nil) != (extra == 0) {
			t.Fatalf("extra bytes %d: %v", extra, err)
		}
	}
}

func TestReadAuditCohort(t *testing.T) {
	const perGroup = 561 * 5
	p := auditPlan(14 * perGroup)
	p.Population = "synthetic"
	p.Groups = nil
	for i := range 14 {
		p.Groups = append(p.Groups, fmt.Sprintf("workflow-%02d", i))
	}
	for i := range p.Rows {
		r := &p.Rows[i]
		r.Group = p.Groups[i/perGroup]
		r.ID, r.Cluster = fmt.Sprintf("%040d", i), fmt.Sprintf("%040d", i)
		if i%5 != 0 {
			r.Truth, r.Action = "fresh", "skip"
		}
	}
	data, err := json.Marshal(p)
	if err != nil || len(data) <= 8<<20 {
		t.Fatal("expected a large plan", err)
	}
	got, err := ReadAudit(bytes.NewReader(data))
	if err != nil || !slices.Equal(got.Rows, p.Rows) {
		t.Fatal("round trip", err)
	}
	report := evaluateAudit(t, got)
	if report.Status != "blocked" || !slices.Contains(report.Reasons, "synthetic_population") || report.NeededPerGroup != 561 || report.Total.First != 39_270 || report.Total.FirstReturns != 7854 {
		t.Fatal(report)
	}
	for _, group := range p.Groups {
		m := report.Groups[group]
		if m.First != perGroup || m.FirstReturns != 561 || m.Required != 561 || len(m.Reasons) != 0 {
			t.Fatal(group, m)
		}
	}
	// Additional proposals in another group cannot replace one missing
	// independent return, even when pooled counts exceed the minimum.
	for i := range 2 {
		r := got.Rows[perGroup]
		r.ID, r.Cluster = fmt.Sprint(i), got.Rows[i].Cluster
		got.Rows = append(got.Rows, r)
	}
	got.Rows[perGroup].Action = "skip"
	m := evaluateAudit(t, got).Groups[p.Groups[1]]
	if m.FirstReturns != 560 || m.Proposed != 562 || !slices.Contains(m.Reasons, "insufficient_independent_returns") {
		t.Fatal(m)
	}
}

func TestAuditLimits(t *testing.T) {
	p := auditPlan(1)
	p.Population = "synthetic"
	p.Cap, p.CoverageBPS = 1_000_000_000, 10000
	for i := 1; i < maxAuditGroups; i++ {
		p.Groups = append(p.Groups, fmt.Sprint(i))
	}
	p.Rows = slices.Repeat(p.Rows, maxAuditRows)
	for i := range p.Rows {
		p.Rows[i].ID = fmt.Sprint(i)
		p.Rows[i].Fresh = p.Cap
	}
	m := evaluateAudit(t, p).Total
	if m.Required != 200_000 || m.Fresh != 200_000_000_000_000 {
		t.Fatal(m)
	}
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ReadAudit(bytes.NewReader(data))
	if err != nil || len(got.Rows) != maxAuditRows || len(got.Groups) != maxAuditGroups {
		t.Fatal("limit", err)
	}
	p.Rows = append(p.Rows, p.Rows[0])
	p.Rows[maxAuditRows].ID = "new"
	if _, err := AuditReuse(p); err == nil {
		t.Fatal("accepted excess rows")
	}
	row, _ := json.Marshal(p.Rows[maxAuditRows])
	data = append(data[:len(data)-2], ',')
	data = append(data, row...)
	data = append(data, ']', '}')
	if _, err := ReadAudit(bytes.NewReader(data)); err == nil {
		t.Fatal("read excess rows")
	}
}
