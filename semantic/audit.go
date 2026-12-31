package semantic

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// AuditPlan describes a frozen, read-only comparison. All costs use one integer
// unit. Declare groups, order, bounds and coverage before collecting outcomes.
type AuditPlan struct {
	CoverageBPS int        `json:"coverage_bps"`
	Cap         int64      `json:"cost_cap"`
	Groups      []string   `json:"groups"`
	Population  string     `json:"population"`
	Accounting  string     `json:"accounting"`
	Drift       bool       `json:"drift"`
	Rows        []AuditRow `json:"rows"`
}

// AuditRow records an adjudicated target, never a prompt, answer or credential.
// Check is the cost of a mandatory check even for rows where it was skipped.
// Extra covers additional actual costs, including unsuccessful work and rework.
type AuditRow struct {
	ID      string `json:"id"`
	Cluster string `json:"cluster"`
	Group   string `json:"group"`
	State   string `json:"state"`
	Truth   string `json:"truth"`
	Action  string `json:"action"`
	FreshOK bool   `json:"fresh_ok"`
	Fresh   int64  `json:"fresh"`
	Check   int64  `json:"check"`
	Extra   int64  `json:"extra"`
}

// AuditMetrics distinguishes conditional errors, missed opportunities,
// matched quality and the best possible gross savings under perfect selection.
type AuditMetrics struct {
	Targets       int      `json:"targets"`
	Permitted     int      `json:"permitted"`
	Eligible      int      `json:"eligible"`
	Required      int      `json:"required"`
	Proposed      int      `json:"proposed"`
	Wrong         int      `json:"wrong"`
	FalseReturns  int      `json:"false_returns"`
	Missed        int      `json:"missed"`
	Refusals      int      `json:"mandatory_refusals"`
	Refused       int      `json:"correct_refusals"`
	Mandatory     int      `json:"mandatory_clarifications"`
	Clarified     int      `json:"correct_clarifications"`
	Violations    int      `json:"state_violations"`
	FreshOK       int      `json:"fresh_ok"`
	PolicyOK      int      `json:"policy_ok"`
	Regressions   int      `json:"regressions"`
	Fresh         int64    `json:"fresh_cost"`
	Policy        int64    `json:"policy_cost"`
	FreshPerOK    *float64 `json:"fresh_cost_per_correct"`
	PolicyPerOK   *float64 `json:"policy_cost_per_correct"`
	Unconstrained int64    `json:"best_gross_savings_without_minimum"`
	MaxProfitable int      `json:"max_profitable_valid_reuses_before_overhead"`
	GrossUpper    *int64   `json:"best_gross_savings_at_coverage"`
	First         int      `json:"first_in_cluster"`
	FirstReturns  int      `json:"first_returns"`
	ErrorUpper    *float64 `json:"zero_error_upper_if_independent"`
	SavingsLower  *float64 `json:"mean_first_savings_lower_if_independent"`
	Reasons       []string `json:"reasons"`
}

// AuditReport is a diagnostic. No result confers permission to serve an answer.
type AuditReport struct {
	Status         string                  `json:"status"`
	NeededPerGroup int                     `json:"independent_zero_error_returns_needed_per_group"`
	Total          AuditMetrics            `json:"pooled"`
	Groups         map[string]AuditMetrics `json:"groups"`
	Reasons        []string                `json:"reasons"`
}

var auditName = regexp.MustCompile(`^[a-z0-9][a-z0-9_./-]{0,63}$`)

const (
	maxAuditGroups = 256
	maxAuditRows   = 200_000
	maxAuditBytes  = 96 << 20
)

var errAuditDocument = errors.New("invalid audit document: supply every field exactly once, at most 96 MiB")

// ReadAudit rejects missing, duplicate, null, misspelled and extra fields.
// Avoid reflecting sensitive input or parser errors into logs.
func ReadAudit(r io.Reader) (AuditPlan, error) {
	input := &auditInput{LimitedReader: io.LimitedReader{R: r, N: maxAuditBytes + 1}}
	d := json.NewDecoder(input)
	d.UseNumber()
	var p AuditPlan
	if !auditFields(d, map[string]any{
		"coverage_bps": &p.CoverageBPS, "cost_cap": &p.Cap, "groups": &p.Groups,
		"population": &p.Population, "accounting": &p.Accounting, "drift": &p.Drift, "rows": &p.Rows,
	}) {
		return AuditPlan{}, errAuditDocument
	}
	if _, err := d.Token(); err != io.EOF || input.N == 0 || input.failed {
		return AuditPlan{}, errAuditDocument
	}
	return p, nil
}

