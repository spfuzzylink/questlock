package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/spfuzzylink/questlock/delegation"
	"github.com/spfuzzylink/questlock/examples/reuse-qualification/passage"
	"github.com/spfuzzylink/questlock/inference"
	"github.com/spfuzzylink/questlock/semantic"
)

const (
	selectorHash  = "d8efaf035dd5f5537e33001bf0ed370105125803ada6c4fa1f3c2e1fb2ac7e3f"
	abstain       = passage.Abstention
	policyVersion = passage.Version
)

type catalog = passage.Record

//go:embed fresh.json
var freshPopulation []byte

func freshCases() ([]example, error) {
	var cs []example
	if hash(string(freshPopulation)) != selectorHash || json.Unmarshal(freshPopulation, &cs) != nil || len(cs) != 12 {
		return nil, errors.New("selector population changed")
	}
	for i := range cs {
		c := &cs[i]
		var err error
		if c.Instructions != passage.Instructions {
			return nil, errors.New("unexpected selector contract")
		}
		c.record, err = passage.Parse(c.Evidence)
		if err != nil {
			return nil, err
		}
		for _, phase := range phases {
			if err := delegation.Validate(c.request(phase), false); err != nil {
				return nil, err
			}
		}
	}
	return cs, nil
}

func configureSelector(record *catalog, r delegation.Request) delegation.Request {
	req, err := record.Request(r.Spec.Task, r.Spec.Input, model, budget)
	if err != nil {
		return delegation.Request{}
	}
	if v := r.SemanticReuse; v != nil {
		v.VerifierPolicy = ""
		v.VerifierPairAssessment = false
		v.VerifierMaxInputTokens = 8192
		v.VerifierMaxOutputTokens = 16
		v.EvidenceRevision = record.Revision()
		v.TopK = 1
		req.SemanticReuse = v
	}
	return req
}

// The controlled resolver has already checked the original receipt, scope,
// partition, current output checks and expiry. No general prose is eligible.
// The heading arm repeats the fresh choice. The body arm instead checks
// equivalence of the questions. Charge either native receipt exactly once.
type selectorVerifier struct {
	runner inference.Runner
	record *catalog
	tier   inference.Spec
	pair   bool
}

func (v selectorVerifier) Identity() string {
	policy := policyVersion
	if v.pair {
		policy = pairPolicy + "\x00" + pairInstructions
	}
	return hash(policy + "\x00" + v.runner.RuntimeIdentity() + "\x00" + v.record.Revision())
}

func (v selectorVerifier) Verify(ctx context.Context, q semantic.ValidityRequest) (d semantic.ValidityResult, err error) {
	start := time.Now()
	defer func() { d.DurationMS = float64(time.Since(start)) / 1e6 }()
	d.Verdict = "unknown"
	if q.Instructions != v.record.Prompt() || q.Context != "" || q.Intent != "retrieve-passage" || !v.record.Supports(q.CachedAnswer) {
		return d, errors.New("unbound or unsupported cached passage")
	}
	spec := v.tier
	spec.Instructions, spec.Input = v.record.Prompt(), q.Question
	spec.Task = "verify-heading-" + v.Identity()[:24]
	spec.Revision = v.record.Revision()
	if v.pair {
		if strings.TrimSpace(q.OriginalQuestion) == "" {
			return d, errors.New("missing source request")
		}
		// The verifier sees two requests only. Choosing an approved passage
		// from full text is charged separately on every rejection or miss.
		input, err := json.Marshal([2]string{q.OriginalQuestion, q.Question})
		if err != nil {
			return d, err
		}
		spec.Task = "verify-question-" + v.Identity()[:24]
		spec.Instructions, spec.Input = pairInstructions, string(input)
	}
	// The enclosing controlled task already owns the admission lease.
	a, err := v.runner.Run(ctx, spec)
	d.Durable, d.Complete, d.Reused = a.Durable, a.Response.Complete, a.Reused
	if m := a.Measurement; m != nil {
		d.GenerationCalled = m.GenerationCalled
		if m.Fingerprint != "" {
			d.ReceiptKey = "inference/v1/jobs/" + m.Fingerprint
		}
		if u := m.GenerationUsage; m.KnownGenerationUsage && u != nil {
			d.InputTokens = &u.InputTokens
			d.OutputTokens = &u.OutputTokens
		}
	}
	if a.Reused {
		d.InputTokens, d.OutputTokens = new(int64), new(int64)
	}
	if err != nil || !d.Durable || !d.Complete || d.ReceiptKey == "" || d.InputTokens == nil {
		return d, errors.New("heading selection unconfirmed")
	}
	d.OutputSHA256 = hash(a.Response.Text)
	d.AnswerSupported = true
	if v.pair {
		switch strings.TrimSpace(a.Response.Text) {
		case "YES":
			d.Verdict = "accept"
			d.SameIntent, d.SameFacts, d.SameConstraints = true, true, true
		case "NO":
			d.Verdict = "reject"
		}
		return d, nil
	}
	chosen := v.record.Render(a.Response.Text)
	switch chosen {
	case abstain:
	case q.CachedAnswer:
		d.Verdict = "accept"
		d.SameIntent, d.SameFacts, d.SameConstraints = true, true, true
	default:
		d.Verdict = "reject"
	}
	return d, nil
}

func (r *row) selection(d semantic.ValidityResult) {
	r.Decisions = append(r.Decisions, d.Verdict)
	r.Work = append(r.Work, semantic.VerificationWork{
		Stage: "equivalence", GenerationCalled: d.GenerationCalled, Complete: d.Complete, Durable: d.Durable,
		Reused: d.Reused, ReceiptKey: d.ReceiptKey, OutputSHA256: d.OutputSHA256, InputTokens: d.InputTokens, OutputTokens: d.OutputTokens,
	})
}
