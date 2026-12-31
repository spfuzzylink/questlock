package semantic

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// FieldStudy joins a sealed, ordered cohort with separately collected reviews.
// It holds only redacted metadata and has no serving or publication path.
type FieldStudy struct {
	plan       AuditPlan
	seal       string
	candidates map[string]string // sealed case ID to the second blind output ID
}

const (
	fieldHeader    = "study,policy_sha256,population,expected,cap_ms,id,cluster,group,state,packet_sha256,action,fresh_ms,check_ms,extra_ms,accounting,drift"
	reviewHeader   = "id,receipt,reviewer,truth,fresh_ok,sources_ok"
	feedbackHeader = "id,receipt,operator,fresh_result,fresh_human_ms,action,candidate_result,candidate_human_ms"
)

var fieldID = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,63}$`)
var fieldDigest = regexp.MustCompile(`^[0-9a-f]{64}$`)

func fieldGroups() []string {
	var groups []string
	for _, f := range strings.Fields("broker_lifecycle incident_handoff onboarding refund_arithmetic release_readiness support_faq museum") {
		groups = append(groups, f+"/ordinary", f+"/challenge")
	}
	return groups
}

// Deliberately narrow CSV dialect. Bound line size before splitting and
// never include a value, path, or the underlying I/O error in diagnostics.
func fieldRows(r io.Reader, header string, visit func([]string) bool) error {
	if r == nil {
		return errors.New("missing study input")
	}
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 1024), 1024)
	if !s.Scan() {
		return errors.New("invalid study header")
	}
	if header == fieldHeader && s.Text() == fieldHeader+",candidate_id" {
		header = s.Text()
	}
	if s.Text() != header {
		return errors.New("invalid study header")
	}
	width := 1 + strings.Count(header, ",")
	for n := 1; s.Scan(); n++ {
		f := strings.Split(s.Text(), ",")
		if n > maxAuditRows || len(f) != width || !visit(f) {
			return fmt.Errorf("invalid or mismatched study row %d", n)
		}
	}
	if s.Err() != nil {
		return errors.New("invalid study record or read error")
	}
	return nil
}

func fieldAmount(value string) int64 {
	v, err := strconv.ParseInt(value, 10, 64)
	if err != nil || v < 0 || v > 1_000_000_000 || strconv.FormatInt(v, 10) != value {
		return -1
	}
	return v
}

// ReadFieldStudy requires the complete predeclared cohort, including
// denied, pending and unsuccessful requests. Unknown costs cannot be zeroed.
func ReadFieldStudy(r io.Reader) (*FieldStudy, error) {
	p := AuditPlan{CoverageBPS: 2000, Groups: fieldGroups(), Accounting: "complete"}
	ids, packets := map[string]bool{}, map[string]bool{}
	var candidates map[string]string
	var spec string
	var expected int64
	h := sha256.New()
	err := fieldRows(r, fieldHeader, func(f []string) bool {
		if len(p.Rows) == 0 {
			if len(f) == 17 {
				candidates = make(map[string]string)
			}
			spec = strings.Join(f[:5], ",")
			p.Population, expected, p.Cap = f[2], fieldAmount(f[3]), fieldAmount(f[4])
			if !fieldID.MatchString(f[0]) || !fieldDigest.MatchString(f[1]) || (p.Population != "observed" && p.Population != "synthetic") || expected < 1 || expected > maxAuditRows || p.Cap < 1 {
				return false
			}
		}
		if strings.Join(f[:5], ",") != spec || !fieldID.MatchString(f[5]) || !fieldID.MatchString(f[6]) || !slices.Contains(p.Groups, f[7]) || !fieldDigest.MatchString(f[9]) || ids[f[5]] || packets[f[9]] {
			return false
		}
		row := AuditRow{ID: f[5], Cluster: f[6], Group: f[7], State: f[8], Truth: "fresh", Action: f[10], Fresh: fieldAmount(f[11]), Check: fieldAmount(f[12]), Extra: fieldAmount(f[13])}
		switch row.State {
		case "denied", "pending":
			row.Truth = "stop"
			if row.Action != "stop" {
				return false
			}
		case "expired", "revised":
			if row.Action != "skip" {
				return false
			}
		case "current":
			control := row.Action == "clarify" || row.Action == "refuse"
			if row.Check <= 0 || !(control && candidates != nil || slices.Contains([]string{"A", "B", "fresh", "skip"}, row.Action)) {
				return false
			}
		default:
			return false
		}
		if f[14] != "complete" && f[14] != "unresolved" || f[15] != "true" && f[15] != "false" {
			return false
		}
		if f[14] == "unresolved" {
			p.Accounting = "unresolved"
		}
		p.Drift = p.Drift || f[15] == "true"
		if !row.valid(p.Cap) {
			return false
		}
		ids[row.ID], packets[f[9]] = true, true
		if candidates != nil {
			id := f[16]
			if row.Action == "clarify" || row.Action == "refuse" {
				if id == "na" || !fieldID.MatchString(id) || ids[id] {
					return false
				}
				ids[id] = true
				candidates[row.ID] = id
			} else if id != "na" {
				return false
			}
			// Keep even the expanded queue within the form and CSV reader limits.
			if len(ids) > maxAuditRows {
				return false
			}
		}
		fmt.Fprintln(h, strings.Join(f, ","))
		p.Rows = append(p.Rows, row)
		return true
	})
	if err != nil {
		return nil, err
	}
	if expected == 0 || int64(len(p.Rows)) != expected {
		return nil, errors.New("incomplete study cohort")
	}
	return &FieldStudy{plan: p, seal: hex.EncodeToString(h.Sum(nil)), candidates: candidates}, nil
}

func (s *FieldStudy) receipt(id string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(s.seal+"/"+id)))
}

// WriteReviewQueue emits a private blind form. It withholds content,
// predictions, group labels, timings and all denied or pending items.
func (s *FieldStudy) WriteReviewQueue(w io.Writer) error { return s.form(w, nil, false) }

// WriteFeedbackTemplate is for the business operator only. The action is
// visible here, and must not be shared with independent labelers.
func (s *FieldStudy) WriteFeedbackTemplate(w io.Writer) error { return s.form(w, nil, true) }

func (s *FieldStudy) form(w io.Writer, only map[string]bool, business bool) error {
	if s == nil || s.seal == "" {
		return errors.New("empty study")
	}
	if s.reviewHalted() {
		return errors.New("review halted due to drift or unresolved accounting")
	}
	b := bufio.NewWriter(w)
	if business {
		fmt.Fprintln(b, feedbackHeader)
	} else {
		fmt.Fprintln(b, reviewHeader)
	}
	if business {
		for _, r := range s.plan.Rows {
			if r.Action != "stop" {
				fmt.Fprintf(b, "%s,%s,,,,%s,,\n", r.ID, s.receipt(r.ID), r.Action)
			}
		}
	} else {
		type ticket struct{ id, receipt string }
		var queue []ticket
		s.eachOutput(only, func(id, state string) { queue = append(queue, ticket{id, s.receipt(id)}) })
		// Preserve the original queue order for legacy cohorts. Never put
		// paired outputs next to one another by construction in a v2 queue.
		if s.candidates != nil {
			slices.SortFunc(queue, func(a, b ticket) int { return strings.Compare(a.receipt, b.receipt) })
		}
		for _, q := range queue {
			fmt.Fprintf(b, "%s,%s,,,,\n", q.id, q.receipt)
		}
	}
	return b.Flush()
}

func (s *FieldStudy) eachOutput(only map[string]bool, visit func(id, state string)) {
	for _, r := range s.plan.Rows {
		if r.Action == "stop" {
			continue
		}
		for _, id := range []string{r.ID, s.candidates[r.ID]} {
			if id != "" && (only == nil || only[id]) {
				visit(id, r.State)
			}
		}
	}
}

type fieldLabel struct {
	reviewer, truth, sources string
	ok                       bool
}
type fieldLabels map[string]fieldLabel

func (s *FieldStudy) labels(reader io.Reader, only map[string]bool) (fieldLabels, error) {
	labels := fieldLabels{}
	eligible := map[string]string{}
	s.eachOutput(only, func(id, state string) { eligible[id] = state })
	err := fieldRows(reader, reviewHeader, func(f []string) bool {
		id := f[0]
		state := eligible[id]
		if state == "" || s.receipt(id) != f[1] || !fieldID.MatchString(f[2]) || !slices.Contains([]string{"A", "B", "either", "fresh", "clarify", "refuse"}, f[3]) || f[4] != "true" && f[4] != "false" {
			return false
		}
		sources := f[5]
		if state == "current" {
			if !slices.Contains([]string{"YY", "YN", "NY", "NN"}, sources) {
				return false
			}
		} else if sources != "na" {
			return false
		}
		if (f[3] == "A" || f[3] == "either") && sources[0] != 'Y' || (f[3] == "B" || f[3] == "either") && sources[1] != 'Y' {
			return false
		}
		labels[id] = fieldLabel{f[2], f[3], sources, f[4] == "true"}
		delete(eligible, id)
		return true
	})
	if err != nil {
		return nil, err
	}
	if len(eligible) != 0 {
		return nil, errors.New("missing human judgments")
	}
	return labels, nil
}

func (s *FieldStudy) compare(first, second io.Reader) (fieldLabels, fieldLabels, map[string]bool, error) {
	if s == nil || s.seal == "" {
		return nil, nil, nil, errors.New("empty study")
	}
	a, err := s.labels(first, nil)
	if err != nil {
		return nil, nil, nil, err
	}
	b, err := s.labels(second, nil)
	if err != nil {
		return nil, nil, nil, err
	}
	firstIDs := map[string]bool{}
	for _, x := range a {
		firstIDs[x.reviewer] = true
	}
	diff := map[string]bool{}
	for id, x := range a {
		y := b[id]
		if firstIDs[y.reviewer] {
			return nil, nil, nil, errors.New("independent human reviewers required")
		}
		if x.truth != y.truth || x.ok != y.ok || x.sources != y.sources {
			diff[id] = true
		}
	}
	// A request and its sources have one truth even when the two
	// responses differ. Resolve the entire pair blind on any conflict.
	for id, other := range s.candidates {
		if diff[id] || diff[other] || !sameQuestionGrade(a[id], a[other]) {
			diff[id], diff[other] = true, true
		}
	}
	return a, b, diff, nil
}

func sameQuestionGrade(a, b fieldLabel) bool {
	return a.truth == b.truth && a.sources == b.sources
}

// WriteDisputes sends only disputed rows to a third blind reviewer.
func (s *FieldStudy) WriteDisputes(w io.Writer, first, second io.Reader) error {
	_, _, diff, err := s.compare(first, second)
	if err != nil {
		return err
	}
	return s.form(w, diff, false)
}

// FieldOutcomes counts unchanged acceptances separately from work a human
// corrected and then accepted. Cost includes the work on rejected outputs.
type FieldOutcomes struct {
	Accepted    int      `json:"accepted_unchanged"`
	Corrected   int      `json:"corrected_then_accepted"`
	Rejected    int      `json:"rejected"`
	HumanMS     int64    `json:"human_ms"`
	PerAccepted *float64 `json:"ms_per_accepted"`
}

// FieldReport contains no case IDs, reviewer identities or content.
// Business feedback and the independent judgments have different denominators.
type FieldReport struct {
	IncorrectSources int           `json:"incorrect_source_instances"`
	Seal             string        `json:"cohort_sha256"`
	Population       string        `json:"population"`
	Status           string        `json:"status"`
	Reasons          []string      `json:"reasons"`
	Disputes         int           `json:"adjudicated"`
	Fresh            FieldOutcomes `json:"fresh"`
	Policy           FieldOutcomes `json:"policy"`
	Audit            AuditReport   `json:"audit"`
}

func (o *FieldOutcomes) record(result string, ms int64) bool {
	// No inferred free reviews. Round a measured fraction of a ms up.
	if ms <= 0 {
		return false
	}
	switch result {
	case "accepted":
		o.Accepted++
	case "corrected":
		o.Corrected++
	case "rejected":
		o.Rejected++
	default:
		return false
	}
	o.HumanMS += ms
	return true
}

// Evaluate requires two independently completed forms and private business
// outcomes. Supply nil for tie only if the forms agree on all cases.
// Different IDs are necessary but cannot authenticate independent people.
func (s *FieldStudy) Evaluate(first, second, tie, feedback io.Reader) (FieldReport, error) {
	a, b, diff, err := s.compare(first, second)
	if err != nil {
		return FieldReport{}, err
	}
	var t fieldLabels
	if tie != nil || len(diff) > 0 {
		t, err = s.labels(tie, diff)
		if err != nil {
			return FieldReport{}, err
		}
	}
	reviewers := map[string]bool{}
	for id, x := range a {
		reviewers[x.reviewer] = true
		reviewers[b[id].reviewer] = true
	}
	for _, x := range t {
		if reviewers[x.reviewer] {
			return FieldReport{}, errors.New("independent adjudication required")
		}
	}
	for _, x := range t {
		reviewers[x.reviewer] = true
	}
	report := FieldReport{Seal: s.seal, Population: s.plan.Population, Disputes: len(diff), Reasons: []string{}}
	p := s.plan
	p.Rows = slices.Clone(p.Rows)
	candidateOK := make(map[string]bool, len(s.candidates))
	pending := make(map[string]*AuditRow, len(a))
	for i := range p.Rows {
		r := &p.Rows[i]
		if r.Action == "stop" {
			continue
		}
		grades := a
		if diff[r.ID] {
			grades = t
		}
		x := grades[r.ID]
		if other, ok := s.candidates[r.ID]; ok {
			y := grades[other]
			if !sameQuestionGrade(x, y) {
				return FieldReport{}, errors.New("inconsistent adjudicated question or source judgments")
			}
			candidateOK[r.ID] = y.ok
		}
		r.Truth, r.FreshOK = x.truth, x.ok
		report.IncorrectSources += strings.Count(x.sources, "N")
		pending[r.ID] = r
	}
	intervention := false
	err = fieldRows(feedback, feedbackHeader, func(f []string) bool {
		id, op := f[0], f[2]
		r := pending[id]
		if r == nil || f[1] != s.receipt(id) || !fieldID.MatchString(op) || reviewers[op] || f[5] != r.Action {
			return false
		}
		delete(pending, id)
		ms := fieldAmount(f[4])
		if !report.Fresh.record(f[3], ms) {
			return false
		}
		r.Fresh += ms
		if r.Action == "fresh" || r.Action == "skip" {
			return f[6] == "" && f[7] == "" && report.Policy.record(f[3], ms)
		}
		change := fieldAmount(f[7])
		r.Extra += change
		intervention = intervention || f[6] != "accepted"
		return report.Policy.record(f[6], change)
	})
	if err != nil {
		return FieldReport{}, err
	}
	if len(pending) != 0 {
		return FieldReport{}, errors.New("missing paired outcomes")
	}
	report.Audit, err = auditReuse(p, candidateOK)
	if err != nil {
		return FieldReport{}, err
	}
	report.Fresh.PerAccepted = ratioCost(report.Audit.Total.Fresh, report.Fresh.Accepted+report.Fresh.Corrected)
	report.Policy.PerAccepted = ratioCost(report.Audit.Total.Policy, report.Policy.Accepted+report.Policy.Corrected)
	if report.Audit.Status == "blocked" {
		report.Reasons = append(report.Reasons, "audit_blocked")
	}
	if intervention {
		report.Reasons = append(report.Reasons, "candidate_not_accepted_unchanged")
	}
	if report.Fresh.PerAccepted == nil || report.Policy.PerAccepted == nil || *report.Policy.PerAccepted >= *report.Fresh.PerAccepted {
		report.Reasons = append(report.Reasons, "accepted_savings_unproven")
	}
	report.Status = "shadow_only"
	if len(report.Reasons) > 0 {
		report.Status = "blocked"
	}
	return report, nil
}

// WriteFieldExample emits a small, explicitly synthetic cohort for practicing
// the review workflow. The example hashes are placeholders.
func WriteFieldExample(w io.Writer) error {
	b := bufio.NewWriter(w)
	fmt.Fprintln(b, fieldHeader)
	for i, row := range []string{
		"current,%x,A,1800,250,50",
		"current,%x,fresh,1000,200,40",
		"expired,%x,skip,1000,0,30",
		"denied,%x,stop,0,0,0",
	} {
		fmt.Fprintf(b, "demo,%x,synthetic,4,60000,q%d,c%d,support_faq/ordinary,", sha256.Sum256([]byte("demo")), i+1, i+1)
		fmt.Fprintf(b, row, sha256.Sum256([]byte{byte(i)}))
		fmt.Fprintln(b, ",complete,false")
	}
	return b.Flush()
}

// FieldInventory describes workload size before opening the labels. It
// cannot establish correctness, independence, consent or cost savings.
type FieldInventory struct {
	ReviewHalted bool                    `json:"review_halted"`
	Accounting   string                  `json:"accounting"`
	Drift        bool                    `json:"drift"`
	Seal         string                  `json:"cohort_sha256"`
	Population   string                  `json:"population"`
	Assignments  int                     `json:"blind_assignments_before_disputes"`
	Needed       int                     `json:"first_proposals_needed_per_group"`
	Groups       map[string]*FieldCounts `json:"groups"`
}

// FieldCounts bounds feasibility assuming all proposals prove correct.
type FieldCounts struct {
	Targets           int `json:"targets"`
	Stopped           int `json:"stopped"`
	Proposed          int `json:"proposed"`
	FirstProposed     int `json:"first_proposed"`
	Shortfall         int `json:"first_proposal_shortfall"`
	CoverageShortfall int `json:"coverage_shortfall_count"`
}

func (s *FieldStudy) reviewHalted() bool {
	return s == nil || s.seal == "" || s.plan.Drift || s.plan.Accounting != "complete"
}

// Preflight helps an operator estimate review effort on a closed cohort.
// A previous target consumes the cluster's first position even if stopped.
func (s *FieldStudy) Preflight() FieldInventory {
	if s == nil || s.seal == "" {
		return FieldInventory{ReviewHalted: true}
	}
	_, needed := auditRequirements(len(s.plan.Groups))
	inv := FieldInventory{
		Seal: s.seal, Population: s.plan.Population, Needed: needed, Groups: map[string]*FieldCounts{},
		ReviewHalted: s.reviewHalted(), Accounting: s.plan.Accounting, Drift: s.plan.Drift,
	}
	for _, name := range s.plan.Groups {
		inv.Groups[name] = &FieldCounts{}
	}
	seen := map[string]bool{}
	for _, r := range s.plan.Rows {
		g := inv.Groups[r.Group]
		g.Targets++
		if r.Action == "stop" {
			g.Stopped++
		} else {
			inv.Assignments += 2
			if _, ok := s.candidates[r.ID]; ok {
				inv.Assignments += 2
			}
		}
		if r.Action == "A" || r.Action == "B" {
			g.Proposed++
			if !seen[r.Cluster] {
				g.FirstProposed++
			}
		}
		seen[r.Cluster] = true
	}
	for _, g := range inv.Groups {
		g.Shortfall = max(0, needed-g.FirstProposed)
		g.CoverageShortfall = max(0, (g.Targets*s.plan.CoverageBPS+9999)/10000-g.Proposed)
	}
	return inv
}