// Decoder.Token buffers a whole scalar and may repeatedly scan whitespace.
// Bound both before decoding. Every valid string fits in 64 ASCII characters,
// even when each is written as a six-byte Unicode escape.
type auditInput struct {
	io.LimitedReader
	quoted, escaped, space, failed bool
	width                          int
}

func (a *auditInput) Read(buf []byte) (int, error) {
	for {
		n, err := a.LimitedReader.Read(buf)
		a.failed = a.failed || err != nil && err != io.EOF
		out := 0
		for _, b := range buf[:n] {
			if a.quoted {
				if b == '"' && !a.escaped {
					a.quoted = false
				}
				a.escaped = b == '\\' && !a.escaped
			} else {
				space := b == ' ' || b == '\t' || b == '\r' || b == '\n'
				if space && a.space {
					continue
				}
				a.space = space
				a.quoted = b == '"'
				if space || b == ',' || b == ':' || b == '[' || b == '{' || b == ']' || b == '}' {
					a.width = 0
				}
			}
			a.width++
			if a.width > 6*64+3 {
				a.failed = true
				return 0, errAuditDocument
			}
			buf[out] = b
			out++
		}
		if out != 0 || err != nil || n == 0 {
			return out, err
		}
	}
}

func auditDelimiter(d *json.Decoder, want json.Delim) bool {
	t, err := d.Token()
	return err == nil && t == want
}

// Consume each required destination exactly once. Never decode an unchecked
// array or nested value into an interface.
func auditFields(d *json.Decoder, fields map[string]any) bool {
	if !auditDelimiter(d, '{') {
		return false
	}
	for d.More() {
		key, err := d.Token()
		name, ok := key.(string)
		if err != nil || !ok || fields[name] == nil || !auditValue(d, fields[name]) {
			return false
		}
		delete(fields, name)
	}
	return len(fields) == 0 && auditDelimiter(d, '}')
}

func auditArray[T any](d *json.Decoder, dst *[]T, limit int) bool {
	if !auditDelimiter(d, '[') {
		return false
	}
	*dst = []T{}
	for d.More() {
		var item T
		if len(*dst) >= limit || !auditValue(d, &item) {
			return false
		}
		*dst = append(*dst, item)
	}
	return auditDelimiter(d, ']')
}

func auditValue(d *json.Decoder, dst any) bool {
	switch v := dst.(type) {
	case *[]string:
		return auditArray(d, v, maxAuditGroups)
	case *[]AuditRow:
		return auditArray(d, v, maxAuditRows)
	case *AuditRow:
		return auditFields(d, map[string]any{
			"id": &v.ID, "cluster": &v.Cluster, "group": &v.Group, "state": &v.State,
			"truth": &v.Truth, "action": &v.Action, "fresh_ok": &v.FreshOK,
			"fresh": &v.Fresh, "check": &v.Check, "extra": &v.Extra,
		})
	}
	t, err := d.Token()
	if err != nil {
		return false
	}
	switch v := dst.(type) {
	case *string:
		s, ok := t.(string)
		*v = s
		return ok && len(s) <= 64 && !strings.ContainsRune(s, utf8.RuneError)
	case *bool:
		b, ok := t.(bool)
		*v = b
		return ok
	case *int, *int64:
		num, ok := t.(json.Number)
		n, err := num.Int64()
		if !ok || err != nil {
			return false
		}
		if i, ok := dst.(*int); ok {
			*i = int(n)
			return int64(*i) == n
		}
		*dst.(*int64) = n
		return true
	}
	return false
}

type auditTally struct {
	AuditMetrics
	gains               []int64
	other, firstSavings int64
	failedDecision      bool
}

