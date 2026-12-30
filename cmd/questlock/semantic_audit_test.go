package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spfuzzylink/questlock/semantic"
)

func TestAuditCLI(t *testing.T) {
	var out, diag bytes.Buffer
	if err := semanticCommandIO([]string{"audit", "--example"}, &out, &diag); err != nil {
		t.Fatal(err)
	}
	example := out.String()
	out.Reset()
	if err := semanticAudit([]string{"--input", "-", "--json"}, strings.NewReader(example), &out, &diag); err != nil {
		t.Fatal(err)
	}
	var r semantic.AuditReport
	if err := json.Unmarshal(out.Bytes(), &r); err != nil || r.Total.Policy != 370 || r.Status != "blocked" || r.Total.Wrong != 1 || r.Total.First != 2 {
		t.Fatal(err, out.String())
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "test.json")
	if err := os.WriteFile(path, []byte(example), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"audit", "--demo"}, {"audit", "--input", path}} {
		out.Reset()
		if err := semanticCommandIO(args, &out, &diag); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(out.String(), "Wrong proposals: 1/2") || !strings.Contains(out.String(), "unsafe_reuse") {
			t.Fatal(out.String())
		}
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 {
		t.Fatal(err, files)
	}
	for _, args := range [][]string{{}, {"--example", "--demo"}, {"--demo", "--input", path}, {"--example", "--json"}, {"--input", "-"}, {"--live"}, {"--input", filepath.Join(dir, "missing")}, {"--demo", "extra"}} {
		out.Reset()
		err := semanticAudit(args, strings.NewReader(`{"password":"private"}`), &out, io.Discard)
		if err == nil || out.Len() != 0 || strings.Contains(err.Error(), "private") {
			t.Fatal(args, err)
		}
	}
}

func TestAuditCLIIndependentSample(t *testing.T) {
	plan := auditExample()
	plan.Population = "observed"
	sample := plan.Rows[0]
	plan.Rows = nil
	for i := 0; i < 299; i++ {
		sample.ID = fmt.Sprint(i)
		sample.Cluster = sample.ID
		plan.Rows = append(plan.Rows, sample)
	}
	data, err := json.Marshal(plan)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err = semanticAudit([]string{"--input", "-", "--json"}, bytes.NewReader(data), &out, io.Discard); err != nil {
		t.Fatal(err)
	}
	var r semantic.AuditReport
	if err = json.Unmarshal(out.Bytes(), &r); err != nil || r.Total.FirstReturns != 299 || r.Status != "shadow_only" {
		t.Fatal(err, r)
	}
}

func TestAuditCLIBounds(t *testing.T) {
	p := auditExample()
	p.Groups = append(p.Groups, "empty")
	p.Rows = p.Rows[:1]
	for _, wrong := range []bool{false, true} {
		if wrong {
			p.Rows[0].Action = "B"
		}
		data, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if err = semanticAudit([]string{"--input", "-"}, bytes.NewReader(data), &out, io.Discard); err != nil {
			t.Fatal(err)
		}
		text := out.String()
		if !strings.Contains(text, "representative, independent first observations") ||
			!strings.Contains(text, "empty • 0 proposals on first cluster observations • zero-error bound unavailable • savings bound unavailable") ||
			strings.Contains(text, "error upper bound 97.5%") == wrong ||
			!strings.Contains(text, "savings lower bound -") || !strings.Contains(text, "synthetic_population") {
			t.Fatal(text)
		}
	}
}
