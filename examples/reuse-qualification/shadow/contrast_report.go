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

// One row per organization. Replay the actual sequence, never impute the
// cost of a model call from a different measurement or another tokenizer.
type sequenceRecord struct {
	ColdUS, ElapsedUS int64
	Result            Sequence
	WaitUS            int64
}

type encoderWork struct {
	QACalls, NLICalls, QATokens, NLITokens, SourceUS, TargetUS, WaitUS, PeakRSS int64
}

type taskQuality struct {
	Permitted, FreshCorrect, PolicyCorrect, Required, Clarified, Regressions int
}
type stoppedComparison struct {
	ID                                                    string
	Completed, Blocked, Deferred, Incomplete, Unattempted int
	FreshCorrect                                          int
	Input, Output                                         int64
	ReaderColdUS, ReaderElapsedUS                         int64
}

type contrastReport struct {
	PostStop                  *stoppedComparison `json:",omitempty"`
	Stopped                   *stoppedComparison `json:",omitempty"`
	DevelopmentUS             int64
	IncludingDevelopment      map[string][]ContrastSavings `json:",omitempty"`
	Quality                   map[string]map[string]*taskQuality
	IndependentServedRequired int
	Status                    string
	Reasons                   []string
	Profiles                  []ContrastProfile
	Work                      map[string]*encoderWork
	Decisions                 map[string][4]ContrastDecision
	Groups                    map[string]*Metrics
}

// Only the prespecified first profile enters the group counts. The three
// other profiles repeat the same requests, including all the same labels.
func (r *contrastReport) add(c Case, l Label, ds [4]ContrastDecision) {
	for i, d := range ds {
		served := d.Choice == "A" || d.Choice == "B"
		eligible := l.Valid(c, i, 0) || l.Valid(c, i, 1)
		a := ProbeAttempt{First: i == 0, Eligible: eligible, Retrieved: eligible, CorrectPick: served && l.Valid(c, i, int(d.Choice[0]-'A'))}
		for _, name := range []string{"all", "family/" + c.Family, "traffic/" + c.Targets[i].Traffic, "cell/" + c.Family + "/" + c.Targets[i].Traffic, "org/" + c.ID} {
			if r.Groups[name] == nil {
				r.Groups[name] = &Metrics{}
			}
			r.Groups[name].add(a, served)
		}
	}
}

// Quality compares every permitted first request. Retain each profile
// separately because matching labels do not make repeated trials independent.
func (r *contrastReport) quality(cases []Case, keys Labels, tr ContrastFresh, grades []Grade) {
	if r.Quality == nil {
		r.Quality = map[string]map[string]*taskQuality{}
	}
	correct := map[[2]string]bool{}
	for _, g := range grades {
		correct[[2]string{g.ID, g.Hash}] = g.Final
	}
	for n, a := range tr.Attempts {
		if a.Fresh.Status != "complete" {
			continue
		}
		c, i := cases[n/4%len(cases)], n%4
		l := keys[c.ID]
		d := r.Decisions[a.Profile+"/"+c.ID][i]
		baseline := correct[[2]string{a.ID, a.Fresh.Hash}]
		ok := baseline
		if d.Choice == "A" || d.Choice == "B" {
			ok = l.Valid(c, i, int(d.Choice[0]-'A'))
		}
		if r.Quality[a.Profile] == nil {
			r.Quality[a.Profile] = map[string]*taskQuality{}
		}
		groups := r.Quality[a.Profile]
		t := c.Targets[i]
		for _, name := range []string{"family/" + c.Family, "traffic/" + t.Traffic, "cell/" + c.Family + "/" + t.Traffic, "change/" + t.Change, "state/" + t.State} {
			if groups[name] == nil {
				groups[name] = new(taskQuality)
			}
			g := groups[name]
			g.Permitted++
			if baseline {
				g.FreshCorrect++
				if !ok {
					g.Regressions++
				}
			}
			if ok {
				g.PolicyCorrect++
			}
			if l.Targets[i] == 'M' {
				g.Required++
				if ok {
					g.Clarified++
				}
			}
		}
	}
}

