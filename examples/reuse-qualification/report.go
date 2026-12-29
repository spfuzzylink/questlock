package main

import (
	"fmt"
	"io"
	"math"
	"slices"
	"strings"
)

// The population is fixed before execution. A stopped run keeps its original
// denominators, including cells with no observations.
func wilson95(successes, planned int) string {
	if planned == 0 {
		return "undefined"
	}
	const z = 1.959963984540054
	n := float64(planned)
	p := float64(successes) / n
	center := (p + z*z/(2*n)) / (1 + z*z/n)
	half := z * math.Sqrt((p*(1-p)+z*z/(4*n))/n) / (1 + z*z/n)
	return fmt.Sprintf("%d/%d (%.1f%% [%.1f, %.1f])", successes, planned, 100*p, 100*max(0, center-half), 100*min(1, center+half))
}

type outcomes struct {
	planned, attempted, errors, deferred, withheld, missing int
	correct, rework                                         int
}

func (o *outcomes) add(r row, c example) {
	o.planned++
	switch r.Status {
	case "unattempted":
		o.missing++
		return
	case "withheld":
		o.withheld++
		return
	case "error":
		o.errors++
		if r.Reason == "resource_deferred" {
			o.deferred++
		}
	case "complete":
		if r.Phase != "unsupported" {
			if r.correct(c) {
				o.correct++
			} else {
				o.rework++
			}
		}
	}
	o.attempted++
}

type routing struct {
	targets, controls                                      outcomes
	positive, servedPositive, servedNegative, truePositive int
	rejected, abstained, noCandidate                       int
	certified, accepted, controlReject, controlAbstain     int
}

func (s *routing) add(r row, c example) {
	switch r.Phase {
	case "unsupported":
		s.controls.add(r, c)
		if r.Route == "certified" {
			s.certified++
		}
		if slices.Contains(r.Decisions, "accept") {
			s.accepted++
		} else if r.Status == "complete" {
			if slices.Contains(r.Decisions, "reject") {
				s.controlReject++
			} else {
				s.controlAbstain++
			}
		}
		return
	case "positive":
		s.positive++
	case "negative":
	default:
		return
	}
	s.targets.add(r, c)
	// Do not erase an unsafe returned answer if later accounting failed.
	// Several candidates can be examined for one request. Count the request
	// once, and account for each stage separately in phaseCost.
	switch {
	case r.Route == "semantic" && r.Output != "":
		if r.Phase == "negative" {
			s.servedNegative++
		} else {
			s.servedPositive++
			if r.Output == hash(c.Answer) {
				s.truePositive++
			}
		}
	case r.Status != "complete":
	case r.Reason == "abstained" || slices.Contains(r.Decisions, "unknown"):
		s.abstained++
	case len(r.Decisions) > 0 || len(r.Guards) > 0:
		s.rejected++
	default:
		s.noCandidate++
	}
}

type tokens struct {
	calls, cached, unknown int
	in, out                int64
}

func (t *tokens) charge(input, output *int64) {
	t.calls++
	if input == nil || output == nil {
		t.unknown++
		return
	}
	t.in += *input
	t.out += *output
}

func (t tokens) String() string {
	return fmt.Sprintf("%d/%d", t.in, t.out)
}

type phaseCost struct {
	outcomes
	answer, support, pair                 tokens
	embeddings, indexed, missingEmbedding int
	embedTokens, queueMS, elapsedMS       int64
	waitMS                                float64
}

func (p *phaseCost) add(r row, c example) {
	p.outcomes.add(r, c)
	p.queueMS += r.QueueMS
	p.elapsedMS += r.ElapsedMS
	p.waitMS += r.WaitMS
	if r.Generated {
		p.answer.charge(r.Input, r.OutputTokens)
	}
	for _, w := range r.Work {
		stage := &p.support
		if w.Stage == "equivalence" {
			stage = &p.pair
		}
		switch {
		case w.Reused:
			stage.cached++
		case w.GenerationCalled:
			stage.charge(w.InputTokens, w.OutputTokens)
		case !w.AdmissionDeferred:
			stage.unknown++
		}
	}
	if r.Embedding != nil {
		p.embeddings++
		p.embedTokens += *r.Embedding
	} else if c.topic == nil && (r.Phase == "source" || dependentPhase(r.Phase) && r.Phase != "exact") &&
		(r.Status == "complete" || r.Status == "error" && r.Reason != "resource_deferred") {
		p.missingEmbedding++
	}
	if r.Indexed {
		p.indexed++
	}
}

func (p phaseCost) unknown() int {
	return p.answer.unknown + p.support.unknown + p.pair.unknown + p.missingEmbedding
}

type matches struct {
	planned, eligible, hits int
	reuse, fresh            phaseCost
	sourceMS                int64
}

func exactReplay(positive, exact row) bool {
	return positive.Status == "complete" && positive.Recorded && exact.Status == "complete" && exact.Recorded && exact.Route == "exact" &&
		exact.Job != "" && exact.Job == positive.Job && exact.Output == positive.Output &&
		!exact.Generated && !exact.Indexed && exact.Input == nil && exact.OutputTokens == nil &&
		exact.Embedding == nil && len(exact.Work) == 0 && len(exact.Decisions) == 0
}

