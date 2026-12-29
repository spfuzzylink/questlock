package main

import (
	"fmt"
	"io"
	"strings"
)

func verifiedIntentKey(source, hit row) bool {
	if hit.Route != "key" || hit.Phase != "positive" || source.Route != "fresh" || !source.Generated || hit.WaitMS != 0 {
		return false
	}
	// The broker must prove the same identity, output and zero incremental
	// work as for an ordinary repeat. Change only the local copy's route.
	hit.Route = "exact"
	return exactReplay(source, hit)
}

type intentQuality struct {
	quality                             bodyQuality
	returns, verified, local, generated int
}

func (q *intentQuality) add(c example, runs map[string]row) {
	q.quality.add(c, runs)
	for _, phase := range []string{"positive", "negative", "ambiguous", "unanswerable"} {
		r := runs[phase]
		switch {
		case r.Route == "key" && r.Output != "":
			// Count a return even if recording its outcome failed.
			q.returns++
			if r.correct(c) && verifiedIntentKey(runs["source"], r) {
				q.verified++
			}
		case r.Route == "decline" && r.Status == "complete":
			q.local++
		case r.Generated:
			q.generated++
		}
	}
}

func (q *intentQuality) write(quality, routing io.Writer, cell, family string) {
	// Reuse the family outcome table. The semantic verifier's routing
	// statistics do not apply to broker lookup by canonical question.
	q.quality.write(quality, io.Discard, cell, family)
	n := q.quality.cases
	fmt.Fprintf(routing, "| %s | %s | %d | %d | %d | %d | %s | %s | %s |\n",
		cell, family, q.verified, q.returns-q.verified, q.generated, q.local,
		wilson95(q.verified, q.returns), wilson95(q.verified, n), wilson95(q.returns, 4*n))
}

type intentCost struct {
	phaseCost
	keys, exact, local int
	prepareNS          int64
}

func (p *intentCost) add(r row, c example) {
	p.phaseCost.add(r, c)
	p.prepareNS += r.PrepareNS
	switch r.Route {
	case "key":
		p.keys++
	case "exact":
		p.exact++
	case "decline":
		p.local++
	}
}

func (p *intentCost) write(out io.Writer, cell, length, phase string) {
	quality := fmt.Sprintf("%d/%d", p.correct, p.rework)
	if phase == "unsupported" {
		quality = "—"
	}
	fmt.Fprintf(out, "| %s | %s | %s | %d/%d | %s | %d/%d/%d/%d | %d (%d) | %d/%d | %d | %s | %d/%.2f/%d | %d |\n",
		cell, length, phase, p.attempted, p.planned, quality, p.answer.calls, p.keys, p.exact, p.local,
		p.errors, p.deferred, p.withheld, p.missing, p.unknown(), p.answer, p.queueMS, p.waitMS, p.elapsedMS, p.prepareNS)
}

func validIntentOutcome(c example, r row, runs map[string]row) bool {
	if !r.correct(c) {
		return false
	}
	if r.Route == "decline" {
		return r.Reason == "abstained" && !r.Recorded && !r.Generated
	}
	if !r.Recorded {
		return false
	}
	switch r.Phase {
	case "exact":
		return exactReplay(runs["positive"], r)
	case "fresh_exact":
		return exactReplay(runs["fresh"], r)
	case "positive":
		if r.Route == "key" {
			return verifiedIntentKey(runs["source"], r)
		}
	}
	return r.Route == "fresh" && r.Generated && r.Input != nil && r.OutputTokens != nil
}

type intentComparison struct {
	planned, valid   int
	source, key, raw intentCost
}

func (p *intentComparison) add(c example, runs map[string]row, full bool) {
	p.planned++
	ok := true
	for _, phase := range bodyPhases {
		if phase == "unsupported" || (!full && phase != "source" && phase != "positive" && phase != "fresh") {
			continue
		}
		r := runs[phase]
		if !validIntentOutcome(c, r, runs) {
			ok = false
		}
		// Include all failed work. The common source is physically observed
		// once and included in each counterfactual workflow total.
		if phase == "source" {
			p.source.add(r, c)
		}
		if phase == "source" || dependentPhase(phase) {
			p.key.add(r, c)
		}
		if phase == "source" || strings.HasPrefix(phase, "fresh") {
			p.raw.add(r, c)
		}
	}
	if ok {
		p.valid++
	}
}

func (p *intentComparison) write(out io.Writer, cell, length, cohort string) bool {
	s, k, r := p.source, p.key, p.raw
	test := "undefined"
	if p.valid == p.planned && k.unknown()+r.unknown() == 0 {
		test = "no"
		if k.answer.in < r.answer.in && k.answer.out <= r.answer.out {
			test = "yes"
		}
	}
	fmt.Fprintf(out, "| %s | %s | %s | %d/%d | %s | %s | %s | %d/%d | %d/%d/%d | %d/%d/%d | %s |\n",
		cell, length, cohort, p.valid, p.planned, s.answer, k.answer, r.answer, k.unknown(), r.unknown(),
		s.elapsedMS, k.elapsedMS, r.elapsedMS, s.prepareNS, k.prepareNS, r.prepareNS, test)
	return test == "yes"
}

type intentLength struct {
	phases     map[string]*intentCost
	first, mix intentComparison
}

