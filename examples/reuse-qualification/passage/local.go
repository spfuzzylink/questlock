package passage

import (
	"context"
	"errors"

	"github.com/spfuzzylink/questlock/delegation"
	"github.com/spfuzzylink/questlock/inference"
)

// Local supplies an operator-approved model, scope, shared quota and admission
// gate. The caller owns the Ollama provider and its lifecycle.
type Local struct {
	Broker   inference.Broker
	Provider *inference.OllamaProvider
	Model    string
	Budget   inference.TokenBudget
	Admit    inference.AdmissionFunc
}

// Answer selects once per new request and returns the approved bytes. Exact
// repeats go through the standard lookup before admission. No semantic index,
// second model call or paid fallback is involved. Check err before using
// result.Response. A registration failure retains its recovery record.
func (d *Record) Answer(ctx context.Context, local Local, task, question string) (delegation.Result, error) {
	if local.Provider == nil || local.Broker == nil || local.Admit == nil {
		return delegation.Result{}, errors.New("local provider, broker and resource gate required")
	}
	req, err := d.Request(task, question, local.Model, local.Budget)
	if err != nil {
		return delegation.Result{}, err
	}
	id, err := delegation.NewOutcomeRunID()
	if err != nil {
		return delegation.Result{}, err
	}
	runner := admitted{inference.Runner{Provider: d.Provider(local.Provider), Broker: local.Broker}, local.Admit}
	router := delegation.Router{Factory: func(delegation.Tier) (delegation.Runner, error) { return runner, nil }}
	result, err := router.Run(ctx, req)
	delegation.RecordOutcome(ctx, local.Broker, req, &result, id)
	if result.OutcomeTracking == nil || result.OutcomeTracking.Status != "recorded" {
		return result, errors.Join(err, errors.New("unconfirmed passage accounting"))
	}
	return result, err
}

type admitted struct {
	runner inference.Runner
	gate   inference.AdmissionFunc
}

func (a admitted) Run(ctx context.Context, spec inference.Spec) (inference.Result, error) {
	return a.runner.RunWithAdmission(ctx, spec, a.gate)
}