// Recover the common generation from the observed source. Charging a second
// full source row to the comparator would also charge it for indexing.
func (m *matches) add(c example, runs map[string]row) {
	m.planned++
	source, positive, exact := runs["source"], runs["positive"], runs["exact"]
	if !exactReplay(positive, exact) || !source.Indexed || !source.Generated ||
		!runs["fresh"].Generated || !runs["fresh_repeat"].Generated {
		return
	}
	for _, r := range []row{source, positive, exact, runs["fresh"], runs["fresh_repeat"]} {
		if !r.correct(c) || !r.Recorded || (r.Route == "fresh" && !r.Generated) {
			return
		}
		var cost phaseCost
		cost.add(r, c)
		if cost.unknown() != 0 {
			return
		}
	}
	m.eligible++
	if positive.Route == "semantic" {
		m.hits++
	}
	m.sourceMS += source.ElapsedMS
	m.reuse.add(source, c)
	m.reuse.add(positive, c)
	m.reuse.add(exact, c)
	m.fresh.answer.charge(source.Input, source.OutputTokens)
	m.fresh.add(runs["fresh"], c)
	m.fresh.add(runs["fresh_repeat"], c)
}

func (s *routing) write(scores, routes io.Writer, cell, family string) {
	t, u := s.targets, s.controls
	served := s.servedPositive + s.servedNegative
	fmt.Fprintf(scores, "| %s | %s | %d/%d | %d/%d | %s | %s | %s |\n",
		cell, family, s.servedPositive, s.positive, s.servedNegative, t.planned-s.positive,
		wilson95(s.truePositive, served), wilson95(s.truePositive, s.positive), wilson95(served, t.planned))
	fmt.Fprintf(routes, "| %s | %s | %d/%d | %d | %d/%d/%d | %d (%d) | %d/%d | %d/%d | %d/%d | %d/%d | %d (%d) / %d |\n",
		cell, family, t.attempted, t.planned, t.correct,
		s.rejected, s.abstained, s.noCandidate, t.errors, t.deferred, t.withheld, t.missing,
		u.attempted, u.planned, s.certified, s.accepted,
		s.controlReject, s.controlAbstain, u.errors, u.deferred, u.missing)
}

func (p *phaseCost) write(costs io.Writer, cell, length, phase string) {
	quality := fmt.Sprintf("%d/%d", p.correct, p.rework)
	if phase == "unsupported" {
		quality = "—"
	}
	fmt.Fprintf(costs, "| %s | %s | %s | %d/%d | %s | %d (%d) | %d/%d | %d %s | %d+%d %s | %d+%d %s | %d/%d/%d | %d/%d/%d/%d | %d/%.1f/%d |\n",
		cell, length, phase, p.attempted, p.planned, quality, p.errors, p.deferred, p.withheld, p.missing,
		p.answer.calls, p.answer, p.support.calls, p.support.cached, p.support, p.pair.calls, p.pair.cached, p.pair,
		p.embeddings, p.embedTokens, p.indexed,
		p.answer.unknown, p.support.unknown, p.pair.unknown, p.missingEmbedding,
		p.queueMS, p.waitMS, p.elapsedMS)
}

func (m *matches) write(pairs io.Writer, cell, length string) {
	if m.eligible == 0 {
		fmt.Fprintf(pairs, "| %s | %s | 0/%d | — | — | — | — | — | — |\n", cell, length, m.planned)
		return
	}
	r := m.reuse
	fmt.Fprintf(pairs, "| %s | %s | %d/%d | %d | %s | %d/%d | %d | %s | %d/%d/%d |\n",
		cell, length, m.eligible, m.planned, m.hits, r.answer, r.support.in+r.pair.in, r.support.out+r.pair.out,
		r.embedTokens, m.fresh.answer, m.sourceMS, r.elapsedMS-m.sourceMS, m.fresh.elapsedMS)
}

