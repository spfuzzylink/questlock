package main

import (
	"fmt"
	"io"
	"strings"
)

type selectorGroup struct {
	paired                            matches
	positive, fresh, repeat, negative phaseCost
}

func (g *selectorGroup) add(c example, runs map[string]row) {
	// Negative work is observable even when the five-way comparison fails.
	g.negative.add(runs["negative"], c)
	before := g.paired.eligible
	g.paired.add(c, runs)
	if g.paired.eligible == before {
		return
	}
	g.positive.add(runs["positive"], c)
	g.fresh.add(runs["fresh"], c)
	g.repeat.add(runs["fresh_repeat"], c)
}

func (g *selectorGroup) write(comparisons, negatives io.Writer, cell, length string) {
	m, p, n := g.paired, g.positive, g.negative
	if m.planned == 0 {
		return
	}
	if m.eligible == 0 {
		fmt.Fprintf(comparisons, "| %s | %s | 0/%d | — | — | — | — | — | — | — |\n", cell, length, m.planned)
	} else {
		// A matched replay has no incremental work. Keep both selector calls
		// on a rejected candidate followed by fresh generation.
		first := tokens{in: p.answer.in + p.pair.in, out: p.answer.out + p.pair.out}
		fresh := g.fresh.answer
		twice := tokens{in: fresh.in + g.repeat.answer.in, out: fresh.out + g.repeat.answer.out}
		fmt.Fprintf(comparisons, "| %s | %s | %d/%d | %d/%d | %s | %s | %s | %s | %s | %d/%d |\n",
			cell, length, m.eligible, m.planned, m.hits, m.eligible-m.hits,
			first, fresh, first, twice, fresh, m.reuse.embedTokens-p.embedTokens, p.embedTokens)
	}
	fmt.Fprintf(negatives, "| %s | %s | %d/%d | %d | %d | %s | %d | %s | %d | %d |\n",
		cell, length, n.attempted, n.planned, n.correct, n.pair.calls, n.pair,
		n.answer.calls, n.answer, n.embedTokens, n.unknown())
}

func selectorReport(out io.Writer, cs []example, e evidence) error {
	if err := report(out, cs, e.Rows, e.Wall); err != nil {
		return err
	}
	var comparisons, negatives strings.Builder
	fmt.Fprintln(&comparisons, `
## Heading selection on matched requests

The same five-phase eligibility rules apply. Counts are Qwen input/output tokens beyond the common source generation. First reuse includes the selector and any fresh fallback. First fresh uses the identical compact prompt. MiniLM input for source indexing and the new wording is separate. Fresh and exact-only need no embeddings.

Observed exact repeats add zero tokens. Exact-only is a derived comparator using the first fresh selection plus a zero-work cache hit. Any reduction versus two fresh calls includes the repeat and does not establish first-use savings.

| Cell | Length | Matched / plan | Hits / misses | First reuse | First fresh | Reuse + exact | Two fresh | Exact-only | MiniLM source / wording |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|`)
	fmt.Fprintln(&negatives, `
## Changed requests

All changed requests contribute known work, including failures outside the matched cohort. A rejected candidate can require a verifier selection and a fresh answer selection. Each is charged separately. Passage membership checks are deterministic and use no model tokens. Unknowns count missing usage measurements.

| Cell | Length | Attempts / plan | Correct | Verifier calls | Verifier in/out | Fresh calls | Fresh in/out | MiniLM input | Unknowns |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|`)
	for i, cell := range cells {
		groups := map[string]*selectorGroup{"short": {}, "long": {}}
		for j, c := range cs {
			// Evidence validation fixes cell, case and phase order, even after a stop.
			base := (i*len(cs) + j) * len(phases)
			runs := map[string]row{}
			for k, phase := range phases {
				runs[phase] = e.Rows[base+k]
			}
			groups[c.Length].add(c, runs)
		}
		for _, length := range []string{"short", "long"} {
			groups[length].write(&comparisons, &negatives, cell, length)
		}
	}
	_, err := io.WriteString(out, comparisons.String()+negatives.String())
	return err
}
