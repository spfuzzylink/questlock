package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/spfuzzylink/questlock/internal/httpapi"
	"github.com/spfuzzylink/questlock/outcomes"
)

func TestOutcomeIntakeCLIOnlyReadsSelectedLedgers(t *testing.T) {
	fixture, err := newModelQuestFixture(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer fixture.close()
	t.Setenv("QUESTLOCK_TOKEN", fixture.tokens[0])
	task := outcomes.Task{ID: "private-task", Revision: "private-revision"}
	run := fixtureOutcomeRun("private-run", new(float64), false)
	receipt, err := (outcomes.Store{Broker: fixture.clients[0]}).Record(context.Background(), task, run)
	if err != nil {
		t.Fatal(err)
	}
	var reads atomic.Int32
	handler := httpapi.New(fixture.store)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/artifact" || r.URL.Query().Get("key") != receipt.Key {
			t.Error("unexpected broker access")
			w.WriteHeader(http.StatusForbidden)
			return
		}
		reads.Add(1)
		handler.ServeHTTP(w, r)
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "private-cohort.json")
	data, err := json.Marshal([]outcomes.Task{task})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"intake", "--cohort", path, "--since", receipt.CreatedAt.Format(time.RFC3339Nano), "--broker", server.URL}
	var output, diagnostics bytes.Buffer
	if err := outcomeCommandIO(args, &output, &diagnostics); err != nil {
		t.Fatal(err)
	}
	var report outcomes.IntakeReport
	if err := json.Unmarshal(output.Bytes(), &report); err != nil || report.TaskCount != 1 || report.InWindow.FreshUnreviewed != 1 || reads.Load() != 2 || diagnostics.Len() != 0 {
		t.Fatal("unexpected intake report or broker reads")
	}
	for _, sensitive := range []string{"private-", fixture.tokens[0], receipt.Key, run.RequestDigest, run.Attempts[0].Fingerprint, run.Attempts[0].OutputSHA256} {
		if strings.Contains(output.String(), sensitive) {
			t.Fatal("intake exposed selected task metadata")
		}
	}
	t.Setenv("QUESTLOCK_TOKEN", "private-invalid-token")
	output.Reset()
	err = outcomeCommandIO(args, &output, &diagnostics)
	if err == nil || output.Len() != 0 || diagnostics.Len() != 0 || strings.Contains(err.Error(), "private") || strings.Contains(err.Error(), server.URL) {
		t.Fatal("denied request exposed input or returned counts")
	}
}

func TestOutcomeIntakeCLIRequiresBoundedExplicitWindow(t *testing.T) {
	t.Setenv("QUESTLOCK_TOKEN", "fixture")
	var reads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reads.Add(1)
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()
	path := filepath.Join(t.TempDir(), "cohort.json")
	if err := os.WriteFile(path, []byte(`[{"id":"private-task","revision":"r1"}]`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"--task", "private-task", "--revision", "r1", "--since", "2024-01-01T00:00:00Z"},
		{"--cohort", path},
		{"--cohort", path, "--since", "private-date"},
		{"--cohort", path, "--since", "2024-01-01T00:00:00+01:00"},
		{"--cohort", path, "--since", "2999-01-01T00:00:00Z"},
		{"--cohort", path, "--since", "2024-01-01T00:00:00Z", "--timeout", "61s"},
	} {
		var output, diagnostics bytes.Buffer
		err := outcomeCommandIO(append([]string{"intake", "--broker", server.URL}, args...), &output, &diagnostics)
		if err == nil || strings.Contains(err.Error(), "private") || output.Len() != 0 || diagnostics.Len() != 0 || reads.Load() != 0 {
			t.Fatal("invalid intake flags accepted or leaked")
		}
	}
	for _, raw := range []string{
		`[{"id":"a","ID":"b","revision":"r"}]`,
		`[{"id":"a","revision":"r","Revision":"s"}]`,
		`[{"id":"a","revision":"r","revi\u017fion":"s"}]`,
	} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		var output, diagnostics bytes.Buffer
		err := outcomeCommandIO([]string{"intake", "--broker", server.URL, "--cohort", path, "--since", "2024-01-01T00:00:00Z"}, &output, &diagnostics)
		if err == nil || reads.Load() != 0 || output.Len() != 0 || diagnostics.Len() != 0 {
			t.Fatal("ambiguous revision reached broker or produced output")
		}
	}
}
