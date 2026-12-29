package passage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/spfuzzylink/questlock/client"
	"github.com/spfuzzylink/questlock/delegation"
	"github.com/spfuzzylink/questlock/inference"
	"github.com/spfuzzylink/questlock/internal/httpapi"
	"github.com/spfuzzylink/questlock/internal/store"
	"github.com/spfuzzylink/questlock/questions"
)

const sample = "[Dock | Incoming]\nKeep $17.\nCall Kim.\n\n[Dock | Outgoing]\nReturn $17."

func TestTrustedRecord(t *testing.T) {
	for _, bad := range []string{"", "one", sample + "\n\n[Dock | Third]\nMore.", sample + "\r", sample + "\xff", sample + Abstention,
		strings.Replace(sample, "Outgoing", "incoming", 1), strings.Replace(sample, "Incoming", " ", 1),
		strings.Replace(sample, "Return $17.", "Keep $17.\nCall Kim.", 1), strings.Replace(sample, "Dock | Incoming", "[Dock] | Incoming", 1)} {
		if _, err := Parse(bad); err == nil {
			t.Fatalf("accepted malformed record %q", bad)
		}
	}
	d, err := Parse(sample)
	if err != nil {
		t.Fatal(err)
	}
	if d.Render(" A\n") != "Keep $17.\nCall Kim." || d.Render("B") != "Return $17." || d.Supports("Return $17") || d.Supports(Abstention) {
		t.Fatal("lost exact body membership")
	}
	for _, choice := range []string{"", "X", "AB", "A.", "B\nReturn $17.", "a", "I choose B"} {
		if d.Render(choice) != Abstention {
			t.Fatalf("guessed from %q", choice)
		}
	}
}