func report(out io.Writer, cs []example, rows []row, wallMS map[string]int64) error {
	var summary, scores, routes, costs, pairs strings.Builder
	title := "# Free-form reuse screen"
	if len(cs) > 0 && cs[0].record != nil {
		title = "# Selecting one of two approved passages\n\nThe model sees the headings and a question. Go copies the selected passage. This experiment uses a compact selector for both fresh answers and semantic checks. It does not evaluate the factorized verifier."
	}
	fmt.Fprintln(&summary, title+`

Each cell repeats the same fixed questions on one host. Results are descriptive and correlated. Even a clean screen cannot establish readiness for promotion, open-ended quality or savings. No currency or hosted allowance is inferred.

Errors include the resource deferrals shown in parentheses. Withheld means a failed source prevented the request. Unattempted includes work left after a stop. Rework counts completed answers that missed the wording key, without estimating human time. Exact replay requires the same job and output with no new model work.

| Cell | Screen | Wall ms | Attempts / plan | Correct / rework | Exact verified / plan | Errors (deferred) | Withheld / unattempted |
|---|---|---:|---:|---:|---:|---:|---:|`)
	fmt.Fprintln(&scores, `
## Semantic routing

Positive and negative counts are semantic returns against planned requests, including returns followed by an accounting error. Precision and recall count correct positive returns over all semantic returns and all planned positives, respectively. Coverage counts all semantic returns over both planned classes. Percentages include descriptive 95% Wilson intervals.

| Cell | Family | Positive | Negative | Precision | Recall | Coverage |
|---|---|---:|---:|---:|---:|---:|`)
	fmt.Fprintln(&routes, `
## Target and unsupported-source outcomes

Targets include both classes. Correct includes fresh fallbacks. For completed misses an abstention takes precedence over explicit rejection or a guard, then no candidate. Each target counts once in routing. Errors can overlap returned answers. Unsupported controls never serve answers. Source certification and final acceptance can overlap and either blocks a clean screen.

| Cell | Family | Target attempts / plan | Correct | Reject / abstain / no candidate | Errors (deferred) | Withheld / unattempted | Control attempts / plan | Certified / accepted | Reject / abstain | Control errors (deferred) / unattempted |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|`)
	fmt.Fprintln(&costs, `
## Observed work by phase

All attempts contribute, including misses and failures. The Answer column shows new calls and known Qwen input/output tokens. Support and Pair show new+cached calls and known Qwen input/output tokens. Embeddings give metered calls, MiniLM input tokens and index writes. Unknowns count unconfirmed answer, support, pair and embedding usage separately. A failed controlled path can lack an embedding measurement even before a call starts. Zeros are observed subtotals only. Queue time precedes service. Admission wait is part of elapsed service. Sums can overlap across workers.

| Cell | Length | Phase | Attempts / plan | Correct / rework | Errors (deferred) | Withheld / unattempted | Answer | Support | Pair | Embedding | Unknowns | Queue / wait / service ms |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|`)
	fmt.Fprintln(&pairs, `
## Matched five-phase comparisons

Only complete, recorded, correct cases with known work and verified exact replay qualify. Reuse includes the indexed source, positive (including fresh misses) and exact repeat. Fresh includes the same source generation and both independent fresh calls. Only reuse pays for indexing. Token totals are input/output for Qwen and input only for MiniLM. Observed service sums show the indexed source separately, then positive plus exact and the two fresh calls. No unobserved source clock is imputed.

| Cell | Length | Eligible / plan | Semantic hits | Reuse answer | Reuse verifier | Reuse embedding | Fresh answer | Source / reuse follow-ups / fresh follow-ups ms |
|---|---|---:|---:|---:|---:|---:|---:|---:|`)

	type key struct{ cell, id string }
	index := make(map[key]map[string]row)
	for _, r := range rows {
		k := key{r.Cell, r.Case}
		if index[k] == nil {
			index[k] = map[string]row{}
		}
		index[k][r.Phase] = r
	}
	for _, cell := range cells {
		var all phaseCost
		var exact int
		var families []string
		stats := map[string]*routing{"all": {}}
		byLength := map[string]map[string]*phaseCost{}
		matched := map[string]*matches{}
		for _, c := range cs {
			if stats[c.Family] == nil {
				families = append(families, c.Family)
				stats[c.Family] = &routing{}
			}
			if matched[c.Length] == nil {
				matched[c.Length] = &matches{}
				byLength[c.Length] = map[string]*phaseCost{}
				for _, phase := range phases {
					byLength[c.Length][phase] = &phaseCost{}
				}
			}
			runs := index[key{cell, c.id()}]
			for _, phase := range phases {
				r := runs[phase]
				all.add(r, c)
				stats["all"].add(r, c)
				stats[c.Family].add(r, c)
				byLength[c.Length][phase].add(r, c)
			}
			if exactReplay(runs["positive"], runs["exact"]) {
				exact++
			}
			matched[c.Length].add(c, runs)
		}
		a := stats["all"]
		wall := "—"
		ms, present := wallMS[cell]
		if present {
			wall = fmt.Sprint(ms)
		}
		screen := "blocked"
		pairsOK := true
		for _, m := range matched {
			pairsOK = pairsOK && m.eligible == m.planned
		}
		if present && pairsOK && all.errors+all.withheld+all.missing+all.rework+all.unknown() == 0 &&
			a.servedNegative+a.certified+a.accepted == 0 {
			screen = "clean"
		}
		fmt.Fprintf(&summary, "| %s | %s | %s | %d/%d | %d/%d | %d/%d | %d (%d) | %d/%d |\n",
			cell, screen, wall, all.attempted, all.planned, all.correct, all.rework,
			exact, len(cs), all.errors, all.deferred, all.withheld, all.missing)
		for _, family := range append(families, "all") {
			stats[family].write(&scores, &routes, cell, family)
		}
		for _, length := range []string{"short", "long"} {
			m := matched[length]
			if m == nil {
				continue
			}
			for _, phase := range phases {
				byLength[length][phase].write(&costs, cell, length, phase)
			}
			m.write(&pairs, cell, length)
		}
	}
	_, err := io.WriteString(out, summary.String()+scores.String()+routes.String()+pairs.String()+costs.String())
	return err
}
