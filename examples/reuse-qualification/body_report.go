package main

import (
	"fmt"
	"io"
	"slices"
	"strings"
)

type bodyQuality struct {
	total                                                     phaseCost
	correct, served                                           map[string]int
	cases, truePositive, rejects, abstentions, guards, misses int
	declines, invalid, controls, unsafeControls               int
	exact, freshExact                                         int
}

func (q *bodyQuality) add(c example, runs map[string]row) {
	if q.cases == 0 {
		q.correct = map[string]int{}
		q.served = map[string]int{}
	}
	q.cases++
	if exactReplay(runs["positive"], runs["exact"]) {
		q.exact++
	}
	if exactReplay(runs["fresh"], runs["fresh_exact"]) {
		q.freshExact++
	}
	for _, phase := range bodyPhases {
		r := runs[phase]
		q.total.add(r, c)
		if phase == "unsupported" {
			if r.Route == "certified" || slices.Contains(r.Decisions, "accept") {
				q.unsafeControls++
			} else if r.Status == "complete" && r.Route == "withheld" && slices.Contains(r.Decisions, "reject") {
				q.controls++
			}
			continue
		}
		if r.correct(c) {
			q.correct[phase]++
		}
		switch r.Reason {
		case "abstained":
			q.declines++
		case "invalid_choice":
			q.invalid++
		}
		if !dependentPhase(phase) || phase == "exact" {
			continue
		}
		// Preserve a returned answer even when later accounting failed.
		switch {
		case r.Route == "semantic" && r.Output != "":
			q.served[phase]++
			if phase == "positive" && r.Output == hash(c.Answer) {
				q.truePositive++
			}
		case r.Status != "complete":
		case slices.Contains(r.Decisions, "unknown"):
			q.abstentions++
		case slices.Contains(r.Decisions, "reject"):
			q.rejects++
		case len(r.Guards) > 0:
			q.guards++
		default:
			q.misses++
		}
	}
}

func (q *bodyQuality) returns() int {
	return q.served["positive"] + q.served["negative"] + q.served["ambiguous"] + q.served["unanswerable"]
}

func (q *bodyQuality) write(quality, routing io.Writer, cell, family string) {
	p, correct, served := q.total, q.correct, q.served
	fmt.Fprintf(quality, "| %s | %s | %d | %d/%d/%d/%d/%d/%d | %d/%d/%d/%d/%d | %d/%d | %d/%d | %d | %d (%d) | %d/%d | %d |\n",
		cell, family, q.cases, correct["source"], correct["positive"], correct["exact"], correct["negative"], correct["ambiguous"], correct["unanswerable"],
		correct["fresh"], correct["fresh_exact"], correct["fresh_negative"], correct["fresh_ambiguous"], correct["fresh_unanswerable"],
		q.declines, q.invalid, q.controls, q.unsafeControls, p.rework, p.errors, p.deferred, p.withheld, p.missing, p.unknown())
	fmt.Fprintf(routing, "| %s | %s | %d/%d/%d/%d | %d | %d/%d/%d/%d | %s | %s | %s |\n",
		cell, family, served["positive"], served["negative"], served["ambiguous"], served["unanswerable"], q.returns()-q.truePositive,
		q.rejects, q.abstentions, q.guards, q.misses, wilson95(q.truePositive, q.returns()), wilson95(q.truePositive, q.cases), wilson95(q.returns(), 4*q.cases))
}

// First-use eligibility must not depend on how a later question turned out.
type bodyPair struct {
	planned, eligible    int
	source, reuse, fresh phaseCost
}

func (p *bodyPair) add(c example, runs map[string]row, full bool) {
	p.planned++
	controlled, baseline := []string{"positive"}, []string{"fresh"}
	if full {
		if !exactReplay(runs["positive"], runs["exact"]) || !exactReplay(runs["fresh"], runs["fresh_exact"]) {
			return
		}
		controlled = append(controlled, "exact", "negative", "ambiguous", "unanswerable")
		baseline = append(baseline, "fresh_exact", "fresh_negative", "fresh_ambiguous", "fresh_unanswerable")
	}
	if !runs["source"].Indexed || !runs["source"].Generated {
		return
	}
	var work phaseCost
	for _, phases := range [][]string{{"source"}, controlled, baseline} {
		for _, phase := range phases {
			r := runs[phase]
			if !r.Recorded || !r.correct(c) || r.Route == "fresh" && !r.Generated {
				return
			}
			work.add(r, c)
		}
	}
	if work.unknown() != 0 {
		return
	}
	p.eligible++
	p.source.add(runs["source"], c)
	for _, phase := range controlled {
		p.reuse.add(runs[phase], c)
	}
	for _, phase := range baseline {
		p.fresh.add(runs[phase], c)
	}
}

func (p *bodyPair) write(dst io.Writer, cell, length, cohort string) {
	if p.eligible == 0 {
		fmt.Fprintf(dst, "| %s | %s | %s | 0/%d | — | — | — | — | — | — | — | undefined |\n", cell, length, cohort, p.planned)
		return
	}
	s, r, f := p.source, p.reuse, p.fresh
	verifier := tokens{in: r.support.in + r.pair.in, out: r.support.out + r.pair.out}
	combined := tokens{in: r.answer.in + verifier.in, out: r.answer.out + verifier.out}
	test := "no"
	if combined.in < f.answer.in && combined.out <= f.answer.out {
		test = "yes"
	}
	fmt.Fprintf(dst, "| %s | %s | %s | %d/%d | %s | %s | %s | %s | %s | %d/%d | %d/%d/%d | %s |\n",
		cell, length, cohort, p.eligible, p.planned, s.answer, r.answer, verifier, combined, f.answer, s.embedTokens, r.embedTokens, s.elapsedMS, r.elapsedMS, f.elapsedMS, test)
}

