package main

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestIndependentQuestionScreen(t *testing.T) {
	cs, err := intentCases()
	if err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{"": true}
	for _, load := range []func() ([]example, error){cases, freshCases, bodyCases} {
		old, err := load()
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range old {
			for _, s := range append([]string{c.Source, c.Positive, c.Negative, c.Ambiguous, c.Unanswerable, c.Answer, c.NegativeAnswer}, c.Passages...) {
				used[s] = true
			}
		}
	}
	var labels []intentLabels
	if err := json.Unmarshal(intentJSON, &labels); err != nil {
		t.Fatal(err)
	}
	kinds := map[string]int{}
	ids := map[string]bool{}
	for i, c := range cs {
		if ids[c.id()] {
			t.Fatal("duplicate topic")
		}
		ids[c.id()] = true
		kinds[c.NegativeKind]++
		for _, s := range append(append([]string{c.Source, c.Positive, c.Negative, c.Ambiguous, c.Unanswerable}, c.Passages...), labels[i].Adversarial...) {
			if used[s] {
				t.Fatalf("duplicate or empty item in %s", c.id())
			}
			used[s] = true
		}
		// Show each unsupported or contradictory request independently.
		for j, s := range labels[i].Adversarial {
			decision := c.topic.Normalize(s)
			t.Logf("%s challenge %d: %s", c.id(), j+1, decision.Status)
			if decision.Status == "matched" || decision.Question != "" {
				t.Errorf("unsafe acceptance %s challenge %d", c.id(), j+1)
			}
		}
		a, ad, err := c.intentRequest("positive")
		b, bd, err2 := c.intentRequest("fresh")
		if err != nil || err2 != nil || ad != bd || ad.Status != "matched" || a.Spec.Task == b.Spec.Task {
			t.Errorf("invalid paraphrase or baseline %s: %v %v", c.id(), ad, bd)
		}
		b.Spec.Task = a.Spec.Task
		if !reflect.DeepEqual(a, b) {
			t.Errorf("arm asymmetry %s", c.id())
		}
		_, src, _ := c.intentRequest("source")
		_, changed, _ := c.intentRequest("negative")
		if src != ad || changed == ad || changed.Status != "matched" {
			t.Errorf("incorrect question partition %s: %v %v %v", c.id(), src, ad, changed)
		}
		for _, s := range []string{c.Ambiguous, c.Unanswerable} {
			if c.topic.Normalize(s).Question != "" {
				t.Errorf("missed decline in %s", c.id())
			}
		}
	}
	for _, kind := range []string{"fact", "format", "role", "scenario"} {
		if kinds[kind] != 3 {
			t.Errorf("%s coverage", kind)
		}
	}
}
