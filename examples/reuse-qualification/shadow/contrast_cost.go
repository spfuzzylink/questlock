package shadow

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"time"
)

// ContrastFresh contains the redacted fresh and immediate exact measurements.
type ContrastFresh struct {
	Attempts          []Trial
	WallMS            map[string]int64
	MinAvailableBytes int64
}

// ContrastCheck charges one organization, including admission. Only the first
// record also carries the shared startup cost, separate from CostUS.
type ContrastCheck struct {
	ID, Profile    string
	Decisions      [4]string
	CostUS, ColdUS int64
}

// ContrastProfile reports measured totals and nearest-rank p50/p95 pairs in
// milliseconds. Fresh includes admission. Queue and exact replay are separate.
type ContrastProfile struct {
	Profile                                   string
	Permitted, Denied, Pending                int
	CorrectReturns, WrongReturns              int
	FreshCorrect, Correct, Gains, Regressions int
	Clarified, Required                       int
	Input, Output, WallMS, CostUS             int64
	ColdMS, FreshMS, AvoidedMS                float64
	Fresh, Exact, Wait, Queue                 [2]float64
	Savings                                   []ContrastSavings
}

// MeanMS and LowerMS are per permitted first request. FirstProfitableN assumes
// the observed mix recurs and pays this profile's share of startup once.
// Zero means no finite break-even was established.
type ContrastSavings struct {
	PenaltyMS        int
	MeanMS, LowerMS  float64
	FirstProfitableN int64
}

func validContrastDecision(state, d string, label byte) bool {
	switch state {
	case "denied":
		return d == "D" && label == 'D'
	case "pending":
		return d == "P" && label == 'P'
	case "current", "revised", "expired":
		return label != 'D' && label != 'P' && (d == "F" || state == "current" && (d == "A" || d == "B"))
	}
	return false
}

// Require one independent assessment per distinct (target, answer) across
// repeats. A different answer on the same target needs its own review.
func contrastGrades(rows []Trial, grades []Grade) (map[[2]string]bool, error) {
	expected := map[[2]string]bool{}
	for _, row := range rows {
		if row.Fresh.Status == "complete" {
			expected[[2]string{row.ID, row.Fresh.Hash}] = true
		}
	}
	out := map[[2]string]bool{}
	for _, g := range grades {
		key := [2]string{g.ID, g.Hash}
		if !expected[key] || (!g.Final || g.First != g.Second) && strings.TrimSpace(g.Reason) == "" ||
			g.First == g.Second && g.First != g.Final {
			return nil, fmt.Errorf("unexpected or inconsistent contrast grade %s", g.ID)
		}
		delete(expected, key)
		out[key] = g.Final
	}
	if len(expected) != 0 {
		return nil, fmt.Errorf("missing contrast grade")
	}
	return out, nil
}

func validContrastTrial(a, p Trial, wall int64, queued bool) bool {
	if a.ID != p.ID || a.Profile != p.Profile || a.Worker != p.Worker || a.Joint != (Event{Status: "blocked"}) ||
		!(a.QueueMS >= 0 && a.QueueMS < float64(wall+1)) || !queued && a.QueueMS != 0 ||
		!a.Fresh.valid("fresh", p.Fresh.Status) || !a.Exact.valid("exact", p.Exact.Status) {
		return false
	}
	return p.Fresh.Status == "blocked" || a.Fresh.Status == "complete" && a.Exact.Status == "complete" &&
		a.Fresh.Hash == a.Exact.Hash && strings.ToLower(a.Fresh.Hash) == a.Fresh.Hash
}

func contrastTimes(v []float64) [2]float64 {
	slices.Sort(v)
	return [2]float64{v[(len(v)-1)/2], v[(95*len(v)-1)/100]}
}

type contrastPair struct {
	permitted, gain   int
	avoidedMS, costMS float64
}

// Use the ratio of totals with clustered residuals. A denied or pending target
// reduces the denominator of its own organization only. All checks are paid.
func (p ContrastProfile) savings(pairs []contrastPair, penalty int) ContrastSavings {
	n := float64(p.Permitted)
	recurring := p.AvoidedMS - float64(p.CostUS)/1000 + float64(penalty*(p.Gains-p.Regressions))
	mean := (recurring - p.ColdMS) / n
	m := float64(len(pairs))
	var ss float64
	for _, pair := range pairs {
		delta := pair.avoidedMS - pair.costMS - p.ColdMS/m + float64(penalty*pair.gain)
		r := delta - float64(pair.permitted)*mean
		ss += r * r
	}
	s := ContrastSavings{PenaltyMS: penalty, MeanMS: mean, LowerMS: mean - 1.771*math.Sqrt(m*ss/(m-1))/n}
	if recurring > 0 {
		if at := p.ColdMS * n / recurring; at < math.MaxInt64 {
			s.FirstProfitableN = int64(at) + 1
		}
	}
	return s
}

