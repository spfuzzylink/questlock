package main

import (
	_ "embed"
	"encoding/json"
	"errors"

	"github.com/spfuzzylink/questlock/delegation"
	"github.com/spfuzzylink/questlock/examples/reuse-qualification/passage"
	"github.com/spfuzzylink/questlock/questions"
)

//go:embed topics.json
var topicsJSON []byte

//go:embed intent.json
var intentJSON []byte

const topicPin = "99f7e061553b86153fdf17f88b881552e5327d182a9195b23157a4814b1dae82"
const questionsPin = "3674e05ae103481da89ba2b8807e2a9b7549f7c2ea27e5f9219430ebbd9bb1cb"

var intentHash = hash(topicPin + "\x00" + questionsPin)

type topicRecord struct {
	questions.Definition
	Family, Length, Kind string
	Passages             []string
}
type intentLabels struct {
	Family, Length, Source, Positive, Negative, Ambiguous, Unanswerable string
	Answer                                                              int `json:"answer_index"`
	Changed                                                             int `json:"negative_index"`
	Adversarial                                                         []string
}

func intentCases() ([]example, error) {
	var records []topicRecord
	var labels []intentLabels
	invalid := errors.New("invalid frozen question workload")
	if hash(string(topicsJSON)) != topicPin || hash(string(intentJSON)) != questionsPin || json.Unmarshal(topicsJSON, &records) != nil || json.Unmarshal(intentJSON, &labels) != nil || len(records) != 12 || len(labels) != len(records) {
		return nil, invalid
	}
	var cs []example
	for i, r := range records {
		l := labels[i]
		if l.Family != r.Family || l.Length != r.Length || len(l.Adversarial) != 5 || l.Answer < 0 || l.Answer >= 3 || l.Changed < 0 || l.Changed >= 3 || l.Answer == l.Changed || l.Source == l.Positive {
			return nil, invalid
		}
		record, err := passage.FromBodies(r.Passages)
		if err != nil {
			return nil, err
		}
		t, err := questions.Compile(r.Definition)
		if err != nil {
			return nil, err
		}
		c := example{record: record, topic: t, Family: r.Family, Length: r.Length, Passages: r.Passages,
			Source: l.Source, Positive: l.Positive, Negative: l.Negative, NegativeKind: r.Kind, Ambiguous: l.Ambiguous, Unanswerable: l.Unanswerable,
			Answer: r.Passages[l.Answer], NegativeAnswer: r.Passages[l.Changed], Unsupported: r.Passages[l.Answer] + " [altered]"}
		cs = append(cs, c)
	}
	return cs, nil
}

// The comparator receives exactly the same guarded prompt, model, quota,
// and snapshot. Only its cache identity also includes the raw input hash.
// No expected passage, question classification or phase reaches the model.
func (c example) intentRequest(phase string) (delegation.Request, questions.Decision, error) {
	_, req, d, err := c.prepareQuestion(phase)
	return req, d, err
}

// Validate the observable paths separately. A local refusal has neither a
// broker receipt nor model work. A key hit must prove actual source identity.
func validIntent(c example, r row, runs map[string]row, seen receipts) bool {
	if r.Indexed || r.Embedding != nil || len(r.Work) != 0 {
		return false
	}
	if r.Phase == "unsupported" {
		return r.PrepareNS == 0 && r.WaitMS == 0 && validComplete(r, runs, seen, c.record)
	}
	if len(r.Decisions) > 0 {
		return false
	}
	rec, req, d, err := c.prepareQuestion(r.Phase)
	if err != nil {
		return false
	}
	if d.Status != "matched" {
		return r.Route == "decline" && r.Reason == "abstained" && r.Output == hash(abstain) && len(r.Guards) == 1 && r.Guards[0] == d.Status && !r.Recorded && r.Job == "" && !r.Generated && r.Input == nil && r.OutputTokens == nil && r.WaitMS == 0
	}
	if len(r.Guards) > 0 || !r.Recorded || !digest(r.Job) || !digest(r.Output) {
		return false
	}
	if r.Phase == "exact" || r.Phase == "fresh_exact" {
		return validComplete(r, runs, seen, rec)
	}
	if r.Route == "key" {
		prior := runs["source"]
		_, src, sourceDecision, err := c.prepareQuestion("source")
		return err == nil && r.Phase == "positive" && sourceDecision == d && req.Spec.Revision == src.Spec.Revision && r.WaitMS == 0 && r.Reason == "" && r.Job == prior.Job && r.Output == prior.Output && prior.Recorded && prior.Generated && !r.Generated && r.Input == nil && r.OutputTokens == nil
	}
	if r.Route != "fresh" || !r.Generated || seen[r.Job] != "" || !validCounts(r.Input, r.OutputTokens) || *r.OutputTokens > 16 {
		return false
	}
	seen[r.Job] = r.Output
	switch r.Reason {
	case "abstained":
		return r.Output == hash(abstain)
	case "invalid_choice":
		return r.Output == hash(invalidChoice)
	case "":
		for _, p := range []string{rec.Render("A"), rec.Render("B"), rec.Render("C")} {
			if r.Output == hash(p) {
				return true
			}
		}
	}
	return false
}
