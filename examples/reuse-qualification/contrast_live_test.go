package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/spfuzzylink/questlock/examples/reuse-qualification/shadow"
)

// Exercise the collector before the independent proof cases are frozen.
func contrastTestCases(t *testing.T) []shadow.Case {
	t.Helper()
	s, err := shadow.Load()
	if err != nil {
		t.Fatal(err)
	}
	return s.Audit
}

func TestContrastPlan(t *testing.T) {
	cs := contrastTestCases(t)
	tr := contrastPlan(cs)
	want := shadow.Plan(shadow.Study{Audit: cs})
	if len(tr.Attempts) != 224 || len(tr.WallMS) != 0 {
		t.Fatal("unexpected contrast plan")
	}
	for i, a := range tr.Attempts {
		row := want.Attempts[i]
		row.Joint = shadow.Event{Status: "blocked"}
		if a != row || a.Profile != cells[i/56] {
			t.Fatalf("trial %d changed: %+v", i, a)
		}
	}
	for _, c := range cs {
		for i, target := range c.Targets {
			s := studySpec(c, i, false)
			if s.Input != target.Q || s.Instructions != answerTask || s.DailyTokenBudget != &answerCap {
				t.Fatal("fresh task or ledger changed")
			}
		}
	}
	if err := run([]string{"--contrast-live", "relative"}); err == nil {
		t.Fatal("accepted relative path")
	}
	if err := recordContrast(t.Context(), t.TempDir(), cs, nil); !os.IsExist(err) {
		t.Fatalf("must refuse existing directory: %v", err)
	}
}

func TestContrastProfiles(t *testing.T) {
	cs := contrastTestCases(t)
	want := contrastPlan(cs)
	dir := filepath.Join(t.TempDir(), "run")
	n := 0
	err := recordContrast(t.Context(), dir, cs, func(_ context.Context, name string, rows []shadow.Trial, _ *privateLog) (int64, error) {
		if n >= len(cells) || name != cells[n] || !slices.Equal(rows, want.Attempts[56*n:56*(n+1)]) {
			t.Fatalf("unexpected profile %q at %d", name, n)
		}
		n++
		return int64(n), nil
	})
	if err != nil || n != 4 {
		t.Fatalf("measured %d profiles: %v", n, err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "trace.json"))
	if err != nil {
		t.Fatal(err)
	}
	var tr contrastTrace
	if err := json.Unmarshal(data, &tr); err != nil {
		t.Fatal(err)
	}
	for i, name := range cells {
		if tr.WallMS[name] != int64(i+1) {
			t.Errorf("missing or misplaced wall time for %s", name)
		}
	}
}

func TestContrastStopPreservesRedactedTrace(t *testing.T) {
	cs := contrastTestCases(t)
	dir := filepath.Join(t.TempDir(), "run")
	const answer = "private synthetic answer"
	stop := errors.New("unconfirmed exact replay")
	var calls int
	err := recordContrast(t.Context(), dir, cs, func(ctx context.Context, name string, rows []shadow.Trial, l *privateLog) (int64, error) {
		calls++
		if name != "idle-1" || len(rows) != 56 || rows[0].ID != cs[0].Key(0) {
			t.Fatal("unexpected profile or retry")
		}
		rows[0].Fresh = shadow.Event{Status: "complete", In: 10, Out: 3, Hash: hash(answer)}
		if err := l.save(struct{ ID, Hash, Text string }{rows[0].ID, rows[0].Fresh.Hash, answer}); err != nil {
			t.Fatal(err)
		}
		rows[0].Exact.Status = "error"
		return 37, stop
	})
	if !errors.Is(err, stop) || calls != 1 {
		t.Fatalf("expected single stop, got %d calls: %v", calls, err)
	}
	for _, path := range []string{dir, filepath.Join(dir, "private.jsonl"), filepath.Join(dir, "trace.json")} {
		if info, err := os.Stat(path); err != nil || info.Mode().Perm()&0077 != 0 {
			t.Fatal("missing or exposed output", err)
		}
	}
	private, err := os.ReadFile(filepath.Join(dir, "private.jsonl"))
	if err != nil || !bytes.Contains(private, []byte(answer)) || !bytes.Contains(private, []byte(hash(answer))) {
		t.Fatal("missing private answer or hash", err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "trace.json"))
	if err != nil || bytes.Contains(data, []byte(answer)) {
		t.Fatal("missing trace or exposed answer", err)
	}
	var tr contrastTrace
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&tr); err != nil {
		t.Fatal(err)
	}
	if len(tr.WallMS) != 1 || tr.WallMS["idle-1"] != 37 || len(tr.Attempts) != 224 ||
		tr.Attempts[0].Fresh.Hash != hash(answer) || tr.Attempts[0].Exact.Status != "error" {
		t.Fatal("partial measurement lost")
	}
	for i, row := range contrastPlan(cs).Attempts {
		if i > 0 && tr.Attempts[i] != row {
			t.Fatalf("unexpected work on trial %d", i)
		}
	}
}
