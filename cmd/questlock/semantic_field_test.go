package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spfuzzylink/questlock/semantic"
)

func TestSemanticFieldCLI(t *testing.T) {
	dir := t.TempDir()
	write := func(name, data string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	run := func(args ...string) string {
		t.Helper()
		var out, diag bytes.Buffer
		if err := semanticCommandIO(append([]string{"field"}, args...), &out, &diag); err != nil || diag.Len() != 0 {
			t.Fatal(err, diag.String())
		}
		return out.String()
	}
	cohort := write("data", run("--example"))
	halted := write("drift", strings.Replace(run("--example"), ",complete,false", ",complete,true", 1))
	var inventory semantic.FieldInventory
	if json.Unmarshal([]byte(run("--input", halted, "--preflight")), &inventory) != nil || !inventory.ReviewHalted || !inventory.Drift {
		t.Fatal(inventory)
	}
	queue := run("--input", cohort, "--queue")
	first := strings.Replace(queue, ",,,,", ",one,A,true,YY", 1)
	first = strings.Replace(first, ",,,,", ",one,fresh,true,YY", 1)
	first = strings.Replace(first, ",,,,", ",one,fresh,true,na", 1)
	second := strings.ReplaceAll(first, "one,", "two,")
	form := run("--input", cohort, "--feedback-template")
	fb := strings.NewReplacer(",,,,A,,", ",op,accepted,1,A,accepted,1", ",,,,", ",op,accepted,1,").Replace(form)
	args := []string{"--input", cohort, "--first", write("first", first), "--second", write("second", second)}
	if rows := run(append(args, "--disputes")...); strings.Count(rows, "\n") != 1 {
		t.Fatal(rows)
	}
	var report semantic.FieldReport
	if err := json.Unmarshal([]byte(run(append(args, "--feedback", write("feedback", fb))...)), &report); err != nil || report.Status != "blocked" || report.Policy.Accepted != 3 {
		t.Fatal(err, report)
	}
	for _, v := range [][]string{{"--input", halted, "--queue"}, {"--input", halted, "--feedback-template"}, {}, {"--input", cohort}, {"--queue", "--example"}, {"--example", "--first", "sensitive"}, {"--example", "--input", cohort}, {"--input", "sensitive", "--queue"}, {"--input", cohort, "--feedback", "sensitive"}, {"--input", cohort, "--queue", "--tie", "sensitive"}, {"--unknown-sensitive"}} {
		var out, diag bytes.Buffer
		if err := semanticField(v, &out, &diag); err == nil || strings.Contains(err.Error(), "sensitive") || diag.Len() != 0 || out.Len() != 0 {
			t.Fatal(v, err)
		}
	}
	var h bytes.Buffer
	if err := semanticField([]string{"--help"}, &h, &h); err != nil || !strings.Contains(h.String(), "feedback-template") {
		t.Fatal(err, h.String())
	}
}
