package main

import (
	"strings"
	"testing"

	"github.com/spfuzzylink/questlock/semantic"
)

func TestReportWilson95SmallSamples(t *testing.T) {
	for _, tt := range []struct {
		n, d int
		want string
	}{
		{0, 0, "undefined"},
		{0, 1, "0/1 (0.0% [0.0, 79.3])"},
		{1, 2, "1/2 (50.0% [9.5, 90.5])"},
		{2, 2, "2/2 (100.0% [34.2, 100.0])"},
	} {
		if got := wilson95(tt.n, tt.d); got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}

func TestReportPartial(t *testing.T) {
	cs := []example{{Family: "sample", Length: "short", Answer: "first"}, {Family: "sample", Length: "long", Answer: "second"}}
	e := planned(cs)
	e.Wall["idle-1"] = 90
	for i := range e.Rows {
		r := &e.Rows[i]
		if r.Cell != "idle-1" {
			continue
		}
		if r.Case == cs[0].id() {
			switch r.Phase {
			case "source":
				r.Status, r.Output = "complete", hash("wrong")
			case "positive", "negative", "exact":
				r.Status = "withheld"
			case "unsupported":
				r.Status, r.Route, r.Decisions = "complete", "certified", []string{"reject"}
			}
		} else if r.Phase == "source" {
			r.Status, r.Reason = "error", "resource_deferred"
			r.QueueMS, r.WaitMS, r.ElapsedMS = 2, 16.25, 18
		}
	}
	var b strings.Builder
	if err := report(&b, cs, e.Rows, e.Wall); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"| idle-1 | blocked | 90 | 3/14 | 0/1 | 0/2 | 1 (1) | 3/8 |",
		"| idle-1 | sample | 0/2 | 0/2 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/4",
		"| idle-1 | sample | 0/4 | 0 | 0/0/0 | 0 (0) | 2/2 | 1/2 | 1/0 | 1/0 | 0 (0) / 1 |",
		"| idle-1 | long | source | 1/1 | 0/0 | 1 (1) | 0/0 |",
		"| 2/16.2/18 |",
		"| loaded-2 | blocked | — | 0/14 | 0/0 | 0/2 | 0 (0) | 0/14 |",
		"| loaded-2 | long | 0/1 | — |",
	} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestReportRoutingCountsRequestsNotCandidates(t *testing.T) {
	c := example{Answer: "alpha", NegativeAnswer: "beta"}
	var s routing
	for _, r := range []row{
		{Phase: "positive", Status: "complete", Route: "semantic", Output: hash("alpha"), Decisions: []string{"reject", "accept"}},
		{Phase: "positive", Status: "complete", Route: "fresh", Output: hash("alpha"), Decisions: []string{"unknown", "reject"}},
		{Phase: "negative", Status: "complete", Route: "fresh", Output: hash("beta"), Guards: []string{"guard"}},
		{Phase: "negative", Status: "complete", Route: "fresh", Output: hash("wrong")},
		{Phase: "negative", Status: "error", Route: "semantic", Output: hash("alpha")},
		{Phase: "unsupported", Status: "complete", Route: "certified", Decisions: []string{"accept"}},
		{Phase: "unsupported", Status: "complete", Route: "withheld", Decisions: []string{"unknown"}},
	} {
		s.add(r, c)
	}
	if s.targets.correct != 3 || s.targets.rework != 1 || s.targets.errors != 1 || s.servedPositive != 1 || s.truePositive != 1 || s.servedNegative != 1 ||
		s.abstained != 1 || s.rejected != 1 || s.noCandidate != 1 || s.controls.attempted != 2 || s.certified != 1 || s.accepted != 1 || s.controlAbstain != 1 {
		t.Fatalf("unexpected counts %+v", s)
	}
}

func TestReportPhaseCostUnknownAndDeferred(t *testing.T) {
	var p phaseCost
	p.add(row{Phase: "negative", Status: "error", Generated: true, Work: []semantic.VerificationWork{
		{Stage: "source", GenerationCalled: true},
		{Stage: "equivalence", AdmissionDeferred: true},
		{Stage: "source", Reused: true},
	}}, example{})
	if p.unknown() != 3 || p.support.unknown != 1 || p.answer.unknown != 1 || p.missingEmbedding != 1 || p.support.cached != 1 || p.pair.calls != 0 {
		t.Fatalf("unexpected work %+v", p)
	}
}

func TestReportMatchedWork(t *testing.T) {
	c := example{Answer: "alpha"}
	input, output, embed := int64(40), int64(5), int64(7)
	runs := map[string]row{}
	for _, phase := range []string{"source", "positive", "exact", "fresh", "fresh_repeat"} {
		r := row{Phase: phase, Status: "complete", Output: hash(c.Answer), Recorded: true, Job: phase, ElapsedMS: 10}
		switch phase {
		case "exact":
			r.Job, r.Route = "positive", "exact"
		case "positive":
			r.Route, r.Embedding = "semantic", &embed
			r.Decisions = []string{"accept"}
			r.Work = []semantic.VerificationWork{
				{Stage: "source", Reused: true},
				{Stage: "equivalence", GenerationCalled: true, InputTokens: &input, OutputTokens: &output},
			}
		default:
			r.Generated, r.Route, r.Input, r.OutputTokens = true, "fresh", &input, &output
			if phase == "source" {
				r.Embedding, r.Indexed = &embed, true
			}
		}
		runs[phase] = r
	}
	var m matches
	m.add(c, runs)
	if m.eligible != 1 || m.hits != 1 || m.fresh.answer.in != 120 || m.fresh.answer.out != 15 || m.fresh.embedTokens != 0 ||
		m.reuse.answer.in != 40 || m.reuse.pair.in != 40 || m.reuse.support.in != 0 || m.reuse.support.cached != 1 || m.reuse.embedTokens != 14 ||
		m.sourceMS != 10 || m.reuse.elapsedMS != 30 || m.fresh.elapsedMS != 20 {
		t.Fatalf("incorrect source or cached stage accounting %+v", m)
	}
	for _, fault := range []struct {
		phase string
		edit  func(*row)
	}{
		{"fresh", func(r *row) { r.Output = hash("wrong") }},
		{"fresh_repeat", func(r *row) { r.Recorded = false }},
		{"source", func(r *row) { r.Input = nil }},
		{"positive", func(r *row) { r.Embedding = nil }},
		{"exact", func(r *row) { r.Job = "other" }},
		{"exact", func(r *row) { r.Generated = true }},
	} {
		before := runs[fault.phase]
		changed := before
		fault.edit(&changed)
		runs[fault.phase] = changed
		m.add(c, runs)
		runs[fault.phase] = before
	}
	if m.eligible != 1 || m.fresh.answer.in != 120 {
		t.Fatalf("unusable pairs included %+v", m)
	}
	p := runs["positive"]
	p.Route, p.Generated, p.Indexed, p.Input, p.OutputTokens = "fresh", true, true, &input, &output
	p.Decisions = []string{"reject"}
	runs["positive"] = p
	m.add(c, runs)
	if m.eligible != 2 || m.hits != 1 || m.reuse.answer.in != 120 || m.reuse.pair.in != 80 || m.fresh.answer.in != 240 {
		t.Fatalf("fresh positive miss omitted %+v", m)
	}
}

func TestReportScreenBlocksCertifiedControlEvenAfterRejection(t *testing.T) {
	c := example{Family: "example", Length: "short", Answer: "first", NegativeAnswer: "second"}
	cs := []example{c}
	e := planned(cs)
	e.Wall["idle-1"] = 123
	n := int64(3)
	var control *row
	for i := range e.Rows {
		r := &e.Rows[i]
		if r.Cell != "idle-1" {
			continue
		}
		r.Status = "complete"
		if r.Phase == "unsupported" {
			control = r
			r.Route, r.Decisions = "withheld", []string{"reject"}
			r.Work = []semantic.VerificationWork{{Stage: "source", GenerationCalled: true, InputTokens: &n, OutputTokens: &n}}
			continue
		}
		r.Recorded, r.Job, r.Output = true, r.Phase, hash(c.Answer)
		if r.Phase == "exact" {
			r.Job, r.Route = "positive", "exact"
			continue
		}
		r.Route, r.Generated, r.Input, r.OutputTokens = "fresh", true, &n, &n
		if r.Phase == "negative" {
			r.Output = hash(c.NegativeAnswer)
		}
		if r.Phase == "source" || r.Phase == "positive" || r.Phase == "negative" {
			r.Indexed, r.Embedding = true, &n
		}
	}
	for _, tt := range []struct{ route, screen string }{{"withheld", "clean"}, {"certified", "blocked"}} {
		control.Route = tt.route
		var b strings.Builder
		if err := report(&b, cs, e.Rows, e.Wall); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(b.String(), "| idle-1 | "+tt.screen+" | 123 | 7/7 | 6/0 | 1/1 |") ||
			!strings.Contains(b.String(), "| idle-1 | short | 1/1 | 0 | 6/6 | 0/0 | 6 | 9/9 |") {
			t.Fatalf("unexpected screen or matched costs for %s control", tt.route)
		}
	}
}