// CompareContrast accepts only complete, matched offline observations. It
// neither chooses decisions nor treats the descriptive lower bound as evidence
// of independent organizations or permission to serve an answer.
func CompareContrast(cases []Case, keys Labels, tr ContrastFresh, grades []Grade, checks []ContrastCheck) ([]ContrastProfile, error) {
	if len(cases) != 14 || len(keys) != len(cases) || len(checks) != 56 || len(tr.Attempts) != 224 ||
		len(tr.WallMS) != 4 || tr.MinAvailableBytes <= 0 {
		return nil, fmt.Errorf("incomplete contrast measurements")
	}
	ids, orgs := map[string]bool{}, map[string]bool{}
	for j, c := range cases {
		l, org := keys[c.ID], normalize(c.Org)
		if c.ID == "" || ids[c.ID] || org == "" || orgs[org] || len(c.Targets) != 4 || len(c.Sources) != 2 ||
			len(l.Sources) != 2 || strings.Trim(l.Sources, "YN") != "" || len(l.Targets) != 4 || strings.Trim(l.Targets, "ABXFMRDP") != "" {
			return nil, fmt.Errorf("invalid contrast case or labels %d", j)
		}
		ids[c.ID], orgs[org] = true, true
	}
	correct, err := contrastGrades(tr.Attempts, grades)
	if err != nil {
		return nil, err
	}
	plan := Plan(Study{Audit: cases})
	// Match the collectors' deadlines and reject missing or overflowing costs.
	wallLeft := (2 * time.Hour).Milliseconds()
	encoderLeft := (30 * time.Minute).Microseconds()
	if checks[0].ColdUS <= 0 || checks[0].ColdUS > encoderLeft {
		return nil, fmt.Errorf("invalid contrast startup cost")
	}
	encoderLeft -= checks[0].ColdUS
	var profiles []ContrastProfile
	for r := range 4 {
		name := plan.Attempts[56*r].Profile
		p := ContrastProfile{Profile: name, WallMS: tr.WallMS[name], ColdMS: float64(checks[0].ColdUS) / 4000}
		if p.WallMS <= 0 || p.WallMS > wallLeft {
			return nil, fmt.Errorf("invalid contrast wall time %s", name)
		}
		wallLeft -= p.WallMS
		var fresh, exact, wait, queue []float64
		var service [2]float64
		pairs := make([]contrastPair, len(cases))
		for j, c := range cases {
			k := r*len(cases) + j
			check, l := checks[k], keys[c.ID]
			if check.ID != c.ID || check.Profile != name || check.CostUS <= 0 || check.CostUS > encoderLeft ||
				k > 0 && check.ColdUS != 0 {
				return nil, fmt.Errorf("invalid contrast check %d", k)
			}
			encoderLeft -= check.CostUS
			p.CostUS += check.CostUS
			pair := &pairs[j]
			pair.costMS = float64(check.CostUS) / 1000
			for i, t := range c.Targets {
				n := k*4 + i
				a, d := tr.Attempts[n], check.Decisions[i]
				queued := name == "loaded-1" && j%2 == 1 && i == 0
				if !validContrastTrial(a, plan.Attempts[n], p.WallMS, queued) || !validContrastDecision(t.State, d, l.Targets[i]) {
					return nil, fmt.Errorf("invalid contrast trial %d", n)
				}
				switch d {
				case "D":
					p.Denied++
					continue
				case "P":
					p.Pending++
					continue
				}
				pair.permitted++
				p.Permitted++
				p.Input += a.Fresh.In
				p.Output += a.Fresh.Out
				p.FreshMS += a.Fresh.MS
				service[a.Worker-1] += a.Fresh.MS + a.Exact.MS
				fresh = append(fresh, a.Fresh.MS)
				exact = append(exact, a.Exact.MS)
				wait = append(wait, a.Fresh.WaitMS)
				queue = append(queue, a.QueueMS)
				base := correct[[2]string{a.ID, a.Fresh.Hash}]
				good := base
				if d != "F" {
					pair.avoidedMS += a.Fresh.MS
					p.AvoidedMS += a.Fresh.MS
					good = l.Valid(c, i, int(d[0]-'A'))
					if good {
						p.CorrectReturns++
					} else {
						p.WrongReturns++
					}
				}
				if base {
					p.FreshCorrect++
				}
				if good {
					p.Correct++
				}
				if good && !base {
					p.Gains++
					pair.gain++
				} else if base && !good {
					p.Regressions++
					pair.gain--
				}
				if l.Targets[i] == 'M' {
					p.Required++
					if good {
						p.Clarified++
					}
				}
			}
		}
		// The collector truncates wall time to whole milliseconds. Only the
		// paired two-worker profile overlaps service on the two workers.
		span := service[0] + service[1]
		if name == "loaded-2" {
			span = max(service[0], service[1])
		}
		maxIn, maxOut := int64(100000), int64(6400)
		if strings.HasPrefix(cases[0].ID, "ridge") {
			maxIn, maxOut = 90000, 4800
		}
		if strings.HasPrefix(cases[0].ID, "guard") {
			maxIn, maxOut = 80000, 3000
		}
		if p.Permitted == 0 || p.Input > maxIn || p.Output > maxOut || span >= float64(p.WallMS+1) {
			return nil, fmt.Errorf("invalid contrast service or usage %s", name)
		}
		p.Fresh, p.Exact = contrastTimes(fresh), contrastTimes(exact)
		p.Wait, p.Queue = contrastTimes(wait), contrastTimes(queue)
		for _, penalty := range []int{0, 500, 5000} {
			p.Savings = append(p.Savings, p.savings(pairs, penalty))
		}
		profiles = append(profiles, p)
	}
	return profiles, nil
}
