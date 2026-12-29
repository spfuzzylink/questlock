package main

import (
	"strings"
	"testing"

	"github.com/spfuzzylink/questlock/semantic"
)

func TestSelectorReportMatched(t *testing.T) {
	cs := []example{
		{Family: "hit", Length: "short", Answer: "A", NegativeAnswer: "B"},
		{Family: "miss", Length: "short", Answer: "A", NegativeAnswer: "B"},
		{Family: "failed", Length: "short", Answer: "A", NegativeAnswer: "B"},
		{Family: "unknown", Length: "long", Answer: "A", NegativeAnswer: "B"},
	}
	e := planned(cs)
	e.Wall["idle-1"] = 120
	generate := func(r *row, in, out int64) {
		r.Route, r.Generated, r.Input, r.OutputTokens = "fresh", true, &in, &out
	}
	source, wording, negative := int64(7), int64(4), int64(3)
	in, out := int64(8), int64(1)
	for i := range e.Rows {
		r := &e.Rows[i]
		if r.Cell != "idle-1" {
			continue
		}
		c := cs[i/len(phases)]
		r.Status, r.Output, r.Job, r.Recorded = "complete", hash(c.Answer), r.Phase, true
		switch r.Phase {
		case "source":
			r.Indexed, r.Embedding = true, &source
			generate(r, 100, 6)
		case "positive", "negative":
			r.Work = []semantic.VerificationWork{{Stage: "equivalence", GenerationCalled: true, InputTokens: &in, OutputTokens: &out}}
			r.Route, r.Embedding, r.Decisions = "semantic", &wording, []string{"accept"}
			if r.Phase == "negative" {
				r.Indexed, r.Embedding, r.Decisions, r.Output = true, &negative, []string{"reject"}, hash(c.NegativeAnswer)
				generate(r, 20, 3)
			} else if c.Family == "miss" {
				r.Indexed, r.Decisions = true, []string{"reject"}
				generate(r, 10, 2)
			}
		case "exact":
			r.Job, r.Route = "positive", "exact"
		case "fresh":
			generate(r, 10, 2)
		case "fresh_repeat":
			generate(r, 11, 3)
			if c.Family == "failed" {
				r.Output = hash("wrong")
			}
			if c.Family == "unknown" {
				r.Status, r.Input = "error", nil
			}
		case "unsupported":
			r.Output, r.Job, r.Recorded, r.Route, r.Decisions = "", "", false, "withheld", []string{"reject"}
		}
	}
	var b strings.Builder
	if err := selectorReport(&b, cs, e); err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{
		"## Semantic routing",
		"## Observed work by phase",
		// One semantic hit and one miss. The miss pays both selection calls.
		"| idle-1 | short | 2/3 | 1/1 | 26/4 | 20/4 | 26/4 | 42/10 | 20/4 | 14/8 |",
		"| idle-1 | long | 0/1 | — | — | — | — | — | — | — |",
		"| loaded-2 | short | 0/3 | — | — | — | — | — | — | — |",
		// Negatives retain the costs of the cases excluded from matching.
		"| idle-1 | short | 3/3 | 3 | 3 | 24/3 | 3 | 60/9 | 9 | 0 |",
		"| idle-1 | long | 1/1 | 1 | 1 | 8/1 | 1 | 20/3 | 3 | 0 |",
	} {
		if !strings.Contains(b.String(), line) {
			t.Errorf("missing %s", line)
		}
	}
}

func TestSelectorReportUnknownNegative(t *testing.T) {
	cs := []example{{Family: "missing", Length: "long"}}
	e := planned(cs)
	for i := range e.Rows {
		r := &e.Rows[i]
		if r.Cell == "idle-1" && r.Phase == "negative" {
			r.Status = "error"
			r.Work = []semantic.VerificationWork{{Stage: "equivalence", GenerationCalled: true}}
		}
	}
	var b strings.Builder
	if err := selectorReport(&b, cs, e); err != nil {
		t.Fatal(err)
	}
	// Both the verifier and the embedding lack usage, and no answer was served.
	if !strings.Contains(b.String(), "| idle-1 | long | 1/1 | 0 | 1 | 0/0 | 0 | 0/0 | 0 | 2 |") {
		t.Fatal("failed negative lost its unknown work")
	}
}
