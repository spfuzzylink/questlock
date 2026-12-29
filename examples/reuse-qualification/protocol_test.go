package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/spfuzzylink/questlock/admission"
	"github.com/spfuzzylink/questlock/client"
	"github.com/spfuzzylink/questlock/examples/reuse-qualification/passage"
	"github.com/spfuzzylink/questlock/inference"
	"github.com/spfuzzylink/questlock/internal/httpapi"
	"github.com/spfuzzylink/questlock/internal/store"
	"github.com/spfuzzylink/questlock/questions"
)

func testLog(t *testing.T) *journal {
	t.Helper()
	f, err := os.CreateTemp(t.TempDir(), "events")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { f.Close() })
	return &journal{file: f}
}

// Exercise the adapters, shared SQLite accounting and router using synthetic
// loopback replies. No installed server, weights or network access required.
func TestPairedWorkflows(t *testing.T) {
	t.Run("intent", func(t *testing.T) { testPair(t, false, true) })
	t.Run("body", func(t *testing.T) { testPair(t, true, true) })
	t.Run("factorized", func(t *testing.T) { testPair(t, false, false) })
	t.Run("selector", func(t *testing.T) { testPair(t, true, false) })
}

func testPair(t *testing.T, selector, body bool) {
	cs, err := cases()
	intent := body && !selector
	if intent {
		selector = true
		d, err := questions.Compile(questions.Definition{Topic: "procedure", Concepts: []questions.Concept{{Name: "pickup", Aliases: []string{"collection"}}, {Name: "delivery"}, {Name: "exchange"}}})
		if err != nil {
			t.Fatal(err)
		}
		texts := []string{"Pickup at desk.", "Delivery to home.", "Exchange on site."}
		record, err := passage.FromBodies(texts)
		if err != nil {
			t.Fatal(err)
		}
		c := example{Family: "support_faq", Length: "short", topic: d, record: record, Passages: texts, Source: "Give me pickup instructions", Positive: "What is the procedure for collection?", Negative: "Delivery instructions", Ambiguous: "What is the procedure?", Unanswerable: "Pickup for ten customers", Answer: texts[0], NegativeAnswer: texts[1], Unsupported: "Pickup at home."}
		cs = []example{c, c}
		cs[1].Length = "long"
	} else if body {
		cs, err = bodyCases()
	} else if selector {
		cs, err = freshCases()
	}
	phases := phasesFor(cs)
	if err != nil {
		t.Fatal(err)
	}
	var embeds, calls atomic.Int64
	var refuse atomic.Bool
	fixture := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("credential sent to model")
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/version":
			io.WriteString(w, `{"version":"0.40.3"}`)
		case "/api/tags":
			fmt.Fprintf(w, `{"models":[{"name":%q,"digest":%q},{"name":%q,"digest":%q}]}`, model, weights, embedModel, embedWeights)
		case "/api/show":
			fmt.Fprintf(w, `{"capabilities":["completion","embedding"],"template":%q,"system":%q,"model_info":{"test.context_length":32768}}`, strings.Repeat("x", 1482), strings.Repeat("y", 68))
		case "/api/embed":
			embeds.Add(1)
			fmt.Fprintf(w, `{"model":%q,"embeddings":[[1,0]],"prompt_eval_count":17}`, embedModel)
		case "/api/generate":
			calls.Add(1)
			var b struct {
				Prompt, System, Model string
				Think                 bool
			}
			if json.NewDecoder(r.Body).Decode(&b) != nil || b.Think || b.Model != model {
				t.Error("unexpected native request")
			}
			text := ""
			switch {
			case intent:
				switch strings.TrimPrefix(b.Prompt, "\n\nTask:\n") {
				case "Return the procedure for pickup.":
					text = "A"
				case "Return the procedure for delivery.":
					text = "B"
				}
			case body && b.System == pairInstructions:
				var pair [2]string
				if json.Unmarshal([]byte(strings.TrimPrefix(b.Prompt, "\n\nTask:\n")), &pair) != nil {
					t.Error("invalid question pair")
				}
				text = "NO"
				for _, c := range cs {
					if pair == [2]string{c.Source, c.Positive} {
						text = "YES"
					}
					if strings.Contains(b.Prompt, c.Answer) || strings.Contains(b.Prompt, c.NegativeAnswer) {
						t.Error("body leaked into pair check")
					}
				}
			case body:
				for _, c := range cs {
					if b.System != c.record.Prompt() {
						continue
					}
					q := strings.TrimPrefix(b.Prompt, "\n\nTask:\n")
					want := c.Answer
					switch q {
					case c.Unanswerable, c.Ambiguous:
						text = "X"
						continue
					case c.Negative:
						want = c.NegativeAnswer
					case c.Source, c.Positive:
					default:
						t.Error("unknown body question")
					}
					for _, choice := range []string{"A", "B", "C"} {
						if c.record.Render(choice) == want {
							text = choice
						}
					}
				}
			case selector:
				for _, c := range cs {
					if b.System != c.record.Prompt() {
						continue
					}
					if strings.Contains(b.System, c.Answer) || strings.Contains(b.System, c.NegativeAnswer) {
						t.Error("key leaked")
					}
					q := strings.TrimPrefix(b.Prompt, "\n\nTask:\n")
					want := c.Answer
					if q == c.Negative {
						want = c.NegativeAnswer
					} else if q != c.Source && q != c.Positive {
						t.Error("unknown task")
					}
					text = "A"
					if c.record.Render("B") == want {
						text = "B"
					}
				}
			case strings.Contains(b.System, "source-answer validity checker"):
				text = `{"verdict":"accept","supported":true,"complete":true}`
				var data struct {
					Answer string `json:"cached_answer"`
				}
				if err := json.Unmarshal([]byte(strings.TrimPrefix(b.Prompt, "\n\nTask:\n")), &data); err != nil {
					t.Error(err)
				}
				for _, c := range cs {
					if data.Answer == c.Unsupported {
						text = `{"verdict":"reject","supported":false,"complete":false}`
					}
				}
			case strings.Contains(b.System, "answer_assessment"):
				text = `{"answer_assessment":"Same required content.","verdict":"accept","answer_covers_current":true,"unchanged_facts":true,"same_output_contract":true}`
				for _, c := range cs {
					if strings.Contains(b.Prompt, c.Negative) {
						text = `{"answer_assessment":"Different request.","verdict":"reject","answer_covers_current":false,"unchanged_facts":false,"same_output_contract":true}`
					}
				}
			default:
				for _, c := range cs {
					if strings.Contains(b.Prompt, c.Source) || strings.Contains(b.Prompt, c.Positive) {
						text = c.Answer
					}
					if strings.Contains(b.Prompt, c.Negative) {
						text = c.NegativeAnswer
					}
				}
			}
			if refuse.Load() && strings.HasSuffix(b.Prompt, cs[0].Positive) {
				text = "X"
			}
			if text == "" {
				t.Error("missing fixture response")
			}
			n := 19
			if selector {
				n = 2
			}
			json.NewEncoder(w).Encode(map[string]any{"model": model, "response": text, "done": true, "done_reason": "stop", "prompt_eval_count": 59, "eval_count": n})
		default:
			t.Errorf("unexpected endpoint %s", r.URL.Path)
			w.WriteHeader(400)
		}
	}))
	defer fixture.Close()
	s, err := store.Open(filepath.Join(t.TempDir(), "private.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	server := httptest.NewServer(httpapi.New(s))
	defer server.Close()
	source := admission.SourceFunc(func(context.Context) (admission.Snapshot, error) {
		return admission.Snapshot{Known: true, At: time.Now(), CPUCapacityMilli: 2000, LoadCapacityMilli: 2000, AvailableMemoryBytes: 2 << 30, MemoryPressure: admission.Normal}, nil
	})
	var pool []measureFunc
	for i := range 2 {
		token, err := s.CreateToken(t.Context(), fmt.Sprintf("test-%d", i), "paired")
		if err != nil {
			t.Fatal(err)
		}
		b, err := client.New(server.URL, token)
		if err != nil {
			t.Fatal(err)
		}
		p, err := inference.NewOllamaProvider(fixture.URL, model)
		if err != nil {
			t.Fatal(err)
		}
		defer p.Close()
		w, err := newWorker(b, p, fixture.URL, source)
		if err != nil {
			t.Fatal(err)
		}
		pool = append(pool, w.measure)
	}
	e := planned(cs)
	rows := e.Rows[3*len(cs)*len(phases):]
	if err := schedule(t.Context(), "loaded-2", cs, rows, pool, testLog(t)); err != nil {
		for _, r := range rows {
			if r.Status == "error" {
				t.Logf("%+v", r)
			}
		}
		t.Fatal(err)
	}
	// The same offline verifier used for retained live evidence must accept
	// the complete journal and reject any double-charged exact replay.
	for _, cell := range cells {
		e.Wall[cell] = 60000
	}
	if err := validateEvidence(e, cs); err != nil {
		t.Fatal(err)
	}
	if intent {
		if calls.Load() != 8 || embeds.Load() != 0 {
			t.Fatalf("unexpected model calls %d/%d", calls.Load(), embeds.Load())
		}
		for i, r := range rows {
			if r.Status != "complete" || r.Phase != "unsupported" && !r.correct(cs[i/len(phases)]) {
				t.Fatalf("intent outcome %+v", r)
			}
		}
		for i, route := range []string{"fresh", "key", "exact", "fresh", "decline", "decline", "fresh", "exact", "fresh", "decline", "decline", "withheld"} {
			if rows[i].Route != route {
				t.Errorf("phase %d got %s", i, rows[i].Route)
			}
		}
		rows[1].Job = rows[3].Job
		if validateEvidence(e, cs) == nil {
			t.Fatal("accepted unrelated replay")
		}
		return
	}
	rows[2].Embedding = rows[1].Embedding
	if validateEvidence(e, cs) == nil {
		t.Fatal("accepted embedding work on exact replay")
	}
	rows[2].Embedding = nil
	n := 0
	for i, r := range rows {
		if r.Status != "complete" || r.Phase != "unsupported" && !r.correct(cs[i/len(phases)]) {
			t.Fatalf("bad answer %+v", r)
		}
		if r.Phase == "positive" && r.Route == "semantic" {
			n++
		}
		if (r.Phase == "exact" || r.Phase == "fresh_exact") && (r.Route != "exact" || r.Generated || len(r.Work) != 0 || r.Embedding != nil) {
			t.Fatalf("exact replay %+v", r)
		}
		if r.Phase == "unsupported" && r.Route != "withheld" {
			t.Fatalf("unsupported control %+v", r)
		}
	}
	expected := int64(36)
	if body {
		expected = 60
	}
	if n == 0 || embeds.Load() != expected || calls.Load() < 60 {
		t.Fatalf("hits %d embeddings %d calls %d", n, embeds.Load(), calls.Load())
	}

	if selector && !body {
		// A refusal must not be exposed, indexed, repeated as a model call,
		// or mistaken for a successful service or execution error.
		c := cs[0]
		c.Family += "_decline"
		refuse.Store(true)
		e := planned([]example{c})
		e.Wall[cells[0]] = 60000
		for i := range 3 {
			if err := pool[0](t.Context(), c, &e.Rows[i]); err != nil {
				t.Fatalf("phase %d: %v", i, err)
			}
		}
		for _, r := range e.Rows[1:3] {
			if r.Reason != "abstained" || r.Indexed || r.correct(c) {
				t.Fatalf("unsafe refusal %+v", r)
			}
		}
		if !exactReplay(e.Rows[1], e.Rows[2]) {
			t.Fatal("refusal was regenerated")
		}
		if err := validateEvidence(e, []example{c}); err != nil {
			t.Fatal(err)
		}
	}
}