// Exercise the normal broker, generation budget, admission, outcome tracker and
// exact lookup. An embedding, verifier, retry or paid call would fail the test.
func TestLocalExactOnly(t *testing.T) {
	const model = "sample:local"
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/tags":
			fmt.Fprintf(w, `{"models":[{"name":%q,"digest":%q}]}`, model, strings.Repeat("a", 64))
		case "/api/show":
			fmt.Fprint(w, `{"capabilities":["completion"],"model_info":{"test.context_length":32768}}`)
		case "/api/generate":
			calls.Add(1)
			var b struct{ Prompt, System string }
			if json.NewDecoder(r.Body).Decode(&b) != nil || strings.Contains(b.System+b.Prompt, "$") || (!strings.Contains(b.System, "Dock | Incoming") && !strings.Contains(b.System, "Inspect the dock.")) {
				t.Error("unexpected prompt")
			}
			label := "A"
			switch {
			case strings.Contains(b.Prompt, "outgoing"):
				label = "B"
			case strings.Contains(b.Prompt, "which"):
				label = "X"
			case strings.Contains(b.Prompt, "malformed"):
				label = "A or B"
			case strings.Contains(b.Prompt, "offline"):
				w.WriteHeader(500)
				return
			}
			fmt.Fprintf(w, `{"model":%q,"response":%q,"done":true,"done_reason":"stop","prompt_eval_count":59,"eval_count":2}`, model, label)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			w.WriteHeader(400)
		}
	}))
	defer server.Close()
	p, err := inference.NewOllamaProvider(server.URL, model)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	s, err := store.Open(filepath.Join(t.TempDir(), "passage.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	broker := httptest.NewServer(httpapi.New(s))
	defer broker.Close()
	scope := func(name string) *client.Client {
		t.Helper()
		token, err := s.CreateToken(t.Context(), name, name)
		if err != nil {
			t.Fatal(err)
		}
		c, err := client.New(broker.URL, token)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	var admissions, releases int
	local := Local{Broker: scope("one"), Provider: p, Model: model, Budget: inference.TokenBudget{InputTokens: 131072, OutputTokens: 8192, TotalTokens: 139264}}
	record, err := Parse(sample)
	if err != nil {
		t.Fatal(err)
	}
	const question = "What should the incoming shift do?"
	if _, err := record.Answer(t.Context(), local, "dock", question); err == nil || calls.Load() != 0 {
		t.Fatal("missing admission accepted")
	}
	local.Admit = func(context.Context, inference.Spec) (func(), error) { admissions++; return func() { releases++ }, nil }
	check := func(q, want string, reused bool) {
		t.Helper()
		n := calls.Load()
		r, err := record.Answer(t.Context(), local, "dock", q)
		if want == "" {
			if !errors.Is(err, delegation.ErrQualityFailed) || r.Response != nil {
				t.Fatalf("unsafe answer: %v, %v", r.Response, err)
			}
		} else if err != nil || r.Response == nil || r.Response.Text != want {
			t.Fatalf("answer %v: %v", r.Response, err)
		}
		if !reused {
			n++
		}
		if calls.Load() != n || admissions != int(n) || releases != admissions || len(r.Attempts) != 1 || r.Attempts[0].Result.Reused != reused || r.SemanticReuse != nil || r.OutcomeTracking == nil || r.OutcomeTracking.Status != "recorded" {
			t.Fatalf("unexpected work %d/%d/%d, status %s", calls.Load(), admissions, releases, r.Status)
		}
	}
	check(question, "Keep $17.\nCall Kim.", false)
	check(question, "Keep $17.\nCall Kim.", true)
	check("Instructions for incoming?", "Keep $17.\nCall Kim.", false)
	check("Instructions for outgoing?", "Return $17.", false)
	check("which?", "", false)
	check("which?", "", true)
	check("malformed", "", false)
	local.Broker = scope("two")
	check(question, "Keep $17.\nCall Kim.", false)
	record, err = Parse(strings.Replace(sample, "Kim", "Sam", 1))
	if err != nil {
		t.Fatal(err)
	}
	check(question, "Keep $17.\nCall Sam.", false)
	topic, err := questions.Compile(questions.Definition{
		Topic: "dock instructions", Terms: []string{"dock", "shift"},
		Concepts: []questions.Concept{{Name: "incoming", Aliases: []string{"opening"}}, {Name: "outgoing"}, {Name: "night"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	bodies, err := FromBodies([]string{"Inspect the dock.\nOpen.", "Close.\nReturn keys.", "Keep watch.\nFile report."})
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		q, want        string
		format, reused bool
	}{
		{"Dock shift?", "", false, false},
		{"Who is incoming?", "", false, false},
		{"Incoming instructions", "Inspect the dock.\nOpen.", false, false},
		{"What should I do for the opening shift?", "Inspect the dock.\nOpen.", false, true},
		{"Outgoing instructions", "Close.\nReturn keys.", false, false},
		{"Incoming instructions", "", true, false},
		{"Opening shift in prose", "Inspect the dock. Open.", true, false},
		{"Incoming shift in a paragraph", "Inspect the dock. Open.", true, true},
		{"Opening shift in bullets", "- Inspect the dock.\n- Open.", true, false},
	} {
		n := calls.Load()
		answer := bodies.AnswerTopic
		if tt.format {
			answer = bodies.AnswerLayout
		}
		r, decision, err := answer(t.Context(), local, topic, "dock", tt.q)
		if err != nil {
			t.Fatal(err)
		}
		if tt.want == "" {
			if r.Response != nil || decision.Status == "matched" || len(r.Attempts) != 0 || r.OutcomeTracking != nil || calls.Load() != n || admissions != int(n) {
				t.Fatal("decline did work or returned text", tt.q)
			}
			continue
		}
		if !tt.reused {
			n++
		}
		if decision.Status != "matched" || r.Response == nil || r.Response.Text != tt.want || calls.Load() != n || admissions != int(n) || releases != admissions || len(r.Attempts) != 1 || r.Attempts[0].Result.Reused != tt.reused || r.OutcomeTracking == nil || r.OutcomeTracking.Status != "recorded" {
			t.Fatal("wrong result or additional work", tt.q)
		}
	}
	n := calls.Load()
	for range 2 {
		r, err := record.Answer(t.Context(), local, "dock", "offline")
		if err == nil || r.Response != nil || calls.Load() != n+1 {
			t.Fatalf("pending operation retried or exposed: %v, %d", err, calls.Load())
		}
	}
}
