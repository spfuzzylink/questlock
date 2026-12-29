package main

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/spfuzzylink/questlock/delegation"
	"github.com/spfuzzylink/questlock/semantic"
)

func TestFrozenSamplingAndMatchedRequests(t *testing.T) {
	cs, err := cases()
	if err != nil {
		t.Fatal(err)
	}
	combinations := map[string]bool{}
	changes := map[string]int{}
	for _, c := range cs {
		if combinations[c.id()] || c.Source == c.Positive || c.Positive == c.Negative || c.Source == c.Negative || !strings.Contains(c.Evidence, c.Answer) || !strings.Contains(c.Evidence, c.NegativeAnswer) || c.Answer == c.NegativeAnswer || c.Unsupported == "" || strings.Contains(c.Evidence, c.Unsupported) {
			t.Fatal(c.id())
		}
		combinations[c.id()] = true
		changes[c.NegativeKind]++
		words := len(strings.Fields(c.Answer))
		if (c.Length == "short" && words > 12) || (c.Length == "long" && words < 55) {
			t.Fatalf("%s %d words", c.id(), words)
		}
		p := c.request("positive")
		if !reflect.DeepEqual(p, c.request("exact")) {
			t.Fatal("repeat changed identity")
		}
		seen := map[string]bool{}
		for _, phase := range []string{"source", "positive", "negative", "fresh", "fresh_repeat"} {
			req := c.request(phase)
			digest := delegation.RequestDigest(req)
			if seen[digest] || !req.TrackOutcome || req.Policy.Escalation != nil || !reflect.DeepEqual(req.Policy, p.Policy) || !reflect.DeepEqual(req.Checks, p.Checks) {
				t.Fatalf("unmatched %s", phase)
			}
			seen[digest] = true
			if strings.HasPrefix(phase, "fresh") {
				req.Spec.Task = p.Spec.Task
				if req.SemanticReuse != nil || !reflect.DeepEqual(req.Spec, p.Spec) {
					t.Fatal("fresh arm receives different prompt or can reuse")
				}
			}
		}
	}
	for _, name := range []string{"broker_lifecycle", "incident_handoff", "release_readiness", "support_faq", "onboarding", "refund_arithmetic"} {
		if !combinations[name+"-short"] || !combinations[name+"-long"] {
			t.Fatal(name)
		}
	}
	if !reflect.DeepEqual(changes, map[string]int{"fact": 3, "format": 3, "scenario": 3, "role": 3}) {
		t.Fatal(changes)
	}
}

func TestPartialEvidenceIsBoundedAndStrict(t *testing.T) {
	cs, err := cases()
	if err != nil {
		t.Fatal(err)
	}
	e := planned(cs)
	e.Wall["idle-1"] = 35000
	r := &e.Rows[0]
	r.Status = "error"
	r.Reason = "resource_deferred"
	r.WaitMS, r.ElapsedMS = 30000, 30010
	data, err := json.Marshal(e)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := decodeEvidence(bytes.NewReader(data), cs); err != nil {
		t.Fatal(err)
	}
	for _, input := range [][]byte{
		data[:len(data)-1], append(bytes.Clone(data), data...),
		bytes.Replace(data, []byte(`"status":"error"`), []byte(`"status":"complete","status":"error"`), 1),
		bytes.Replace(data, []byte(`"reason":"resource_deferred"`), []byte(`"reason":"resource_deferred","generated":true`), 1),
		bytes.Replace(data, []byte(`"elapsed_ms":0,`), nil, 1),
		bytes.Replace(data, []byte("idle-1"), []byte("idle-3"), 1),
		bytes.Replace(data, []byte(workloadHash), []byte(hash("changed")), 1),
		bytes.Replace(data, []byte(`"phase":"exact"`), []byte(`"phase":"positive"`), 1),
		bytes.Repeat([]byte(" "), 4<<20+1),
	} {
		if _, err := decodeEvidence(bytes.NewReader(input), cs); err == nil {
			t.Fatal("accepted ambiguous or incomplete evidence")
		}
	}
}

func TestNoImplicitLiveExecution(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{{"--live"}, {"--live", "relative"}, {"--live", dir}, {"--live", dir, "--repeat"}, {"--live=true", dir}, {"--report", dir}} {
		if run(args) == nil {
			t.Fatal(args)
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) > 0 {
		t.Fatal("existing run directory changed")
	}
}

func TestReceiptAttribution(t *testing.T) {
	n, zero := int64(10), int64(0)
	work := semantic.VerificationWork{
		Stage: "source", GenerationCalled: true, Complete: true, Durable: true,
		InputTokens: &n, OutputTokens: &n, ReceiptKey: "inference/v1/jobs/" + hash("receipt"), OutputSHA256: hash("verdict"),
	}
	r := row{Case: "one", Phase: "positive", Status: "complete", Decisions: []string{"reject"}, Work: []semantic.VerificationWork{work}}
	seen := receipts{}
	if !seen.verify(r) || seen.verify(r) {
		t.Fatal("same work must be charged exactly once")
	}
	r.Phase = "negative"
	work.Reused, work.GenerationCalled = true, false
	work.InputTokens, work.OutputTokens = &zero, &zero
	r.Work[0] = work
	if !seen.verify(r) || (receipts{}).verify(r) {
		t.Fatal("cached receipt needs a preceding charge in this scope")
	}
	r.Case = "another"
	if seen.verify(r) {
		t.Fatal("cross-case receipt")
	}
	r.Case = "one"
	r.Work[0].InputTokens = &n
	if seen.verify(r) {
		t.Fatal("cached tokens counted as fresh")
	}
	r.Work[0] = work
	r.Decisions = []string{"accept"}
	if seen.verify(r) {
		t.Fatal("source alone cannot accept")
	}
}