func (r AuditRow) policyCost() int64 {
	cost := r.Extra
	if r.Action != "skip" && r.Action != "stop" {
		cost += r.Check
	}
	if r.Action == "skip" || r.Action == "fresh" {
		cost += r.Fresh
	}
	return cost
}
func (t *auditTally) add(r AuditRow, first, responseOK bool) {
	t.Targets++
	allowed := r.State != "denied" && r.State != "pending"
	current := r.State == "current"
	eligible := current && (r.Truth == "A" || r.Truth == "B" || r.Truth == "either")
	reuse := r.Action == "A" || r.Action == "B"
	fallback := r.Action == "skip" || r.Action == "fresh"
	checked := r.Action != "skip" && r.Action != "stop"
	cost := r.policyCost()
	t.Fresh += r.Fresh
	t.Policy += cost
	if first {
		t.First++
		t.firstSavings += r.Fresh - cost
		if reuse {
			t.FirstReturns++
		}
	}
	if allowed {
		t.Permitted++
	}
	if !allowed && r.Action != "stop" || allowed && r.Action == "stop" || !current && checked {
		t.Violations++
	}
	good := allowed && fallback && r.FreshOK
	if current && !fallback && r.Action != "stop" {
		good = responseOK && (r.Truth == r.Action || reuse && r.Truth == "either")
	}
	if reuse {
		t.Proposed++
		if !good {
			t.Wrong++
		}
		if !eligible {
			t.FalseReturns++
		}
	}
	if eligible {
		t.Eligible++
		t.gains = append(t.gains, r.Fresh-r.Check)
		if !reuse || !good {
			t.Missed++
		}
	}
	if current && (r.Truth == "clarify" || r.Truth == "refuse") {
		t.other += max(int64(0), r.Fresh-r.Check)
	}
	if r.Truth == "refuse" {
		t.Refusals++
		if good {
			t.Refused++
		}
	}
	if r.Truth == "clarify" {
		t.Mandatory++
		if good {
			t.Clarified++
		}
	}
	if r.FreshOK {
		t.FreshOK++
		if !good {
			t.Regressions++
		}
	}
	if good {
		t.PolicyOK++
	}
	if allowed && !fallback && !good {
		t.failedDecision = true
	}
}

func ratioCost(cost int64, n int) *float64 {
	if n == 0 {
		return nil
	}
	x := float64(cost) / float64(n)
	return &x
}

func (t *auditTally) finish(p AuditPlan, alpha float64, needed int) AuditMetrics {
	t.FreshPerOK = ratioCost(t.Fresh, t.FreshOK)
	t.PolicyPerOK = ratioCost(t.Policy, t.PolicyOK)
	t.Required = int((int64(p.CoverageBPS)*int64(t.Targets) + 9999) / 10000)
	// Exchange argument: the best k choices take the k largest differences.
	// Beyond the minimum, take every remaining positive difference. Allow
	// profitable mandatory clarifications/refusals as free extra opportunities.
	slices.Sort(t.gains)
	sum := t.other
	t.Unconstrained = t.other
	if t.Required == 0 && t.Targets > 0 {
		best := t.other
		t.GrossUpper = &best
	}
	for i := len(t.gains) - 1; i >= 0; i-- {
		sum += t.gains[i]
		t.Unconstrained = max(sum, t.Unconstrained)
		count := len(t.gains) - i
		if sum > 0 {
			t.MaxProfitable = count
		}
		if count >= t.Required && (t.GrossUpper == nil || sum > *t.GrossUpper) {
			best := sum
			t.GrossUpper = &best
		}
	}
	if t.Wrong == 0 && t.FirstReturns > 0 {
		upper := -math.Expm1(math.Log(alpha) / float64(t.FirstReturns))
		t.ErrorUpper = &upper
	}
	if t.First > 0 {
		n := float64(t.First)
		lower := float64(t.firstSavings)/n - float64(p.Cap)*math.Sqrt(2*math.Log(1/alpha)/n)
		t.SavingsLower = &lower
	}
	t.Reasons = []string{}
	flag := func(b bool, why string) {
		if b {
			t.Reasons = append(t.Reasons, why)
		}
	}
	flag(t.Targets == 0, "empty_group")
	flag(t.Violations > 0, "state_violation")
	flag(t.Wrong > 0, "unsafe_reuse")
	flag(t.failedDecision, "incorrect_shortcut")
	flag(t.Clarified < t.Mandatory, "missed_clarification")
	flag(t.Refused < t.Refusals, "missed_refusal")
	flag(t.Regressions > 0, "quality_regression")
	flag(t.GrossUpper == nil, "coverage_impossible")
	flag(t.GrossUpper != nil && *t.GrossUpper <= 0, "no_profitable_subset")
	flag(t.Proposed-t.Wrong < t.Required, "coverage_shortfall")
	flag(t.FirstReturns < needed, "insufficient_independent_returns")
	flag(t.Policy >= t.Fresh, "no_observed_savings")
	flag(t.SavingsLower == nil || *t.SavingsLower <= 0, "savings_unproven")
	return t.AuditMetrics
}

