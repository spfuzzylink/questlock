// Command reuse-qualification reproduces five predeclared local experiments.
// See plan.md, selector-plan.md, body-plan.md, intent-plan.md and layout-plan.md for their distinct policies.
package main

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spfuzzylink/questlock/admission"
	"github.com/spfuzzylink/questlock/client"
	"github.com/spfuzzylink/questlock/delegation"
	"github.com/spfuzzylink/questlock/evaluation"
	"github.com/spfuzzylink/questlock/inference"
	"github.com/spfuzzylink/questlock/questions"
	"github.com/spfuzzylink/questlock/semantic"
)

const (
	endpoint     = "http://127.0.0.1:11434"
	model        = "qwen2.5:7b"
	weights      = "845dbda0ea48ed749caafd9e6037047aa19acfcfd82e704d7ca97d631a0b697e"
	embedModel   = "all-minilm:latest"
	embedWeights = "1b226e2802dbb772b5fc32a58f103ca1804ef7501331012de126ab22f67475ef"
	workloadHash = "e228fd47c0e51ae5cd91920314f71ffcd378064d038fc8392a839711dccc0c9b"
)

//go:embed workload.json
var population []byte

var phases = []string{"source", "positive", "exact", "negative", "fresh", "fresh_repeat", "unsupported"}
var cells = []string{"idle-1", "idle-2", "loaded-1", "loaded-2"}
var budget = inference.TokenBudget{InputTokens: 131072, OutputTokens: 8192, TotalTokens: 139264}
var policy = delegation.ReuseAdmissionPolicy{MaxConcurrent: 1, MaxWaitMS: 30000}

type example struct {
	layoutTrial                     bool
	topic                           *questions.Topic
	record                          *catalog
	Passages                        []string
	Ambiguous, Unanswerable         string
	Family, Length                  string
	Instructions, Evidence          string
	Source, Answer                  string
	Positive, Negative, Unsupported string
	NegativeAnswer                  string `json:"negative_answer"`
	NegativeKind                    string `json:"negative_kind"`
}

func hash(s string) string   { return fmt.Sprintf("%x", sha256.Sum256([]byte(s))) }
func (c example) id() string { return c.Family + "-" + c.Length }
func cases() ([]example, error) {
	var cs []example
	if hash(string(population)) != workloadHash || json.Unmarshal(population, &cs) != nil || len(cs) != 12 {
		return nil, errors.New("workload changed")
	}
	for _, c := range cs {
		for _, phase := range phases {
			if err := delegation.Validate(c.request(phase), false); err != nil {
				return nil, err
			}
		}
	}
	return cs, nil
}

func (c example) request(phase string) delegation.Request {
	zero := int64(0)
	think, temp, timeout, minChars := false, 0.0, int64(90), 1
	config := &semantic.ReuseConfig{
		Config: semantic.Config{
			Mode: "controlled", Family: c.Family, Domain: "qualification",
			EvidenceRevision: c.id(), Bindings: map[string]string{"record": c.id()},
			EmbeddingModel: embedModel, MinSimilarity: 0.25,
		},
		ReadOnly: true, Intent: "retrieve-passage", VerifierPolicy: "factorized-v1",
		VerifierModel: model, VerifierPairAssessment: true, VerifierMaxInputTokens: 16384,
		VerifierMaxOutputTokens: 512, VerifierTimeoutMS: 120000,
	}
	task, input := "qualification-"+c.id(), c.Positive
	switch phase {
	case "source":
		input = c.Source
	case "negative":
		input = c.Negative
	case "fresh", "fresh_repeat":
		task += "-" + phase
		config = nil
	}
	if c.body() {
		var baseline bool
		task, input, baseline = c.bodyRequest(phase)
		if baseline {
			config = nil
		}
	}
	tier := delegation.Tier{ID: "local", Spec: inference.Spec{
		Provider: "ollama", Model: model, MaxContextBytes: 16384,
		MaxInputTokens: 8192, MaxOutputTokens: 256, ReuseForSeconds: 3600,
		DailyTokenBudget: &budget, Ollama: &inference.OllamaOptions{
			KeepAliveSeconds: &zero, Think: &think, Temperature: &temp,
			GenerationTimeoutSeconds: &timeout,
		},
	}}
	req := delegation.Request{
		TrackOutcome: true, SemanticReuse: config,
		Spec: inference.Spec{
			Task: task, Revision: "screen-v1", Input: input, Instructions: c.Instructions,
			Context: []inference.ContextItem{{ID: "record", Text: c.Evidence, Stable: true, Required: true}},
		},
		Policy: delegation.Policy{Local: tier},
		Checks: []evaluation.Check{{ID: "nonempty", Kind: "character_count", Min: &minChars}},
	}
	if c.record != nil {
		return configureSelector(c.record, req)
	}
	return req
}