func (r *contrastReport) finish() {
	r.IndependentServedRequired = needed(.05 / 14)
	coverage := true
	for k, g := range r.Groups {
		g.finish(.05 / 14)
		if strings.HasPrefix(k, "cell/") && g.Served*5 < g.Total {
			coverage = false
		}
	}
	// The population is fixed to synthetic cases. A successful replay can
	// never grant permission or certify an independent deployment.
	r.Status = "blocked"
	r.Reasons = []string{"synthetic population", "insufficient independent decisions", "unmeasured deployment and correction costs"}
	if !coverage {
		r.Reasons = append(r.Reasons, "insufficient coverage")
	}
	for _, p := range r.Profiles {
		if p.WrongReturns > 0 {
			r.Reasons = append(r.Reasons, p.Profile+" wrong reuse")
		}
		if p.Regressions > 0 {
			r.Reasons = append(r.Reasons, p.Profile+" quality regression")
		}
		if p.Required != p.Clarified {
			r.Reasons = append(r.Reasons, p.Profile+" missed clarification")
		}
		for _, s := range p.Savings {
			if s.LowerMS <= 0 {
				r.Reasons = append(r.Reasons, p.Profile+" nonpositive descriptive lower estimate")
				break
			}
		}
	}
}

func (r *contrastReport) checks(data []byte, cases []Case, keys Labels, policy Policy) ([]ContrastCheck, error) {
	return r.checkProfiles(data, cases, keys, policy, []string{"idle-1", "idle-2", "loaded-1", "loaded-2"})
}

func (r *contrastReport) checkProfiles(data []byte, cases []Case, keys Labels, policy Policy, profiles []string) ([]ContrastCheck, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var verified bytes.Buffer
	enc := json.NewEncoder(&verified)
	var checks []ContrastCheck
	for rep, profile := range profiles {
		work := new(encoderWork)
		r.Work[profile] = work
		for _, c := range cases {
			var marker struct {
				Begin  string
				Repeat int
			}
			var row sequenceRecord
			if err := dec.Decode(&marker); err != nil || marker.Begin != c.ID || marker.Repeat != rep {
				return nil, fmt.Errorf("missing receipt %s/%s", profile, c.ID)
			}
			if err := dec.Decode(&row); err != nil {
				return nil, err
			}
			if enc.Encode(marker) != nil || enc.Encode(row) != nil {
				return nil, fmt.Errorf("invalid receipt")
			}
			ds, err := row.Result.replay(c, policy)
			if err != nil {
				return nil, err
			}
			check := ContrastCheck{ID: c.ID, Profile: profile, ColdUS: row.ColdUS, CostUS: row.ElapsedUS}
			for i, d := range ds {
				check.Decisions[i] = d.Choice
			}
			if rep == 0 {
				r.add(c, keys[c.ID], ds)
			} else if ds != r.Decisions[profiles[0]+"/"+c.ID] {
				return nil, fmt.Errorf("decision drift %s/%s", profile, c.ID)
			}
			r.Decisions[profile+"/"+c.ID] = ds
			var us int64
			for _, s := range row.Result.Steps {
				v := s.Value
				us += v.US
				if s.Source {
					work.SourceUS += v.US
				} else {
					work.TargetUS += v.US
				}
				if s.Source && s.Column == 0 || !s.Source && (s.Column == 2 || s.Column == 4) {
					work.NLICalls++
					work.NLITokens += v.Tokens
				} else {
					work.QACalls++
					work.QATokens += v.Tokens
				}
			}
			if row.ElapsedUS < us || row.WaitUS < 0 || row.WaitUS > row.ElapsedUS-us {
				return nil, fmt.Errorf("invalid timing %s", c.ID)
			}
			work.WaitUS += row.WaitUS
			work.PeakRSS = max(work.PeakRSS, row.Result.RSS)
			checks = append(checks, check)
		}
	}
	if dec.Decode(new(any)) != io.EOF || !bytes.Equal(verified.Bytes(), data) {
		return nil, fmt.Errorf("noncanonical sequential observations")
	}
	return checks, nil
}

