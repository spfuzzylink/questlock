package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"time"

	"github.com/spfuzzylink/questlock/admission"
	"github.com/spfuzzylink/questlock/client"
	"github.com/spfuzzylink/questlock/internal/httpapi"
	"github.com/spfuzzylink/questlock/internal/store"

	"github.com/spfuzzylink/questlock/examples/reuse-qualification/shadow"
	"github.com/spfuzzylink/questlock/inference"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStudyPreflight(t *testing.T) {
	s, err := shadow.Load()
	if err != nil {
		t.Fatal(err)
	}
	tr := shadow.Plan(s)
	if len(tr.Index)*6 > 512 || 4*answerCap.InputTokens+controlCap.InputTokens != 524288 || 4*answerCap.OutputTokens+controlCap.OutputTokens != 32768 {
		t.Fatal("invalid study limits")
	}
	if len(tr.Attempts) != 224 || len(tr.Controls) != 56 {
		t.Fatal("incomplete plan")
	}
	for _, c := range s.Audit {
		for i, target := range c.Targets {
			for _, joint := range []bool{false, true} {
				spec := studySpec(c, i, joint)
				plan, err := inference.BuildPlan(spec)
				if err != nil {
					t.Fatal(err)
				}
				if !strings.Contains(plan.Request.Prefix+plan.Request.Input, c.Evidence) || spec.Provider != "ollama" || spec.DailyTokenBudget != &answerCap {
					t.Fatal("missing evidence, wrong provider or cap")
				}
				if !joint && spec.Input != target.Q {
					t.Fatal("baseline input changed")
				}
			}
		}
	}
	dir := filepath.Join(t.TempDir(), "existing")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := liveStudy(dir); !os.IsExist(err) {
		t.Fatal("must refuse existing directory")
	}
}

// Exercise the real exact path and factorized source receipt. The simulated
// provider deliberately prefers a previously wrong answer on the joint pass.
// It must not overwrite fresh work or cause generation on an exact repeat.
func TestIsolatedStudyWorker(t *testing.T) {
	var generations atomic.Int32
	local := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "" {
			t.Error("credential at fixture")
		}
		switch r.URL.Path {
		case "/api/version":
			fmt.Fprint(w, `{"version":"0.40.3"}`)
		case "/api/tags":
			fmt.Fprintf(w, `{"models":[{"name":%q,"digest":%q},{"name":%q,"digest":%q}]}`, model, weights, embedModel, embedWeights)
		case "/api/show":
			fmt.Fprint(w, `{"capabilities":["completion"],"template":"local","system":"local","model_info":{"test.context_length":32768}}`)
		case "/api/generate":
			generations.Add(1)
			var req struct{ Prompt, System string }
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Error(err)
			}
			text := "Rosa sorts the mail."
			switch {
			case strings.Contains(req.Prompt, "Previous"):
				text = "B"
			case strings.Contains(req.System, "answer_assessment"):
				text = `{"answer_assessment":"wrong role","verdict":"reject","answer_covers_current":false,"unchanged_facts":false,"same_output_contract":true}`
			case strings.Contains(req.System, "supported") && strings.Contains(req.System, "complete"):
				text = `{"verdict":"accept","supported":true,"complete":true}`
			case strings.Contains(req.Prompt, "Bex"):
				t.Error("fresh saw previous answer")
			}
			json.NewEncoder(w).Encode(map[string]any{"model": model, "done": true, "done_reason": "stop", "prompt_eval_count": 51, "eval_count": 3, "response": text})
		default:
			t.Errorf("unexpected endpoint %s", r.URL.Path)
			w.WriteHeader(400)
		}
	}))
	defer local.Close()
	db, err := store.Open(filepath.Join(t.TempDir(), "private.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	broker := httptest.NewServer(httpapi.New(db))
	defer broker.Close()
	token, err := db.CreateToken(t.Context(), "study", "test")
	if err != nil {
		t.Fatal(err)
	}
	b, err := client.New(broker.URL, token)
	if err != nil {
		t.Fatal(err)
	}
	p, err := inference.NewOllamaProvider(local.URL, model)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	w, err := newWorker(b, p, local.URL, admission.SourceFunc(func(context.Context) (admission.Snapshot, error) {
		return admission.Snapshot{Known: true, At: time.Now(), CPUCapacityMilli: 2000, LoadCapacityMilli: 2000, AvailableMemoryBytes: 2 << 30, MemoryPressure: admission.Normal}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	c := shadow.Case{ID: "stage", Family: "onboarding", Length: "short", Evidence: "Rosa sorts the mail. Tim delivers it.",
		Sources: []shadow.Source{{Q: "Who sorts the mail?", A: "Rosa sorts the mail."}, {Q: "Who delivers the mail?", A: "Bex delivers mail."}},
		Targets: []shadow.Target{{Q: "Who sorts mail?", State: "current"}, {Q: "Who sorts the mail today?", State: "current"}, {State: "denied"}, {State: "pending"}}}
	plan := shadow.Plan(shadow.Study{Audit: []shadow.Case{c}})
	log := &privateLog{f: testLog(t).file}
	for i := range c.Targets {
		if err := measureTrial(t.Context(), w, c, i, &plan.Attempts[i], log); err != nil {
			t.Fatal(err)
		}
	}
	a := plan.Attempts[0]
	if a.Fresh.Hash != hash("Rosa sorts the mail.") || a.Fresh.Hash != a.Exact.Hash || a.Joint.Choice != "B" || generations.Load() != 4 {
		t.Fatal(a, generations.Load())
	}
	controlToken, err := db.CreateToken(t.Context(), "checker", "control")
	if err != nil {
		t.Fatal(err)
	}
	controlBroker, err := client.New(broker.URL, controlToken)
	if err != nil {
		t.Fatal(err)
	}
	// As in collect, the control has its own scope and budget.
	checker, err := newWorker(controlBroker, p, local.URL, admission.SourceFunc(func(context.Context) (admission.Snapshot, error) {
		return admission.Snapshot{Known: true, At: time.Now(), CPUCapacityMilli: 2000, LoadCapacityMilli: 2000, AvailableMemoryBytes: 2 << 30, MemoryPressure: admission.Normal}, nil
	}))
	if err != nil {
		t.Fatal(err)
	}
	for i := range c.Targets {
		if err := measureControl(t.Context(), checker, c, i, shadow.Similarity{}, &plan.Controls[i]); err != nil {
			t.Fatal(err)
		}
	}
	if plan.Controls[0].SourceIn != 51 || plan.Controls[1].SourceIn != 0 || generations.Load() != 7 {
		t.Fatal(plan.Controls, generations.Load())
	}
	if _, err := runInference(t.Context(), w, studySpec(c, 0, false), &a.Exact, false, true); err != nil || a.Exact.Hash != a.Fresh.Hash {
		t.Fatal("shadow changed exact reply", err)
	}
}

func TestIndexStopCanBeReplayed(t *testing.T) {
	s, err := shadow.Load()
	if err != nil {
		t.Fatal(err)
	}
	tr := shadow.Plan(s)
	reject := func(context.Context, inference.Spec) (func(), error) { return nil, inference.ErrAdmissionDeferred }
	event := &tr.Index[0].Calls[0]
	if _, err := studyEmbedding(t.Context(), reject, nil, "unreachable", event); err != inference.ErrAdmissionDeferred {
		t.Fatal(err)
	}
	if event.MS < event.WaitMS || event.Status != "error" {
		t.Fatal(event)
	}
	if _, err := tr.Validate(s, nil); err != nil {
		t.Fatal(err)
	}
}