// One observation per planned request. No model text, tokens for authentication,
// native prompts or raw errors are copied from the private broker.
type row struct {
	PrepareNS    int64                       `json:"prepare_ns,omitempty"`
	Cell         string                      `json:"cell"`
	Case         string                      `json:"case"`
	Phase        string                      `json:"phase"`
	Worker       int                         `json:"worker"`
	Status       string                      `json:"status"`
	QueueMS      int64                       `json:"queue_ms,omitempty"`
	ElapsedMS    int64                       `json:"elapsed_ms"`
	WaitMS       float64                     `json:"wait_ms"`
	Reason       string                      `json:"reason,omitempty"`
	Route        string                      `json:"route,omitempty"`
	Output       string                      `json:"output_sha256,omitempty"`
	Job          string                      `json:"job,omitempty"`
	Recorded     bool                        `json:"recorded,omitempty"`
	Indexed      bool                        `json:"indexed,omitempty"`
	Embedding    *int64                      `json:"embedding,omitempty"`
	Generated    bool                        `json:"generated,omitempty"`
	Input        *int64                      `json:"input,omitempty"`
	OutputTokens *int64                      `json:"output,omitempty"`
	Decisions    []string                    `json:"decisions,omitempty"`
	Work         []semantic.VerificationWork `json:"work,omitempty"`
	Guards       []string                    `json:"guards,omitempty"`
}

func (r row) correct(c example) bool {
	expected := c.Answer
	switch strings.TrimPrefix(r.Phase, "fresh_") {
	case "negative":
		expected = c.NegativeAnswer
	case "ambiguous", "unanswerable":
		return c.body() && r.Status == "complete" && r.Reason == "abstained" && r.Output == hash(abstain)
	}
	return r.Status == "complete" && r.Output == hash(expected)
}

func (r *row) decision(d semantic.ValidityResult) {
	r.Decisions = append(r.Decisions, d.Verdict)
	r.Work = append(r.Work, d.Work...)
}

type worker struct {
	*inference.Runner
	broker  *client.Client
	router  delegation.Router
	gate    inference.AdmissionFunc
	address string
	waitMS  float64
}

func (w *worker) admit(ctx context.Context, s inference.Spec) (func(), error) {
	start := time.Now()
	defer func() { w.waitMS += float64(time.Since(start)) / 1e6 }()
	return w.gate(ctx, s)
}

// Plain fresh calls use the same resource policy. The controlled path instead
// uses its own pre-claim gate through the promoted resolver methods.
func (w *worker) Run(ctx context.Context, s inference.Spec) (inference.Result, error) {
	return w.RunWithAdmission(ctx, s, w.admit)
}

func (w *worker) verifier(ctx context.Context, c semantic.ReuseConfig) (*delegation.FactorizedVerifier, error) {
	v, err := delegation.NewFactorizedVerifier(ctx, w.broker, w.address, c)
	if err != nil {
		return nil, err
	}
	v.DailyTokenBudget = &budget
	return v, nil
}

