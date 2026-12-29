package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/spfuzzylink/questlock/delegation"
	"github.com/spfuzzylink/questlock/evaluation"
	"github.com/spfuzzylink/questlock/inference"
	"github.com/spfuzzylink/questlock/semantic"
)

const (
	selectorHash  = "d8efaf035dd5f5537e33001bf0ed370105125803ada6c4fa1f3c2e1fb2ac7e3f"
	copyContract  = "Return only the complete text under the requested heading, copied exactly. Omit the bracketed heading. Preserve punctuation and line breaks."
	abstain       = "[no unique passage]"
	policyVersion = "heading-selection-v1"
)

//go:embed fresh.json
var freshPopulation []byte

// The application supplies two trusted alternatives, never a question list
// or an answer key. This deliberately does not parse arbitrary documents.
type catalog struct {
	prompt, revision string
	bodies           [2]string
}

func parseCatalog(instructions, evidence string) (*catalog, error) {
	invalid := errors.New("expected two distinct approved passages")
	sections := strings.Split(evidence, "\n\n")
	if instructions != copyContract || len(sections) != 2 || len(evidence) > 16384 || strings.ContainsAny(evidence, "\r\x00") {
		return nil, invalid
	}
	var headings [2]string
	var record catalog
	for i, s := range sections {
		header, body, ok := strings.Cut(s, "\n")
		if !ok || len(header) > 200 || !strings.HasPrefix(header, "[") || !strings.HasSuffix(header, "]") || body == "" || strings.TrimSpace(body) != body || strings.Contains(body, abstain) {
			return nil, invalid
		}
		title := header[1 : len(header)-1]
		topic, option, ok := strings.Cut(title, " | ")
		if !ok || strings.TrimSpace(topic) == "" || strings.TrimSpace(option) == "" || strings.ContainsAny(title, "[]\t") || strings.Contains(option, "|") {
			return nil, invalid
		}
		headings[i], record.bodies[i] = title, body
	}
	if strings.EqualFold(headings[0], headings[1]) || record.bodies[0] == record.bodies[1] {
		return nil, invalid
	}
	record.prompt = "Select the heading requested by the user, including its role, facts and format. Reply only A or B. Reply X if neither, both, or uncertain.\nA: " + headings[0] + "\nB: " + headings[1]
	// The full snapshot stays in task, retrieval and provider identity even
	// though the only model-visible evidence is the two approved headings.
	record.revision = hash(policyVersion + "\x00" + instructions + "\x00" + evidence)
	return &record, nil
}

func (d *catalog) render(choice string) string {
	switch strings.TrimSpace(choice) {
	case "A":
		return d.bodies[0]
	case "B":
		return d.bodies[1]
	default:
		return abstain
	}
}

func (d *catalog) supports(body string) bool { return body == d.bodies[0] || body == d.bodies[1] }

func freshCases() ([]example, error) {
	var cs []example
	if hash(string(freshPopulation)) != selectorHash || json.Unmarshal(freshPopulation, &cs) != nil || len(cs) != 12 {
		return nil, errors.New("selector population changed")
	}
	for i := range cs {
		c := &cs[i]
		var err error
		c.record, err = parseCatalog(c.Instructions, c.Evidence)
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

func (d *catalog) configure(r *delegation.Request) {
	r.Spec.Instructions, r.Spec.Context, r.Spec.Revision = d.prompt, nil, d.revision
	r.Policy.Local.Spec.MaxOutputTokens = 16
	r.Checks = append(r.Checks, evaluation.Check{ID: "selected", Kind: "not_contains", Text: abstain})
	if v := r.SemanticReuse; v != nil {
		v.VerifierPolicy = ""
		v.VerifierPairAssessment = false
		v.VerifierMaxInputTokens = 8192
		v.VerifierMaxOutputTokens = 16
		v.EvidenceRevision = d.revision
		v.TopK = 1
	}
}

// Only this opt-in application adapter expands a selection. Native usage,
// completion, deadlines and estimates belong to the underlying Ollama call.
type copyProvider struct {
	*inference.OllamaProvider
	record *catalog
}

func (p copyProvider) Identity() string {
	return hash(p.OllamaProvider.Identity() + "\x00" + p.record.revision)
}
func (p copyProvider) Generate(ctx context.Context, req inference.Request) (inference.Response, error) {
	if req.Prefix != p.record.prompt {
		return inference.Response{}, errors.New("passage prompt mismatch")
	}
	a, err := p.OllamaProvider.Generate(ctx, req)
	if err == nil && a.Complete {
		a.Text = p.record.render(a.Text)
	}
	return a, err
}

// The controlled resolver has already checked the original receipt, scope,
// partition, current output checks and expiry. No general prose is eligible.
// A new question gets an independent, candidate-blind selection with the
// same prompt as a fresh answer. Count the real native receipt exactly once.
type selectorVerifier struct {
	runner inference.Runner
	record *catalog
	tier   inference.Spec
}

func (v selectorVerifier) Identity() string {
	return hash(policyVersion + "\x00" + v.runner.RuntimeIdentity() + "\x00" + v.record.revision)
}
func (v selectorVerifier) Verify(ctx context.Context, q semantic.ValidityRequest) (d semantic.ValidityResult, err error) {
	start := time.Now()
	defer func() { d.DurationMS = float64(time.Since(start)) / 1e6 }()
	d.Verdict = "unknown"
	if q.Instructions != v.record.prompt || q.Context != "" || q.Intent != "retrieve-passage" || !v.record.supports(q.CachedAnswer) {
		return d, errors.New("unbound or unsupported cached passage")
	}
	spec := v.tier
	spec.Instructions, spec.Input = v.record.prompt, q.Question
	spec.Task = "verify-heading-" + v.Identity()[:24]
	spec.Revision = v.record.revision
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
	chosen := v.record.render(a.Response.Text)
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