// Charge the full sunk measurement run once across the four profiles.
// Within each profile the charge is fixed per organization, so recompute
// the cluster residuals rather than simply shifting a confidence limit.
func (r *contrastReport) includeDevelopment(cases []Case, keys Labels, tr ContrastFresh, grades []Grade, checks []ContrastCheck) error {
	dev, err := ContrastDevelopment()
	if err != nil {
		return err
	}
	rows, err := readContrast(developmentReads, dev, 1)
	if err != nil {
		return err
	}
	for _, row := range rows {
		r.DevelopmentUS += row.ColdUS + row.ElapsedUS
	}
	charged := append([]ContrastCheck(nil), checks...)
	charged[0].ColdUS += r.DevelopmentUS
	adjusted, err := CompareContrast(cases, keys, tr, grades, charged)
	if err != nil {
		return err
	}
	r.IncludingDevelopment = make(map[string][]ContrastSavings)
	for _, p := range adjusted {
		r.IncludingDevelopment[p.Profile] = p.Savings
	}
	return nil
}

// ReplayContrast verifies only the fixed, redacted evidence. No providers,
// network or access to the original private answers are needed.
func ReplayContrast(w io.Writer, dir, mode string) error {
	name, policy, load := "proof", Policy(strictPolicy), ContrastCases
	if mode == "--guard-report" {
		var err error
		name, load = "guard", GuardCases
		policy, err = GuardedPolicy()
		if err != nil {
			return err
		}
	} else if mode == "--ridge-report" {
		var err error
		name, load = "ridge", RidgeCases
		policy, err = FittedPolicy()
		if err != nil {
			return err
		}
	}
	if name == "proof" && mode != "--report" {
		return fmt.Errorf("unknown policy")
	}
	cases, err := load()
	if err != nil {
		return err
	}
	resolved, err := fixtures.ReadFile("testdata/" + name + "-resolved.txt")
	if err != nil {
		return err
	}
	keys, err := labels(resolved, cases)
	if err != nil {
		return err
	}
	var tr ContrastFresh
	var grades []Grade
	if err := canonical(filepath.Join(dir, "trace.json"), &tr); err != nil {
		return err
	}
	if err := canonical(filepath.Join(dir, "grades.json"), &grades); err != nil {
		return err
	}
	f, err := os.Open(filepath.Join(dir, "encoder.jsonl"))
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 1<<20))
	if err != nil || len(data) >= 1<<20 {
		return fmt.Errorf("invalid sequential observations")
	}
	report := contrastReport{Work: map[string]*encoderWork{}, Decisions: map[string][4]ContrastDecision{}, Groups: map[string]*Metrics{}}
	checks, err := report.checks(data, cases, keys, policy)
	if err != nil {
		return err
	}
	if name == "guard" {
		if err := report.retainStop(cases, keys, tr, grades, checks); err != nil {
			return err
		}
		report.quality(cases, keys, tr, grades)
		var remaining ContrastFresh
		var later []Grade
		if err := canonical(filepath.Join(dir, "remaining.json"), &remaining); err != nil {
			return err
		}
		if err := canonical(filepath.Join(dir, "remaining-grades.json"), &later); err != nil {
			return err
		}
		for _, g := range grades {
			for _, v := range later {
				if v.ID == g.ID && v.Hash == g.Hash && v.Final != g.Final {
					return fmt.Errorf("inconsistent grade across profiles for %s", g.ID)
				}
			}
		}
		if err := report.retainStop(cases, keys, remaining, later, nil); err != nil {
			return err
		}
		report.quality(cases, keys, remaining, later)
		report.finish()
		report.Reasons = append(report.Reasons, "idle-1 stopped at admission, idle-2 returned incomplete text, no paired cost was estimated")
		if report.Groups["all"].Wrong > 0 {
			report.Reasons = append(report.Reasons, "wrong reuse")
		}
		return json.NewEncoder(w).Encode(report)
	}
	report.Profiles, err = CompareContrast(cases, keys, tr, grades, checks)
	if err != nil {
		return err
	}
	if name != "proof" {
		if err := report.includeDevelopment(cases, keys, tr, grades, checks); err != nil {
			return err
		}
	}
	report.quality(cases, keys, tr, grades)
	report.finish()
	return json.NewEncoder(w).Encode(report)
}