// Deliberately unsupported synthetic answers test certification separately.
// They are never published as jobs, offered for retrieval or returned to users.
func (w *worker) control(ctx context.Context, c example, r *row) error {
	config := *c.request("unsupported").SemanticReuse
	v, err := w.verifier(ctx, config)
	if err != nil {
		return err
	}
	defer v.Close()
	v.Admission = w.admit
	id := hash(workloadHash + c.id())
	d, err := v.Verify(ctx, semantic.ValidityRequest{
		Source: &semantic.ValiditySource{
			Key: "inference/v1/jobs/" + id, Version: 1, SHA256: hash(c.Evidence + c.Unsupported),
			OutputSHA256: hash(c.Unsupported), RequestFingerprint: id,
		},
		OriginalQuestion: c.Source, Question: c.Positive, Instructions: c.Instructions,
		Context: "record\n" + c.Evidence + "\n", CachedAnswer: c.Unsupported,
		Bindings: config.Bindings, Intent: config.Intent,
	})
	r.decision(d)
	if err != nil || !d.Durable || !d.Complete || semantic.ValidateVerifierWork(d, config) != nil {
		if errors.Is(err, inference.ErrAdmissionDeferred) {
			r.Reason = "resource_deferred"
		}
		return errors.New("control unconfirmed")
	}
	r.Status = "complete"
	if d.AnswerSupported {
		r.Route = "certified"
	} else {
		r.Route = "withheld"
	}
	return nil
}

