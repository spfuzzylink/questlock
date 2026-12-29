package main

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/spfuzzylink/questlock/delegation"
)

func TestSecondScreenRegression(t *testing.T) {
	checkLayout(t, layoutLabels, queriesPin)
}

func TestLayoutDevelopmentRegression(t *testing.T) {
	checkLayout(t, developmentLabels, developmentPin)
}

func checkLayout(t *testing.T, raw []byte, pin string) {
	cs, err := labelledCases(raw, pin)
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
	if pin != developmentPin {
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
		refusal := pin == queriesPin && c.id() == "support_faq-short"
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
			if d.Status != "matched" || r == nil || r.Render(string(rune('A'+idx))) != want || !r.Supports(want) || r.Supports(c.Unsupported) || *req.Policy.Local.Spec.DailyTokenBudget != layoutBudget || req.SemanticReuse != nil {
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