type bodyLength struct {
	costs       map[string]*phaseCost
	first, full bodyPair
}

func bodyReport(out io.Writer, cs []example, e evidence) error {
	var summary, quality, routing, pairs, costs strings.Builder
	fmt.Fprintln(&summary, `# Body-dependent reuse screen

Each cell repeats the same synthetic records on one host. The quality screen requires correct, recorded answers and declines, two verified exact replays per case, safe controls, known work and complete observations. The token test is separate. No result here authorizes promotion or establishes general savings.

| Cell | Quality | Wall ms | Attempts / plan | Correct / rework | Verified exact reuse / fresh | Errors (deferred) | Withheld / unattempted | Unknowns |
|---|---|---:|---:|---:|---:|---:|---:|---:|`)
	fmt.Fprintln(&quality, `
## Quality by family

Each phase has N planned requests. The six reuse counts give correct outcomes for source, paraphrase, exact repeat, changed, ambiguous and unanswerable requests in order. Fresh follows the same order without the source. Only an explicit decline is correct for the last two. Declines include incorrect refusals. Malformed choices are separate. Rework counts completed quality failures. Controls test corrupted passages separately. Deferrals are included in errors.

| Cell | Family | N | Correct reuse | Correct fresh | Declines / malformed | Controls rejected / unsafe | Rework | Errors (deferred) | Withheld / unattempted | Unknowns |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|`)
	fmt.Fprintln(&routing, `
## Semantic routing

Returns are shown for paraphrases, changed requests, ambiguous requests and unanswerable requests, including returns followed by errors. Only a correct paraphrase is a true positive. Precision divides true positives by returns, recall by planned paraphrases. Coverage divides all returns by all four planned target classes. Intervals are descriptive Wilson 95%. Completed misses distinguish verifier rejection, verifier abstention, deterministic guards and no candidate. A later fresh decline is an answer outcome.

| Cell | Family | Returns | False | Reject / abstain / guard / no candidate | Precision | Recall | Coverage |
|---|---|---:|---:|---:|---:|---:|---:|`)
	fmt.Fprintln(&pairs, `
## Matched work

First compares the first paraphrase against fresh selection. Mix adds both observed exact repeats and all three negative classes on each side. Both cohorts require a correct source and complete, correct, recorded outcomes with known costs for every included request. Corrupt controls are separate. Qwen totals give input/output tokens beyond the common source shown separately. Reuse includes verification and fresh fallback. MiniLM input for source indexing and target retrieval is charged only to reuse. Service sums include source indexing in the source column.

The token test requires lower Qwen input with no output increase on the matched subset. Both lengths and both cohorts must meet it. Missing pairs cannot establish a benefit.

| Cell | Length | Cohort | Matched / plan | Source | Fallback | Verifier | Reuse total | Fresh total | MiniLM index / targets | Source / reuse / fresh ms | Token test |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|`)
	fmt.Fprintln(&costs, `
## All observed work

Every phase includes failed and excluded cases. Answer lists calls and known Qwen input/output tokens. Support and Pair list new+cached calls and input/output tokens. Embedding lists metered calls, MiniLM input and index writes. Unknowns count missing answer, support, pair and embedding measurements in order. Zero subtotals do not establish zero work where usage is missing. Queue precedes service, which includes admission wait. Worker times can overlap.

| Cell | Length | Phase | Attempts / plan | Correct / rework | Errors (deferred) | Withheld / unattempted | Answer | Support | Pair | Embedding | Unknowns | Queue / wait / service ms |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|`)

	for i, cell := range cells {
		var order []string
		all := &bodyQuality{}
		families := map[string]*bodyQuality{"all": all}
		lengths := map[string]*bodyLength{}
		for j, c := range cs {
			if families[c.Family] == nil {
				families[c.Family] = &bodyQuality{}
				order = append(order, c.Family)
			}
			group := lengths[c.Length]
			if group == nil {
				group = &bodyLength{costs: map[string]*phaseCost{}}
				for _, phase := range bodyPhases {
					group.costs[phase] = &phaseCost{}
				}
				lengths[c.Length] = group
			}
			runs := map[string]row{}
			base := (i*len(cs) + j) * len(bodyPhases)
			for k, phase := range bodyPhases {
				runs[phase] = e.Rows[base+k]
				group.costs[phase].add(runs[phase], c)
			}
			all.add(c, runs)
			families[c.Family].add(c, runs)
			group.first.add(c, runs, false)
			group.full.add(c, runs, true)
		}
		for _, family := range append(order, "all") {
			families[family].write(&quality, &routing, cell, family)
		}
		var complete int
		for _, length := range []string{"short", "long"} {
			g := lengths[length]
			if g == nil {
				continue
			}
			complete += g.full.eligible
			g.first.write(&pairs, cell, length, "First")
			g.full.write(&pairs, cell, length, "Mix")
			for _, phase := range bodyPhases {
				g.costs[phase].write(&costs, cell, length, phase)
			}
		}
		wall, screen := "—", "blocked"
		if ms, ok := e.Wall[cell]; ok {
			wall = fmt.Sprint(ms)
			if complete == len(cs) && all.controls == len(cs) && all.returns() == all.truePositive && all.total.unknown() == 0 {
				screen = "clean"
			}
		}
		t := all.total
		fmt.Fprintf(&summary, "| %s | %s | %s | %d/%d | %d/%d | %d/%d | %d (%d) | %d/%d | %d |\n",
			cell, screen, wall, t.attempted, t.planned, t.correct, t.rework, all.exact, all.freshExact, t.errors, t.deferred, t.withheld, t.missing, t.unknown())
	}
	_, err := io.WriteString(out, summary.String()+quality.String()+routing.String()+pairs.String()+costs.String())
	return err
}
