package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/spfuzzylink/questlock/questions"
)

// Complete one profile with a shared source, three model calls beyond that
// source across both arms, four local declines and a corrupt-source control.
func intentReportFixture() ([]example, evidence) {
	var cs []example
	for i := range 6 {
		for _, length := range []string{"short", "long"} {
			cs = append(cs, example{Family: fmt.Sprintf("test%d", i), Length: length, topic: &questions.Topic{},
				Passages: []string{"one", "two", "three"}, Answer: "one", NegativeAnswer: "two"})
		}
	}
	e := planned(cs)
	e.Wall["idle-1"] = 1000
	in, out := int64(50), int64(2)
	for i := range e.Rows {
		r := &e.Rows[i]
		if r.Cell != "idle-1" {
			continue
		}
		r.Status, r.ElapsedMS = "complete", 5
		if r.Phase == "unsupported" {
			r.Route, r.Decisions = "withheld", []string{"reject"}
			continue
		}
		r.PrepareNS = 100
		job := r.Case + "/"
		r.Job, r.Output, r.Recorded = job+r.Phase, hash("one"), true
		switch r.Phase {
		case "positive":
			r.Route, r.Job = "key", job+"source"
		case "exact":
			r.Route, r.Job = "exact", job+"source"
		case "fresh_exact":
			r.Route, r.Job = "exact", job+"fresh"
		case "ambiguous", "fresh_ambiguous", "unanswerable", "fresh_unanswerable":
			r.Route, r.Reason, r.Output = "decline", "abstained", hash(abstain)
			r.Job, r.Recorded = "", false
		default:
			r.Route, r.Generated, r.Input, r.OutputTokens = "fresh", true, &in, &out
			if r.Phase == "source" {
				r.QueueMS, r.WaitMS = 4, 1.25
			}
			if strings.HasSuffix(r.Phase, "negative") {
				r.Output = hash("two")
			}
		}
	}
	return cs, e
}

func checkIntentReport(t *testing.T, cs []example, e evidence, want ...string) {
	t.Helper()
	var b strings.Builder
	if err := intentReport(&b, cs, e); err != nil {
		t.Fatal(err)
	}
	for _, line := range want {
		if !strings.Contains(b.String(), line) {
			t.Errorf("missing %s", line)
		}
	}
}

func TestIntentReportMatchedCosts(t *testing.T) {
	cs, e := intentReportFixture()
	checkIntentReport(t, cs, e,
		"| idle-1 | met | 1000 | 144/144 | 132/0 | 12/12 | 12/12 | 0 (0) | 0/0 | 0 |",
		"| idle-1 | test0 | 2 | 2/2/2/2/2/2 | 2/2/2/2/2 | 8/0 | 2/0 |",
		"| idle-1 | test0 | 2 | 0 | 2 | 4 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/8",
		"| idle-1 | short | First | 6/6 | 300/12 | 300/12 | 600/24 | 0/0 | 30/60/60 | 600/1200/1200 | yes |",
		"| idle-1 | long | Mix | 6/6 | 300/12 | 600/24 | 900/36 | 0/0 | 30/180/180 | 600/3600/3600 | yes |",
		"| idle-1 | short | source | 6/6 | 6/0 | 6/0/0/0 | 0 (0) | 0/0 | 0 | 300/12 | 24/7.50/30 | 600 |",
		"| loaded-2 | all | 0 | 0 | 0 | 0 | undefined | 0/12",
		"| loaded-2 | blocked | — | 0/144 | 0/0 | 0/12 | 0/0 | 0 (0) | 0/144 | 0 |")
}

func TestIntentReportErrorsAndFalseReturn(t *testing.T) {
	cs, e := intentReportFixture()
	for i, phase := range bodyPhases {
		r := &e.Rows[i]
		switch phase {
		case "ambiguous":
			r.Status, r.Reason, r.Route, r.Output = "error", "unconfirmed", "key", hash("one")
		case "negative":
			r.Status, r.Reason = "error", "unconfirmed"
		case "fresh_negative":
			r.Status, r.Reason, r.Input, r.OutputTokens = "error", "unconfirmed", nil, nil
		case "fresh_unanswerable":
			r.Route, r.Reason, r.Output = "fresh", "invalid_choice", hash(invalidChoice)
			r.Generated, r.Recorded, r.Input, r.OutputTokens = true, true, e.Rows[0].Input, e.Rows[0].OutputTokens
		}
	}
	checkIntentReport(t, cs, e,
		"| idle-1 | blocked | 1000 | 144/144 | 128/1 | 12/12 | 12/12 | 3 (0) | 0/0 | 1 |",
		"| idle-1 | test0 | 2 | 1 | 2 | 3 | 2/3",
		"| idle-1 | short | First | 6/6 | 300/12 | 300/12 | 600/24 |",
		"| idle-1 | short | Mix | 5/6 | 300/12 | 600/24 | 900/36 | 0/1 | 30/180/180 | 600/3600/3600 | undefined |")
}

func TestIntentReportRequiresActualReplay(t *testing.T) {
	for _, phase := range []string{"positive", "exact", "fresh_exact"} {
		t.Run(phase, func(t *testing.T) {
			cs, e := intentReportFixture()
			for i, name := range bodyPhases {
				if name == phase {
					e.Rows[i].Job = "different"
				}
			}
			checkIntentReport(t, cs, e, "| idle-1 | blocked |", "| idle-1 | short | Mix | 5/6 |")
		})
	}
}