func intentReport(out io.Writer, cs []example, e evidence) error {
	var summary, quality, routing, comparison, detail strings.Builder
	fmt.Fprintln(&summary, `# Canonical question keys

Profiles repeat the same synthetic topics on one host. The row checks require complete observations, correct outcomes, verified exact repeats, safe controls, known usage, at least ten verified paraphrase hits out of twelve and both token comparisons at both lengths. Independent adversarial screening and review remain separate. This report cannot authorize promotion or establish general savings.

| Profile | Row checks | Wall ms | Attempts / plan | Correct / rework | Key hits / plan | Exact key / raw | Errors (deferred) | Withheld / unattempted | Unknowns |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|`)
	fmt.Fprintln(&quality, `
## Outcome quality

N is the plan for each phase. Correct counts follow source, paraphrase, repeat, changed, ambiguous and unanswerable order. Raw wording omits the shared source. Only explicit declines are correct for the last two. Declines include mistaken refusals. Rework means a completed quality failure. Controls test corrupted sources. Deferrals are included in errors.

| Profile | Family | N | Correct key | Correct raw | Declines / malformed | Controls rejected / unsafe | Rework | Errors (deferred) | Withheld / unattempted | Unknowns |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|`)
	fmt.Fprintln(&routing, `
## Reuse across different wordings

Four targets per record cover paraphrases, changes, ambiguous and unanswerable requests. Hits require the correct paraphrase to replay the source job without new model work. Other key returns include false or unverified answers, even when accounting subsequently failed. Precision divides hits by key returns, recall by planned paraphrases, and coverage divides all key returns by all planned targets. Percentages include descriptive 95% Wilson intervals. Local declines bypass the broker. Ordinary repeats are separate.

| Profile | Family | Hits | Other key returns | Generations | Local declines | Precision | Recall | Coverage |
|---|---|---:|---:|---:|---:|---:|---:|---:|`)
	fmt.Fprintln(&comparison, `
## First paraphrase and full mix

First compares one paraphrase per arm. Mix includes that request, its measured exact repeat, the changed request and both required declines. Each arm includes the common source once. Source is also shown separately. Totals include failed work, even outside the valid pair count. The token test requires every pair and lower Qwen input with no output increase. Missing work or unknown usage leaves the comparison undefined. All token columns give known input/output. No embeddings or model verifier are used.

| Profile | Length | Cohort | Valid / plan | Source | Key total | Raw total | Unknown key / raw | Service ms source / key / raw | Preparation ns source / key / raw | Token test |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|---:|`)
	fmt.Fprintln(&detail, `
## Observed work by phase

All rows contribute once, including the separate corrupted-source controls. Unknowns count missing usage measurements. Queue precedes service. Admission wait and measured request preparation are part of service. Worker clocks may overlap. Service is measured in whole milliseconds per row. Preparation excludes one-time vocabulary authoring and compilation.

| Profile | Length | Phase | Attempts / plan | Correct / rework | Generated / key / exact / local decline | Errors (deferred) | Withheld / unattempted | Unknowns | Qwen in/out | Queue / wait / service ms | Prepare ns |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|`)

	for i, cell := range cells {
		var order []string
		all := &intentQuality{}
		families := map[string]*intentQuality{"all": all}
		lengths := map[string]*intentLength{}
		for j, c := range cs {
			if families[c.Family] == nil {
				families[c.Family] = &intentQuality{}
				order = append(order, c.Family)
			}
			g := lengths[c.Length]
			if g == nil {
				g = &intentLength{phases: map[string]*intentCost{}}
				for _, phase := range bodyPhases {
					g.phases[phase] = &intentCost{}
				}
				lengths[c.Length] = g
			}
			base := (i*len(cs) + j) * len(bodyPhases)
			runs := map[string]row{}
			for k, phase := range bodyPhases {
				r := e.Rows[base+k]
				runs[phase] = r
				g.phases[phase].add(r, c)
			}
			all.add(c, runs)
			families[c.Family].add(c, runs)
			g.first.add(c, runs, false)
			g.mix.add(c, runs, true)
		}
		for _, family := range append(order, "all") {
			families[family].write(&quality, &routing, cell, family)
		}
		tests := 0
		for _, length := range []string{"short", "long"} {
			g := lengths[length]
			if g == nil {
				continue
			}
			if g.first.write(&comparison, cell, length, "First") {
				tests++
			}
			if g.mix.write(&comparison, cell, length, "Mix") {
				tests++
			}
			for _, phase := range bodyPhases {
				g.phases[phase].write(&detail, cell, length, phase)
			}
		}
		q := all.quality
		p := q.total
		wall, checks := "—", "blocked"
		if ms, ok := e.Wall[cell]; ok {
			wall = fmt.Sprint(ms)
			if tests == 4 && q.cases == 12 && q.controls == q.cases && all.verified >= 10 && all.returns == all.verified && p.unknown() == 0 {
				checks = "met"
			}
		}
		fmt.Fprintf(&summary, "| %s | %s | %s | %d/%d | %d/%d | %d/%d | %d/%d | %d (%d) | %d/%d | %d |\n",
			cell, checks, wall, p.attempted, p.planned, p.correct, p.rework, all.verified, q.cases, q.exact, q.freshExact,
			p.errors, p.deferred, p.withheld, p.missing, p.unknown())
	}
	_, err := io.WriteString(out, summary.String()+quality.String()+routing.String()+comparison.String()+detail.String())
	return err
}