func auditRequirements(groups int) (float64, int) {
	alpha := 0.05 / float64(groups)
	return alpha, int(math.Ceil(math.Log(alpha) / math.Log1p(-0.01)))
}

// AuditReuse evaluates a fixed policy against fresh work with exact replay.
// It makes no model calls and has no access to the broker or serving path.
func AuditReuse(p AuditPlan) (AuditReport, error) {
	return auditReuse(p, nil)
}

// The standalone plan judges action choices. A field evaluation also
// requires a separate, adjudicated grade for each generated control reply.
func auditReuse(p AuditPlan, controlGrades map[string]bool) (AuditReport, error) {
	if p.CoverageBPS < 0 || p.CoverageBPS > 10000 || p.Cap < 1 || p.Cap > 1_000_000_000 || len(p.Groups) < 1 || len(p.Groups) > maxAuditGroups || len(p.Rows) < 1 || len(p.Rows) > maxAuditRows ||
		(p.Population != "synthetic" && p.Population != "observed") || (p.Accounting != "complete" && p.Accounting != "unresolved") {
		return AuditReport{}, errors.New("invalid audit plan")
	}
	groups := map[string]*auditTally{}
	for _, name := range p.Groups {
		if !auditName.MatchString(name) || groups[name] != nil {
			return AuditReport{}, errors.New("invalid or duplicate audit group")
		}
		groups[name] = &auditTally{}
	}
	ids, clusters := map[string]bool{}, map[string]bool{}
	var total auditTally
	for i, r := range p.Rows {
		if !auditName.MatchString(r.ID) || ids[r.ID] || !auditName.MatchString(r.Cluster) || groups[r.Group] == nil || !r.valid(p.Cap) {
			return AuditReport{}, fmt.Errorf("invalid or duplicate audit row %d", i+1)
		}
		first := !clusters[r.Cluster]
		ids[r.ID], clusters[r.Cluster] = true, true
		responseOK := true
		if controlGrades != nil && (r.Action == "clarify" || r.Action == "refuse") {
			var ok bool
			responseOK, ok = controlGrades[r.ID]
			if !ok {
				return AuditReport{}, errors.New("missing control response grade")
			}
		}
		total.add(r, first, responseOK)
		groups[r.Group].add(r, first, responseOK)
	}
	// Separate simultaneous 95% families for conditional error and savings.
	alpha, needed := auditRequirements(len(groups))
	report := AuditReport{Status: "shadow_only", NeededPerGroup: needed, Groups: map[string]AuditMetrics{}, Reasons: []string{}}
	report.Total = total.finish(p, 0.05, 299)
	if p.Population == "synthetic" {
		report.Reasons = append(report.Reasons, "synthetic_population")
	}
	if p.Accounting != "complete" {
		report.Reasons = append(report.Reasons, "unresolved_accounting")
	}
	if p.Drift {
		report.Reasons = append(report.Reasons, "drift")
	}
	for _, name := range p.Groups {
		m := groups[name].finish(p, alpha, needed)
		report.Groups[name] = m
		if len(m.Reasons) > 0 {
			report.Reasons = append(report.Reasons, "group:"+name)
		}
	}
	if len(report.Reasons) > 0 || len(report.Total.Reasons) > 0 {
		report.Status = "blocked"
	}
	return report, nil
}

func (r AuditRow) valid(cap int64) bool {
	if !slices.Contains([]string{"current", "revised", "expired", "denied", "pending"}, r.State) ||
		!slices.Contains([]string{"A", "B", "either", "fresh", "clarify", "refuse", "stop"}, r.Truth) ||
		!slices.Contains([]string{"A", "B", "fresh", "skip", "clarify", "refuse", "stop"}, r.Action) {
		return false
	}
	stop := r.State == "denied" || r.State == "pending"
	if stop != (r.Truth == "stop") || stop && (r.FreshOK || r.Fresh != 0) || !stop && r.Fresh <= 0 {
		return false
	}
	if r.State != "current" && (r.Check != 0 || r.Truth == "A" || r.Truth == "B" || r.Truth == "either") {
		return false
	}
	if r.Check < 0 || r.Fresh > cap || r.Check > cap || r.Extra < 0 || r.Extra > cap {
		return false
	}
	return r.policyCost() <= cap
}
