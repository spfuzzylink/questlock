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

//go:embed lookup-topics.json
var layoutTopics []byte

//go:embed lookup.json
var layoutLabels []byte

const layoutsPin = "ad767677c771f94e2b9be4b609c3da984eb6363858180adc2ce5fed768523f22"
const queriesPin = "e3defdcecfc14a522b40823a233801574b5a4e305e86e299d71ce7c30cf96058"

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

func layoutCases() ([]example, error) {
	return labelledCases(layoutTopics, layoutsPin, layoutLabels, queriesPin)
}
func labelledCases(recordsJSON []byte, topicsPin string, raw []byte, pin string) ([]example, error) {
	var records []topicRecord
	var labels []layoutLabel
	invalid := errors.New("invalid frozen layout workload")
	if hash(string(recordsJSON)) != topicsPin || hash(string(raw)) != pin || json.Unmarshal(recordsJSON, &records) != nil || json.Unmarshal(raw, &labels) != nil || len(records) != 12 || len(labels) != len(records) {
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
		build := passage.FromBodies
		if pin == boundQueriesPin {
			build = passage.FromExhaustiveBodies
		}
		record, err := build(r.Passages)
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
		c := example{layoutTrial: true, boundTrial: pin == boundQueriesPin, record: record, topic: topic, Family: r.Family, Length: r.Length, Passages: r.Passages,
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
		if c.boundTrial {
			limits = boundBudget
		}
		if c.NegativeKind == "format" {
			return c.record.LayoutRequest(c.topic, task, input, model, limits)
		}
	}
	req, d, err := c.record.TopicRequest(c.topic, task, input, model, limits)
	return c.record, req, d, err
}
