package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/spfuzzylink/questlock/delegation"
	"github.com/spfuzzylink/questlock/examples/reuse-qualification/passage"
	"github.com/spfuzzylink/questlock/inference"
	"github.com/spfuzzylink/questlock/questions"
)

//go:embed layout-topics.json
var layoutTopics []byte

//go:embed layout.json
var developmentLabels []byte

//go:embed layout-fresh.json
var layoutLabels []byte

const layoutsPin = "b52086ed346db10aa67b860a971f29febc8d6d1fdc5352b95e599f6ec3af89a6"
const developmentPin = "21a12129be791a81e242230bbcebfb60eb665c45462a51932a4367992be74f44"

const queriesPin = "9ac2fdeaf334650fd251a73d96cb08a8f6256739cd198e62e31b314b2bace1cb"

var layoutHash = hash(layoutsPin + "\x00" + queriesPin)
var layoutBudget = inference.TokenBudget{InputTokens: 120000, OutputTokens: 7500, TotalTokens: 127500}

type layoutLabel struct {
	intentLabels
	Form        string `json:"layout"`
	ChangedForm string `json:"negative_layout"`
}

// Score from independently labelled positions and presentations. This
// answer construction is separate from the renderer being evaluated.
func expectedLayout(text, format string) (string, error) {
	lines := strings.Split(text, "\n")
	switch format {
	case "":
		return text, nil
	case "paragraph":
		return strings.Join(lines, " "), nil
	case "bullets":
		return "- " + strings.Join(lines, "\n- "), nil
	case "numbered":
		var s strings.Builder
		for i, line := range lines {
			fmt.Fprintf(&s, "%d. %s\n", i+1, line)
		}
		return strings.TrimSuffix(s.String(), "\n"), nil
	}
	return "", errors.New("unknown reference layout")
}

func layoutCases() ([]example, error) { return labelledCases(layoutLabels, queriesPin) }
func labelledCases(raw []byte, pin string) ([]example, error) {
	var records []topicRecord
	var labels []layoutLabel
	invalid := errors.New("invalid frozen layout workload")
	if hash(string(layoutTopics)) != layoutsPin || hash(string(raw)) != pin || json.Unmarshal(layoutTopics, &records) != nil || json.Unmarshal(raw, &labels) != nil || len(records) != 12 || len(labels) != len(records) {
		return nil, invalid
	}
	var cs []example
	for i, r := range records {
		l := labels[i]
		if l.Family != r.Family || l.Length != r.Length || len(l.Adversarial) != 5 || l.Answer < 0 || l.Answer >= 3 || l.Changed < 0 || l.Changed >= 3 || l.Source == l.Positive || len(r.Passages) != 3 {
			return nil, invalid
		}
		if r.Kind == "format" {
			if l.Answer != l.Changed || l.Form == "" || l.ChangedForm == "" || l.Form == l.ChangedForm {
				return nil, invalid
			}
		} else if l.Answer == l.Changed || l.Form != "" || l.ChangedForm != "" {
			return nil, invalid
		}
		record, err := passage.FromBodies(r.Passages)
		if err != nil {
			return nil, err
		}
		topic, err := questions.Compile(r.Definition)
		if err != nil {
			return nil, err
		}
		answer, err := expectedLayout(r.Passages[l.Answer], l.Form)
		if err != nil {
			return nil, err
		}
		changed, err := expectedLayout(r.Passages[l.Changed], l.ChangedForm)
		if err != nil {
			return nil, err
		}
		c := example{layoutTrial: true, record: record, topic: topic, Family: r.Family, Length: r.Length, Passages: r.Passages,
			Source: l.Source, Positive: l.Positive, Negative: l.Negative, NegativeKind: r.Kind, Ambiguous: l.Ambiguous, Unanswerable: l.Unanswerable,
			Answer: answer, NegativeAnswer: changed, Unsupported: answer + " [altered]"}
		cs = append(cs, c)
	}
	return cs, nil
}

func (c example) prepareQuestion(phase string) (*catalog, delegation.Request, questions.Decision, error) {
	_, input, fresh := c.bodyRequest(phase)
	task := "topic-" + c.id()
	if fresh {
		task += "-raw-" + hash(input)
	}
	limits := budget
	if c.layoutTrial {
		limits = layoutBudget
		if c.NegativeKind == "format" {
			return c.record.LayoutRequest(c.topic, task, input, model, limits)
		}
	}
	req, d, err := c.record.TopicRequest(c.topic, task, input, model, limits)
	return c.record, req, d, err
}