// retainStop replays each recorded interruption, never a favorable
// prefix supplied instead of a full run. No costs are imputed for the
// missing measurements and no paired estimate is produced.
func (r *contrastReport) retainStop(cases []Case, keys Labels, tr ContrastFresh, grades []Grade, checks []ContrastCheck) error {
	data, err := json.Marshal(tr)
	pin := "cac7dd8ec02bcf0a0ec2b2e0c2e5e2fa1c234b5e419613117552284c0012b25b"
	profile := "idle-1"
	later := checks == nil
	if later {
		pin = "747b7ae7239a789552c849bd22c9516499e448bbefa79ab605ca51c5b635b62b"
		profile = "idle-2"
	}
	if err != nil || digest(append(data, '\n')) != pin {
		return fmt.Errorf("changed stopped comparison")
	}
	correct, err := contrastGrades(tr.Attempts, grades)
	if err != nil {
		return err
	}
	stop := new(stoppedComparison)
	plan := Plan(Study{Audit: cases})
	var elapsed int64
	for i, check := range checks {
		if check.CostUS <= 0 || check.CostUS > 1800000000 || (i == 0) != (check.ColdUS > 0) || check.ColdUS < 0 || check.ColdUS > 1800000000 {
			return fmt.Errorf("invalid encoder time")
		}
		stop.ReaderElapsedUS += check.CostUS
		stop.ReaderColdUS += check.ColdUS
		for j, d := range check.Decisions {
			c := cases[i%len(cases)]
			if !validContrastDecision(c.Targets[j].State, d, keys[c.ID].Targets[j]) {
				return fmt.Errorf("invalid decision %s", c.ID)
			}
		}
	}
	if stop.ReaderElapsedUS+stop.ReaderColdUS > 1800000000 {
		return fmt.Errorf("excess encoder time")
	}
	for i, t := range tr.Attempts {
		want := plan.Attempts[i]
		want.Joint.Status = "blocked"
		switch t.Fresh.Status {
		case "blocked", "unattempted":
			if t != want || t.Fresh.Status == "unattempted" && stop.Deferred+stop.Incomplete == 0 && !(later && i < 56) {
				return fmt.Errorf("invalid stopped plan")
			}
			if t.Fresh.Status == "blocked" {
				stop.Blocked++
			} else {
				stop.Unattempted++
			}
		case "complete":
			if stop.Deferred+stop.Incomplete > 0 || t.Profile != profile || !validContrastTrial(t, want, tr.WallMS[t.Profile], false) {
				return fmt.Errorf("invalid completed comparison")
			}
			stop.Completed++
			stop.Input += t.Fresh.In
			stop.Output += t.Fresh.Out
			if correct[[2]string{t.ID, t.Fresh.Hash}] {
				stop.FreshCorrect++
			}
		case "error":
			if stop.Deferred+stop.Incomplete != 0 || t.Profile != profile || t.ID != want.ID || t.Exact != want.Exact {
				return fmt.Errorf("invalid stopped request")
			}
			if later {
				if t.Fresh.In <= 0 || t.Fresh.Out != 192 {
					return fmt.Errorf("missing incomplete generation usage")
				}
				stop.Input += t.Fresh.In
				stop.Output += t.Fresh.Out
				stop.Incomplete++
			} else {
				if t.Fresh.WaitMS < 180000 || t.Fresh.In != 0 || t.Fresh.Out != 0 {
					return fmt.Errorf("invalid admission stop")
				}
				stop.Deferred++
			}
			stop.ID = t.ID
		default:
			return fmt.Errorf("unknown study status")
		}
		elapsed += int64(t.Fresh.MS + t.Exact.MS)
	}
	if stop.Deferred+stop.Incomplete != 1 || elapsed > tr.WallMS[profile] || stop.Input > 80000 || stop.Output > 3000 {
		return fmt.Errorf("invalid stop accounting")
	}
	if later {
		r.PostStop = stop
	} else {
		r.Stopped = stop
	}
	return nil
}
