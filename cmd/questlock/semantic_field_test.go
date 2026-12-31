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
	// The same private cohort carries an additional response under a
	// separate blind ID. A correct refusal label cannot rescue bad wording.
	rows := strings.Split(strings.TrimSpace(run("--example")), "\n")
	rows[0] += ",candidate_id"
	rows[1] = strings.Replace(rows[1], ",A,", ",refuse,", 1) + ",q5"
	for i := 2; i < len(rows); i++ {
		rows[i] += ",na"
	}
	paired := write("paired", strings.Join(rows, "\n")+"\n")
	var pre semantic.FieldInventory
	if err := json.Unmarshal([]byte(run("--input", paired, "--preflight")), &pre); err != nil || pre.Assignments != 8 {
		t.Fatal(pre, err)
	}
	blind := run("--input", paired, "--queue")
	if strings.Contains(blind, "refuse") || strings.Count(blind, "\n") != 5 {
		t.Fatal("paired review queue")
	}
	var grades strings.Builder
	for _, row := range strings.Split(strings.TrimSpace(blind), "\n") {
		id, _, _ := strings.Cut(row, ",")
		suffix := map[string]string{"q1": ",first,refuse,true,YY", "q2": ",first,fresh,true,YY", "q3": ",first,fresh,true,na", "q5": ",first,refuse,false,YY"}[id]
		grades.WriteString(strings.Replace(row, ",,,,", suffix, 1) + "\n")
	}
	measured := strings.NewReplacer(",,,,refuse,,", ",ops,accepted,1,refuse,accepted,1", ",,,,", ",ops,accepted,1,").Replace(run("--input", paired, "--feedback-template"))
	response := run("--input", paired, "--first", write("paired1", grades.String()), "--second", write("paired2", strings.ReplaceAll(grades.String(), ",first,", ",second,")), "--feedback", write("measured", measured))
	var graded semantic.FieldReport
	if err := json.Unmarshal([]byte(response), &graded); err != nil || graded.Audit.Total.Refused != 0 || graded.Audit.Total.Regressions != 1 || graded.Status != "blocked" {
		t.Fatal(graded, err)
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
