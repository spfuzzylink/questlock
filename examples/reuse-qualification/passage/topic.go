package passage

import (
	"errors"

	"github.com/spfuzzylink/questlock/delegation"
	"github.com/spfuzzylink/questlock/inference"
	"github.com/spfuzzylink/questlock/questions"
)

// TopicRequest prepares a read-only choice across full passage bodies. The
// caller must authorize the topic and all alternatives, and review the
// vocabulary for that specific application. On a non-match, return the
// decision to the caller without executing any request or serving text.
// Run a match through the normal router, Provider and admission path.
func (d *Record) TopicRequest(t *questions.Topic, task, input, model string, limits inference.TokenBudget) (delegation.Request, questions.Decision, error) {
	if d == nil || d.third == "" || t.Revision() == "" || task == "" {
		return delegation.Request{}, questions.Decision{}, errors.New("a reviewed topic, task and three approved passages are required")
	}
	decision := t.Normalize(input)
	if decision.Status != "matched" {
		return delegation.Request{}, decision, nil
	}
	req, err := d.Request(task, decision.Question, model, limits)
	if err != nil {
		return delegation.Request{}, decision, err
	}
	req.Spec.Revision = hash("topic-passage-v1\x00" + t.Revision() + "\x00" + d.Revision())
	return req, decision, delegation.Validate(req, false)
}
