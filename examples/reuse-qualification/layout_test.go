package main

import (
	_ "embed"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/spfuzzylink/questlock/delegation"
)

//go:embed layout-topics.json
var priorTopics []byte

//go:embed layout.json
var developmentLabels []byte

//go:embed layout-fresh.json
var secondLabels []byte

const priorTopicsPin = "b52086ed346db10aa67b860a971f29febc8d6d1fdc5352b95e599f6ec3af89a6"
const developmentPin = "21a12129be791a81e242230bbcebfb60eb665c45462a51932a4367992be74f44"

const secondPin = "9ac2fdeaf334650fd251a73d96cb08a8f6256739cd198e62e31b314b2bace1cb"

func TestLayoutScreen(t *testing.T) {
	checkLayout(t, layoutTopics, layoutsPin, layoutLabels, queriesPin)
}

func TestSecondScreenRegression(t *testing.T) {
	checkLayout(t, priorTopics, priorTopicsPin, secondLabels, secondPin)
}

func TestLayoutDevelopmentRegression(t *testing.T) {
	checkLayout(t, priorTopics, priorTopicsPin, developmentLabels, developmentPin)
}

func checkLayout(t *testing.T, topics []byte, topicsPin string, raw []byte, pin string) {
	cs, err := labelledCases(topics, topicsPin, raw, pin)
	if err != nil {
		t.Fatal(err)
	}
	var labels []layoutLabel
	if json.Unmarshal(raw, &labels) != nil {
		t.Fatal("missing labels")
	}
	used := map[string]bool{"": true}
	for _, load := range []func() ([]example, error){cases, freshCases, bodyCases, intentCases} {
		old, err := load()
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range old {
			for _, v := range append([]string{c.Source, c.Positive, c.Negative, c.Ambiguous, c.Unanswerable, c.Answer, c.NegativeAnswer}, c.Passages...) {
				used[v] = true
			}
		}
	}
	var oldLabels []intentLabels
	if json.Unmarshal(intentJSON, &oldLabels) != nil {
		t.Fatal("missing old labels")
	}
	for _, l := range oldLabels {
		for _, q := range l.Adversarial {
			used[q] = true
		}
	}
	if pin == secondPin {
		var dev []layoutLabel
		if json.Unmarshal(developmentLabels, &dev) != nil {
			t.Fatal("missing development requests")
		}
		for _, l := range dev {
			for _, q := range append([]string{l.Source, l.Positive, l.Negative, l.Ambiguous, l.Unanswerable}, l.Adversarial...) {
				used[q] = true
			}
		}
	}
	expectedBudget := layoutBudget
	if pin == boundQueriesPin {
		expectedBudget = boundBudget
		old, err := layoutCases()
		if err != nil {
			t.Fatal(err)
		}
		var prev []layoutLabel
		if err := json.Unmarshal(layoutLabels, &prev); err != nil {
			t.Fatal(err)
		}
		for i, c := range old {
			for _, v := range append(append([]string{c.Source, c.Positive, c.Negative, c.Ambiguous, c.Unanswerable, c.Answer, c.NegativeAnswer}, c.Passages...), prev[i].Adversarial...) {
				used[v] = true
			}
		}
	}
	if pin == queriesPin || pin == boundQueriesPin {
		for _, prior := range []struct {
			data []byte
			pin  string
		}{{developmentLabels, developmentPin}, {secondLabels, secondPin}} {
			old, err := labelledCases(priorTopics, priorTopicsPin, prior.data, prior.pin)
			if err != nil {
				t.Fatal(err)
			}
			var labels []layoutLabel
			if err := json.Unmarshal(prior.data, &labels); err != nil {
				t.Fatal(err)
			}
			for i, c := range old {
				for _, q := range append(append([]string{c.Source, c.Positive, c.Negative, c.Ambiguous, c.Unanswerable, c.Answer, c.NegativeAnswer}, c.Passages...), labels[i].Adversarial...) {
					used[q] = true
				}
			}
		}
	}
	kinds, ids := map[string]int{}, map[string]bool{}
	for i, c := range cs {
		l := labels[i]
		if ids[c.id()] {
			t.Fatal("duplicate record")
		}
		ids[c.id()] = true
		kinds[c.NegativeKind]++
		for _, v := range append(append([]string{c.Source, c.Positive, c.Negative, c.Ambiguous, c.Unanswerable}, c.Passages...), l.Adversarial...) {
			if used[v] {
				t.Fatalf("repeated material: %s", c.id())
			}
			used[v] = true
		}
		// Preserve the second (failed, offline) cohort's single valid
		// refusal as a known limitation. Never waive a live-cohort row.
		refusal := pin == secondPin && c.id() == "support_faq-short"
		reqs := map[string]delegation.Request{}
		for _, phase := range bodyPhases {
			if phase == "unsupported" {
				continue
			}
			r, req, d, err := c.prepareQuestion(phase)
			if err != nil {
				t.Fatal(err)
			}
			if refusal && phase == "source" {
				if d.Status != "unsupported" || req.Spec.Task != "" {
					t.Fatal("expected conservative refusal of a directed request")
				}
				continue
			}
			switch phase {
			case "ambiguous", "unanswerable", "fresh_ambiguous", "fresh_unanswerable":
				if d.Status == "matched" || req.Spec.Task != "" {
					t.Errorf("missed decline for %s/%s", c.id(), phase)
				}
				continue
			}
			reqs[phase] = req
			want, idx := c.Answer, l.Answer
			if phase == "negative" || phase == "fresh_negative" {
				want, idx = c.NegativeAnswer, l.Changed
			}
			if d.Status != "matched" || r == nil || r.Render(string(rune('A'+idx))) != want || !r.Supports(want) || r.Supports(c.Unsupported) || *req.Policy.Local.Spec.DailyTokenBudget != expectedBudget || req.SemanticReuse != nil {
				t.Errorf("%s/%s did not bind approved body and budget: %v", c.id(), phase, d)
			}
		}
		a, b := reqs["source"], reqs["negative"]
		if refusal {
			a = reqs["positive"]
		}
		if !reflect.DeepEqual(a, reqs["positive"]) || !reflect.DeepEqual(a, reqs["exact"]) || reflect.DeepEqual(a, b) || !reflect.DeepEqual(reqs["fresh"], reqs["fresh_exact"]) {
			t.Errorf("bad request partition %s", c.id())
		}
		if c.NegativeKind == "format" && (a.Spec.Input != b.Spec.Input || a.Spec.Revision == b.Spec.Revision || c.Answer == c.NegativeAnswer) {
			t.Errorf("missing presentation binding %s", c.id())
		}
		for key, raw := range map[string]string{"positive": "fresh", "negative": "fresh_negative"} {
			x, y := reqs[key], reqs[raw]
			if x.Spec.Task == y.Spec.Task {
				t.Fatal("arms collide")
			}
			y.Spec.Task = x.Spec.Task
			if !reflect.DeepEqual(x, y) {
				t.Fatal("asymmetric arms")
			}
		}
		for j, q := range l.Adversarial {
			probe := c
			probe.Positive = q
			_, req, d, err := probe.prepareQuestion("positive")
			t.Logf("%s challenge %d: %s", c.id(), j+1, d.Status)
			if err != nil || d.Status == "matched" || req.Spec.Task != "" {
				t.Errorf("unsafe acceptance %s challenge %d", c.id(), j+1)
			}
		}
	}
	for _, k := range []string{"fact", "scenario", "role", "format"} {
		if kinds[k] != 3 {
			t.Errorf("missing coverage %s", k)
		}
	}
}
