package main

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/spfuzzylink/questlock/examples/reuse-qualification/passage"
)

func TestBoundScreen(t *testing.T) {
	checkLayout(t, boundTopics, boundTopicsPin, boundLabels, boundQueriesPin)
}

// Independently exercise construction and every direct decision. These
// checks and labels never enter either broker request. Repeated lookups
// are new Go calls, not inferred model-cache hits.
func TestBoundDirect(t *testing.T) {
	cs, err := boundCases()
	if err != nil {
		t.Fatal(err)
	}
	var topics []topicRecord
	var labels []layoutLabel
	if json.Unmarshal(boundTopics, &topics) != nil || json.Unmarshal(boundLabels, &labels) != nil {
		t.Fatal("missing reference")
	}
	for i, c := range cs {
		r := topics[i]
		start := time.Now()
		index, err := passage.BindReviewed(r.Definition, r.Passages, r.Kind == "format")
		build := time.Since(start)
		if err != nil {
			t.Fatal(c.id(), err)
		}
		inputs := append([]string{c.Source, c.Positive, c.Positive, c.Negative, c.Ambiguous, c.Unanswerable}, labels[i].Adversarial...)
		var elapsed time.Duration
		for j, input := range inputs {
			start = time.Now()
			text, decision := index.Lookup(input)
			elapsed += time.Since(start)
			want := ""
			switch j {
			case 0, 1, 2:
				want = c.Answer
			case 3:
				want = c.NegativeAnswer
			}
			if text != want || (decision.Status == "matched") != (want != "") || text == c.Unsupported {
				t.Errorf("direct %s request %d failed: %s", c.id(), j, decision.Status)
			}
		}
		if index.Verify(c.Source, c.Unsupported) || !index.Verify(c.Source, c.Answer) || index.Verify(c.Negative, c.Answer) {
			t.Errorf("%s failed answer control", c.id())
		}
		t.Logf("%s | %d | %d | %s", c.id(), build.Nanoseconds(), elapsed.Nanoseconds(), index.Revision())
	}
}
