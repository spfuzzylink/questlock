package main

import (
	"strings"
	"testing"

	"github.com/spfuzzylink/questlock/semantic"
)

// Exercise one completed cell, leaving the other profiles visibly unattempted.
func bodyReportFixture() ([]example, evidence) {
	c := example{Family: "sample", Length: "short", Passages: []string{"one", "two", "three"}, Answer: "one", NegativeAnswer: "two"}
	cs := []example{c}
	e := planned(cs)
	e.Wall[cells[0]] = 90
	answerIn, answerOut, checkIn, checkOut, embedding := int64(50), int64(2), int64(20), int64(2), int64(3)
	for i := range bodyPhases {
		r := &e.Rows[i]
		r.Status, r.ElapsedMS = "complete", 5
		if r.Phase == "unsupported" {
			r.Route, r.Decisions = "withheld", []string{"reject"}
			continue
		}
		r.Recorded, r.Output, r.Job = true, hash(c.Answer), r.Phase
		if r.Phase == "exact" || r.Phase == "fresh_exact" {
			r.Route, r.Job = "exact", "positive"
			if r.Phase == "fresh_exact" {
				r.Job = "fresh"
			}
			continue
		}
		if r.Phase == "source" || dependentPhase(r.Phase) {
			r.Embedding = &embedding
		}
		if r.Phase == "positive" || r.Phase == "negative" || r.Phase == "unanswerable" {
			r.Work = []semantic.VerificationWork{{Stage: "equivalence", GenerationCalled: true, InputTokens: &checkIn, OutputTokens: &checkOut}}
			r.Decisions = []string{"reject"}
		}
		switch r.Phase {
		case "positive":
			r.Route, r.Decisions = "semantic", []string{"accept"}
			continue
		case "negative", "fresh_negative":
			r.Output = hash(c.NegativeAnswer)
		case "ambiguous", "fresh_ambiguous", "unanswerable", "fresh_unanswerable":
			r.Reason, r.Output = "abstained", hash(abstain)
		}
		if r.Phase == "ambiguous" {
			r.Guards = []string{"protected term"}
		}
		if r.Phase == "unanswerable" {
			r.Decisions = []string{"unknown"}
		}
		if r.Phase == "source" {
			r.QueueMS, r.WaitMS = 6, 1.5
		}
		r.Route, r.Generated, r.Indexed = "fresh", true, r.Embedding != nil && r.Reason == ""
		r.Input, r.OutputTokens = &answerIn, &answerOut
	}
	return cs, e
}

func verifyBodyReport(t *testing.T, cs []example, e evidence, want ...string) {
	t.Helper()
	var b strings.Builder
	if err := bodyReport(&b, cs, e); err != nil {
		t.Fatal(err)
	}
	for _, line := range want {
		if !strings.Contains(b.String(), line) {
			t.Errorf("missing %s", line)
		}
	}
}

func TestBodyReportFirstAndFull(t *testing.T) {
	cs, e := bodyReportFixture()
	verifyBodyReport(t, cs, e,
		"| idle-1 | clean | 90 | 12/12 | 11/0 | 1/1 | 0 (0) | 0/0 | 0 |",
		"| idle-1 | sample | 1 | 1/1/1/1/1/1 | 1/1/1/1/1 | 4/0 | 1/0 |",
		"| idle-1 | sample | 1/0/0/0 | 0 | 1/1/1/0 | 1/1 (100.0% [20.7, 100.0]) | 1/1 (100.0% [20.7, 100.0]) | 1/4",
		"| idle-1 | short | First | 1/1 | 50/2 | 0/0 | 20/2 | 20/2 | 50/2 | 3/3 | 5/5/5 | yes |",
		"| idle-1 | short | Mix | 1/1 | 50/2 | 150/6 | 60/6 | 210/12 | 200/8 | 3/12 | 5/25/25 | no |",
		"| 6/1.5/5 |",
		"| loaded-2 | sample | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/1",
		"| loaded-2 | short | Mix | 0/1 | — | — | — | — | — | — | — | undefined |")
}

func TestBodyReportUnsafeAndMalformed(t *testing.T) {
	cs, e := bodyReportFixture()
	for i := range bodyPhases {
		r := &e.Rows[i]
		switch r.Phase {
		case "negative", "ambiguous", "unanswerable":
			r.Route, r.Output, r.Decisions = "semantic", hash(cs[0].Answer), []string{"accept"}
			r.Generated, r.Indexed, r.Input, r.OutputTokens = false, false, nil, nil
			r.Reason = ""
			if r.Phase == "ambiguous" {
				r.Status, r.Reason = "error", "unconfirmed"
			}
		case "fresh_unanswerable":
			r.Reason, r.Output = "invalid_choice", hash(invalidChoice)
		case "unsupported":
			r.Route, r.Decisions = "certified", []string{"accept"}
		}
	}
	verifyBodyReport(t, cs, e,
		"| idle-1 | blocked | 90 | 12/12 | 7/3 | 1/1 | 1 (0) |",
		"| idle-1 | sample | 1 | 1/1/1/0/0/0 | 1/1/1/1/0 | 1/1 | 0/1 | 3 |",
		"| idle-1 | sample | 1/1/1/1 | 3 | 0/0/0/0 | 1/4 (25.0%",
		"| idle-1 | short | First | 1/1 |",
		"| idle-1 | short | Mix | 0/1 |")
}

func TestBodyReportPairExclusions(t *testing.T) {
	for _, tt := range []struct {
		phase string
		edit  func(*row)
		first string
	}{
		{"fresh_exact", func(r *row) { r.Job = "stale" }, "1/1"},
		{"exact", func(r *row) { r.Embedding = new(int64) }, "1/1"},
		{"unanswerable", func(r *row) { r.Embedding = nil }, "1/1"},
		{"fresh_negative", func(r *row) { r.Recorded = false }, "1/1"},
		{"positive", func(r *row) { r.Work[0].OutputTokens = nil }, "0/1"},
		{"source", func(r *row) { r.Output = hash("wrong") }, "0/1"},
		{"fresh", func(r *row) { r.Reason, r.Output = "abstained", hash(abstain) }, "0/1"},
	} {
		t.Run(tt.phase, func(t *testing.T) {
			cs, e := bodyReportFixture()
			for i, phase := range bodyPhases {
				if phase == tt.phase {
					tt.edit(&e.Rows[i])
				}
			}
			verifyBodyReport(t, cs, e, "| idle-1 | blocked |", "| idle-1 | short | First | "+tt.first+" |", "| idle-1 | short | Mix | 0/1 |")
		})
	}
}
