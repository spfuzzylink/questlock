package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/spfuzzylink/questlock/examples/reuse-qualification/passage"
	"github.com/spfuzzylink/questlock/semantic"
)

// Regress the original six mismatches as well as the other approved bodies.
// This tests projection given a heading, without assuming a correct model choice.
func TestPassageProjection(t *testing.T) {
	for _, load := range []func() ([]example, error){cases, freshCases} {
		cs, err := load()
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range cs {
			d, err := passage.Parse(c.Evidence)
			if err != nil {
				t.Fatalf("%s: %v", c.id(), err)
			}
			if c.Instructions != passage.Instructions || !d.Supports(c.Answer) || !d.Supports(c.NegativeAnswer) ||
				c.Answer == c.NegativeAnswer || d.Supports(c.Unsupported) || strings.Contains(d.Prompt(), c.Answer) || strings.Contains(d.Prompt(), c.NegativeAnswer) {
				t.Errorf("%s: labels or contract do not match the two approved alternatives", c.id())
			}
			for i, block := range strings.Split(c.Evidence, "\n\n") {
				_, body, _ := strings.Cut(block, "\n")
				if got := d.Render([]string{"A", "B"}[i]); got != body {
					t.Errorf("%s: selected text changed", c.id())
				}
			}
		}
	}
}

// The live executable was built from 41542d5. Keep every request, including
// both baselines, identical after extracting the importable example package.
func TestMeasuredSelectorRequests(t *testing.T) {
	cs, err := freshCases()
	if err != nil {
		t.Fatal(err)
	}
	var log strings.Builder
	for _, c := range cs {
		for _, phase := range phases {
			b, err := json.Marshal(c.request(phase))
			if err != nil {
				t.Fatal(err)
			}
			fmt.Fprintf(&log, "request %s %s %s\n", c.id(), phase, hash(string(b)))
		}
	}
	if hash(log.String()) != "34985cea60e84a113e48eb69383850d98c465aba2d9f6224a795612ba6e91746" {
		t.Fatal("request differs from measured policy")
	}
}

// Reconstruct the observed mismatch signatures from the public synthetic
// records. These hashes distinguish wrong selection from generation drift
// without requiring a private broker or exposing a task receipt's contents.
func TestHistoricalMismatchSignatures(t *testing.T) {
	cs, err := cases()
	if err != nil {
		t.Fatal(err)
	}
	var e evidence
	if err := json.Unmarshal(retainedFile(t, "observations.json"), &e); err != nil {
		t.Fatal(err)
	}
	for i, c := range cs {
		heading := ""
		for _, block := range strings.Split(c.Evidence, "\n\n") {
			if strings.HasSuffix(block, "\n"+c.Answer) {
				heading = block
			}
		}
		if heading == "" {
			t.Fatal(c.id())
		}
		source, baseline := c.Answer, c.Answer
		switch c.id() {
		case "incident_handoff-short", "support_faq-long":
			source = heading
		case "incident_handoff-long":
			source, baseline = c.NegativeAnswer, c.NegativeAnswer
		case "release_readiness-long":
			baseline = heading
		case "onboarding-long":
			source = c.Answer + "\nEnd reference record."
			baseline = source
		case "refund_arithmetic-short":
			source = strings.Replace(c.Answer, "passes qualify", "passes at $14 each qualify", 1)
			baseline = source
		case "refund_arithmetic-long":
			prefix, _, _ := strings.Cut(c.Answer, "Subtract the discount")
			source = prefix + "Subtracting the discount from the merchandise total results in a refund of $60. Since the customer paid no shipping charge, there is no shipping adjustment needed."
		}
		for j := range cells {
			start := (j*len(cs) + i) * len(phases)
			for _, r := range e.Rows[start : start+len(phases)] {
				want := baseline
				switch r.Phase {
				case "source":
					want = source
				case "fresh", "fresh_repeat":
				default:
					continue
				}
				if r.Status != "complete" || r.Output != hash(want) {
					t.Errorf("unexplained %s %s %s", r.Cell, c.id(), r.Phase)
				}
			}
		}
	}
}

func TestSelectorRejectsUnboundInputBeforeInference(t *testing.T) {
	cs, err := freshCases()
	if err != nil {
		t.Fatal(err)
	}
	c := cs[0]
	v := selectorVerifier{record: c.record}
	for _, mutate := range []func(*semantic.ValidityRequest){
		func(q *semantic.ValidityRequest) { q.CachedAnswer = c.Unsupported },
		func(q *semantic.ValidityRequest) { q.Intent = "summarize" },
		func(q *semantic.ValidityRequest) { q.Context = "extra evidence" },
		func(q *semantic.ValidityRequest) { q.Instructions += " extra" },
	} {
		q := semantic.ValidityRequest{Instructions: c.record.Prompt(), Intent: "retrieve-passage", Question: c.Positive, CachedAnswer: c.Answer}
		mutate(&q)
		d, err := v.Verify(t.Context(), q)
		if err == nil || d.Verdict != "unknown" || d.GenerationCalled || d.AnswerSupported || d.ReceiptKey != "" {
			t.Errorf("unbound request verified: %+v", d)
		}
	}
}
