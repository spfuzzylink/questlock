// Package passage demonstrates an opt-in, exact-cache-only workflow for
// requests that select an approved passage. It is not a general
// question-answering policy.
package passage

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/spfuzzylink/questlock/delegation"
	"github.com/spfuzzylink/questlock/evaluation"
	"github.com/spfuzzylink/questlock/inference"
)

const (
	Instructions = "Return only the complete text under the requested heading, copied exactly. Omit the bracketed heading. Preserve punctuation and line breaks."
	Abstention   = "[no unique passage]"
	Version      = "heading-selection-v1"
)

func hash(text string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(text))) }

// Record holds trusted alternatives, never a question list
// or an answer key. This deliberately does not parse arbitrary documents.
type Record struct {
	prompt, revision string
	bodies           [2]string
	third            string // present only for FromBodies
}

// Parse accepts exactly two trusted blocks of the form [topic | variant]
// followed by a newline and an approved body. Only the headings go to Ollama.
// Callers must ensure each question can be answered from the headings alone.
func Parse(evidence string) (*Record, error) {
	invalid := errors.New("expected two distinct approved passages")
	sections := strings.SplitN(evidence, "\n\n", 3)
	if len(evidence) > 16384 || !utf8.ValidString(evidence) || len(sections) != 2 || strings.ContainsAny(evidence, "\r\x00") {
		return nil, invalid
	}
	var headings [2]string
	var record Record
	for i, s := range sections {
		header, body, ok := strings.Cut(s, "\n")
		if !ok || len(header) > 200 || !strings.HasPrefix(header, "[") || !strings.HasSuffix(header, "]") || body == "" || strings.TrimSpace(body) != body || strings.Contains(body, Abstention) {
			return nil, invalid
		}
		title := header[1 : len(header)-1]
		topic, option, ok := strings.Cut(title, " | ")
		if !ok || topic == "" || option == "" || strings.TrimSpace(topic) != topic || strings.TrimSpace(option) != option || strings.ContainsAny(title, "[]\t") || strings.Count(title, "|") != 1 {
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
	record.revision = hash(Version + "\x00" + Instructions + "\x00" + evidence)
	return &record, nil
}

// Render never returns untrusted model prose. A non-choice is reserved for rejection.
func (d *Record) Render(choice string) string {
	if d == nil || d.revision == "" {
		return Abstention
	}
	switch strings.TrimSpace(choice) {
	case "A":
		return d.bodies[0]
	case "B":
		return d.bodies[1]
	case "C":
		if d.third != "" {
			return d.third
		}
	case "X":
		return Abstention
	}
	if d.third != "" {
		return InvalidChoice
	}
	return Abstention
}

// Supports checks exact passage membership, not question applicability.
func (d *Record) Supports(body string) bool {
	return d != nil && body != "" && (body == d.bodies[0] || body == d.bodies[1] || body == d.third)
}

// Prompt and Revision bind the compact query to the complete approved record.
func (d *Record) Prompt() string   { return d.prompt }
func (d *Record) Revision() string { return d.revision }

// Request prepares a one-hour exact snapshot. A new wording gets one local
// selection. No embeddings, semantic verification or escalation are enabled.
// Run via delegation.Router using the paired Provider and normal admission.
// Use only a passing Result.Response. The reserved abstention fails checks.
func (d *Record) Request(task, question, model string, limits inference.TokenBudget) (delegation.Request, error) {
	if d == nil || d.revision == "" {
		return delegation.Request{}, errors.New("approved record required")
	}
	zero, timeout, think, temp, one := int64(0), int64(90), false, 0.0, 1
	req := delegation.Request{
		TrackOutcome: true,
		Spec:         inference.Spec{Task: task, Input: question, Instructions: d.prompt, Revision: d.revision},
		Policy: delegation.Policy{Local: delegation.Tier{ID: "local", Spec: inference.Spec{
			Provider: "ollama", Model: model, MaxContextBytes: 16384,
			MaxInputTokens: 8192, MaxOutputTokens: 16, ReuseForSeconds: 3600,
			DailyTokenBudget: &limits, Ollama: &inference.OllamaOptions{KeepAliveSeconds: &zero, Think: &think, Temperature: &temp, GenerationTimeoutSeconds: &timeout},
		}}},
		Checks: []evaluation.Check{{ID: "nonempty", Kind: "character_count", Min: &one}, {ID: "selected", Kind: "not_contains", Text: Abstention}},
	}
	if d.third != "" {
		req.Checks = append(req.Checks, evaluation.Check{ID: "valid-choice", Kind: "not_contains", Text: InvalidChoice})
	}
	return req, delegation.Validate(req, false)
}

// Provider expands a complete native choice into the selected passage. The
// caller owns the underlying local provider and must close it after use.
func (d *Record) Provider(p *inference.OllamaProvider) inference.Provider {
	return copyProvider{p, d}
}

// Only this opt-in application adapter expands a selection. Native usage,
// completion, deadlines and estimates belong to the underlying Ollama call.
type copyProvider struct {
	*inference.OllamaProvider
	record *Record
}

func (p copyProvider) Identity() string {
	if p.OllamaProvider == nil || p.record == nil || p.record.revision == "" {
		return ""
	}
	return hash(p.OllamaProvider.Identity() + "\x00" + p.record.revision)
}

func (p copyProvider) Generate(ctx context.Context, req inference.Request) (inference.Response, error) {
	if p.record == nil || p.OllamaProvider == nil || p.record.revision == "" || req.Prefix != p.record.prompt {
		return inference.Response{}, errors.New("passage prompt mismatch")
	}
	a, err := p.OllamaProvider.Generate(ctx, req)
	if err == nil && a.Complete {
		a.Text = p.record.Render(a.Text)
	}
	return a, err
}