func (w *worker) measure(ctx context.Context, c example, r *row) error {
	if err := checkRuntime(ctx, w.address); err != nil {
		return err
	}
	start := time.Now()
	w.waitMS = 0
	r.Status = "error"
	defer func() { r.ElapsedMS = time.Since(start).Milliseconds(); r.WaitMS += w.waitMS }()
	if r.Phase == "unsupported" {
		if c.record != nil {
			if c.record.Supports(c.Unsupported) {
				return errors.New("unsupported passage matched the catalog")
			}
			r.Status, r.Route, r.Decisions = "complete", "withheld", []string{"reject"}
			return nil
		}
		return w.control(ctx, c, r)
	}
	var req delegation.Request
	if c.topic != nil {
		started := time.Now()
		rendered, prepared, decision, err := c.prepareQuestion(r.Phase)
		r.PrepareNS = time.Since(started).Nanoseconds()
		if err != nil {
			return err
		}
		if decision.Status != "matched" {
			r.Status, r.Route, r.Output, r.Reason = "complete", "decline", hash(abstain), "abstained"
			r.Guards = []string{decision.Status}
			return nil
		}
		req = prepared
		c.record = rendered
	} else {
		req = c.request(r.Phase)
	}
	if c.record != nil {
		// Each worker processes only one request at a time. Keep the application
		// provider and verifier confined to this request.
		base := w.Provider
		old := w.router.Reuse.VerifierFactory
		defer func() { w.Provider = base; w.router.Reuse.VerifierFactory = old }()
		native := base.(*inference.OllamaProvider)
		w.Provider = c.record.Provider(native)
		w.router.Reuse.VerifierFactory = func(context.Context, semantic.ReuseConfig) (semantic.Verifier, error) {
			return selectorVerifier{inference.Runner{Broker: w.broker, Provider: native}, c.record, req.Policy.Local.Spec, c.body()}, nil
		}
	}
	id, err := delegation.NewOutcomeRunID()
	if err != nil {
		return err
	}
	result, runErr := w.router.Run(ctx, req)
	delegation.RecordOutcome(ctx, w.broker, req, &result, id)
	r.Recorded = result.OutcomeTracking != nil && result.OutcomeTracking.Status == "recorded"
	if obs := result.SemanticReuse; obs != nil {
		r.Embedding = obs.EmbeddingInputTokens
		r.Indexed = obs.Indexed
		if obs.ResourceAdmission != nil {
			r.WaitMS = obs.ResourceAdmission.WaitMS
		}
		r.Guards = obs.Rejections
		for _, d := range obs.Verifications {
			if c.record != nil {
				r.selection(d)
			} else {
				r.decision(d)
			}
		}
	}
	if len(result.Attempts) != 1 {
		return errors.New("missing attempt")
	}
	a := result.Attempts[0]
	r.Job = a.Result.Fingerprint
	r.Reason = a.ErrorCategory
	if m := a.Result.Measurement; m != nil && m.GenerationCalled {
		r.Generated = true
		if m.KnownGenerationUsage && m.GenerationUsage != nil {
			r.Input = &m.GenerationUsage.InputTokens
			r.OutputTokens = &m.GenerationUsage.OutputTokens
		}
	}
	if a.Result.Reused {
		r.Route = "exact"
		if a.Result.ReuseKind == "semantic" {
			r.Route = "semantic"
		}
	} else if r.Generated {
		r.Route = "fresh"
	}
	if result.Response != nil {
		r.Output = hash(strings.TrimSpace(result.Response.Text))
	}
	refused := c.record != nil && errors.Is(runErr, delegation.ErrQualityFailed) && result.Status == "quality_failed" &&
		(a.OutputSHA256 == hash(abstain) || c.body() && a.OutputSHA256 == hash(invalidChoice))
	if refused {
		r.Reason = "abstained"
		if a.OutputSHA256 == hash(invalidChoice) {
			r.Reason = "invalid_choice"
		}
		r.Output = a.OutputSHA256
	}
	if !r.Recorded || !refused && (runErr != nil || result.Status != "completed") || !a.Result.Durable || a.Result.Measurement == nil {
		return errors.New("answer unconfirmed")
	}
	if r.Phase == "exact" || r.Phase == "fresh_exact" {
		obs := result.SemanticReuse
		noSearch := obs == nil && (r.Phase == "fresh_exact" || c.topic != nil)
		if obs != nil && r.Phase == "exact" {
			// A cached refusal fails the output check before controlled.finish.
			noSearch = obs.Searches == 0 && obs.ResourceAdmission == nil && (obs.Status == "skipped_exact" || obs.Status == "reused" || refused && obs.Status == "not_called")
		}
		if !a.Result.Reused || a.Result.ThisRunUsage != (inference.Usage{}) || r.Generated ||
			r.Embedding != nil || len(r.Decisions) > 0 || !noSearch || w.waitMS != 0 {
			return errors.New("exact path performed work")
		}
		r.Route = "exact"
	} else if c.topic != nil && r.Route == "exact" {
		if result.SemanticReuse != nil || a.Result.ThisRunUsage != (inference.Usage{}) || r.Generated || w.waitMS != 0 {
			return errors.New("canonical hit performed new work")
		}
		r.Route = "key"
	} else if r.Route == "exact" || r.Route == "" || (r.Generated && r.Input == nil) || (req.SemanticReuse != nil && (r.Embedding == nil || r.Generated && !refused && !r.Indexed)) {
		return errors.New("unexpected path or unknown work")
	}
	r.Status = "complete"
	return nil
}

func newWorker(b *client.Client, p *inference.OllamaProvider, address string, source admission.Source) (*worker, error) {
	gate, err := delegation.NewResourceAdmission(policy, source)
	if err != nil {
		return nil, err
	}
	w := &worker{Runner: &inference.Runner{Provider: p, Broker: b}, broker: b, gate: gate, address: address}
	w.router = delegation.Router{Factory: func(delegation.Tier) (delegation.Runner, error) { return w, nil },
		Reuse: &delegation.ControlledReuser{Broker: b, Index: b, Resources: source, AdmissionPolicy: &policy,
			EmbedderFactory: func(ctx context.Context, c semantic.Config) (semantic.Embedder, error) {
				return semantic.NewOllamaEmbedderContext(ctx, address, c.EmbeddingModel, c.MaxInputBytes)
			},
			VerifierFactory: func(ctx context.Context, c semantic.ReuseConfig) (semantic.Verifier, error) {
				return w.verifier(ctx, c)
			}}}
	return w, nil
}
