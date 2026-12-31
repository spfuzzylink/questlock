package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/spfuzzylink/questlock/semantic"
)

func sample(t *testing.T) string {
	t.Helper()
	var w bytes.Buffer
	if err := semantic.WriteFieldExample(&w); err != nil {
		t.Fatal(err)
	}
	return w.String()
}

func TestBlindFeedback(t *testing.T) {
	raw := sample(t)
	for _, arm := range []string{"A", "B", "clarify", "refuse"} {
		input := strings.Replace(raw, ",A,", ","+arm+",", 1)
		shortcut := arm == "clarify" || arm == "refuse"
		if shortcut {
			rows := strings.Split(strings.TrimSpace(input), "\n")
			rows[0] += ",candidate_id"
			rows[1] += ",q5"
			for i := 2; i < len(rows); i++ {
				rows[i] += ",na"
			}
			input = strings.Join(rows, "\n") + "\n"
			if _, err := plan(strings.NewReader(strings.Replace(input, ",q5\n", ",na\n", 1)), make([]byte, 32)); err == nil {
				t.Fatal("allocated a ticket without a separate output", arm)
			}
		}
		b, err := plan(strings.NewReader(input), make([]byte, 32))
		if err != nil {
			t.Fatal(arm, err)
		}
		queue := strings.Split(strings.TrimSuffix(b.queue.String(), "\n"), "\n")
		if len(b.jobs) != 4 || len(queue) != 4 || strings.Contains(b.private.String(), "q4") || strings.Contains(b.private.String(), "q5") {
			t.Fatal("incorrect audience")
		}
		var commands strings.Builder
		var candidateTicket string
		for i, j := range b.jobs {
			if !token.MatchString(j.ticket) || j.ticket != queue[i] {
				t.Fatal("queue")
			}
			verdict := "accepted"
			if j.offset == 6 {
				candidateTicket = j.ticket
				if !strings.Contains(b.private.String(), j.ticket+",q1,"+b.rows[1][1]+","+arm+"\n") {
					t.Fatal("candidate ticket lost the original case or receipt", arm)
				}
				verdict = "corrected"
			} else if j.row == 2 {
				verdict = "rejected"
			}
			fmt.Fprintf(&commands, "start\npause\nresume\n%s\n", verdict)
		}
		var prompt, result bytes.Buffer
		tick := 0
		at := time.Now()
		now := func() time.Time {
			// 600us + 600us, interrupted by a 10s break. Round once.
			if tick%4 == 2 {
				at = at.Add(10 * time.Second)
			} else {
				at = at.Add(600 * time.Microsecond)
			}
			tick++
			return at
		}
		if err := review(strings.NewReader(b.queue.String()), "operator", strings.NewReader(commands.String()), &prompt, &result, now); err != nil {
			t.Fatal(err)
		}
		for _, hidden := range []string{"q1", "q5", "candidate", "clarify", "refuse"} {
			if strings.Contains(prompt.String(), hidden) {
				t.Fatal("prompt leaked", hidden)
			}
		}
		if strings.Count(result.String(), ",2\n") != 4 {
			t.Fatal("timer")
		}
		incomplete := strings.Replace(result.String(), candidateTicket+",operator,corrected,2\n", "", 1)
		if _, err := b.join(strings.NewReader(incomplete)); err == nil {
			t.Fatal("accepted missing candidate timing", arm)
		}
		joined, err := b.join(strings.NewReader(result.String()))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(joined), ",operator,accepted,2,"+arm+",corrected,2\n") || !bytes.Contains(joined, []byte(",rejected,2,fresh,,\n")) {
			t.Fatal("pairing")
		}
		study, err := semantic.ReadFieldStudy(strings.NewReader(input))
		if err != nil {
			t.Fatal(err)
		}
		var blind bytes.Buffer
		if err := study.WriteReviewQueue(&blind); err != nil {
			t.Fatal(err)
		}
		grades := func(name string) *bytes.Buffer {
			var w bytes.Buffer
			values := map[string]string{
				"q1": arm + ",true,YY",
				"q2": "clarify,true,YY",
				"q3": "fresh,true,na",
				"q5": arm + ",false,YY", // Right action, incorrect generated text.
			}
			for line := range strings.Lines(blind.String()) {
				id, _, _ := strings.Cut(line, ",")
				w.WriteString(strings.Replace(line, ",,,,", ","+name+","+values[id], 1))
			}
			return &w
		}
		report, err := study.Evaluate(grades("one"), grades("two"), nil, bytes.NewReader(joined))
		if err != nil || report.Policy.Corrected != 1 || report.Fresh.Rejected != 1 || report.Policy.HumanMS != 6 || report.Status != "blocked" {
			t.Fatal("field join", err)
		}
		if shortcut && (report.Audit.Total.Proposed != 0 || report.Audit.Total.Regressions != 1) {
			t.Fatal("incorrect text must fail independently of matching action", arm)
		}
		if _, err := study.Evaluate(grades("operator"), grades("two"), nil, bytes.NewReader(joined)); err == nil {
			t.Fatal("role overlap")
		}
	}
}

func TestHaltAndBind(t *testing.T) {
	dir := t.TempDir()
	input := sample(t)
	path := func(s string) string { return filepath.Join(dir, s) }
	write := func(s, body string) {
		t.Helper()
		if err := os.WriteFile(path(s), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(s string) string {
		t.Helper()
		b, err := os.ReadFile(path(s))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	setup := []string{"prepare", path("in"), path("work")}
	for _, change := range []string{"unresolved,false", "complete,true"} {
		write("in", strings.Replace(input, "complete,false", change, 1))
		if run(setup) == nil {
			t.Fatal("did not stop")
		}
		if _, err := os.Stat(path("work")); !os.IsNotExist(err) {
			t.Fatal("wrote a stopped batch")
		}
	}
	write("in", input)
	if err := run(setup); err != nil {
		t.Fatal(err)
	}
	if run(setup) == nil {
		t.Fatal("overwrote study")
	}
	queue := read("work/queue.txt")
	rows := []string{resultsHeader}
	for _, id := range strings.Fields(queue) {
		rows = append(rows, id+",worker,accepted,200")
	}
	if len(rows) != 5 {
		t.Fatal("expected 4 tasks")
	}
	valid := strings.Join(rows, "\n") + "\n"
	join := []string{"join", path("in"), path("work"), path("out"), path("final")}
	for _, bad := range []string{valid + rows[1] + "\n", strings.Join(rows[:4], "\n"), strings.Replace(valid, rows[1], rows[2], 1), strings.Replace(valid, ",200", ",0", 1), strings.Replace(valid, "accepted", "unknown", 1), strings.Replace(valid, "worker", "!bad", 1)} {
		write("out", bad)
		if run(join) == nil {
			t.Fatal("bad feedback")
		}
	}
	// A fallback has a single output, so per-pair checks alone would
	// miss a splice on this ticket.
	for _, line := range strings.Split(read("work/private.csv"), "\n") {
		f := strings.Split(line, ",")
		if len(f) == 4 && f[1] == "q2" {
			write("out", strings.Replace(valid, f[0]+",worker,", f[0]+",other,", 1))
			if run(join) == nil {
				t.Fatal("accepted another operator on shared work")
			}
		}
	}
	write("out", valid)
	for _, file := range []string{"work/private.csv", "work/queue.txt", "work/private.key", "in"} {
		orig := read(file)
		changed := orig + "x"
		if file == "in" {
			changed = strings.Replace(orig, ",1800,", ",1801,", 1)
		}
		write(file, changed)
		if run(join) == nil {
			t.Fatal("mismatch", file)
		}
		write(file, orig)
	}
	if err := run(join); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path("final")); err != nil || run(join) == nil {
		t.Fatal("missing or overwritten report")
	}
}

func TestInterruptedTiming(t *testing.T) {
	for _, commands := range []string{"", "start", "accepted", "start\npause\naccepted", "start\nunknown", "start\naccepted"} {
		var out bytes.Buffer
		if err := review(strings.NewReader(strings.Repeat("a", 64)), "op", strings.NewReader(commands), &bytes.Buffer{}, &out, func() time.Time { return time.Time{} }); err == nil || strings.Contains(out.String(), "accepted") {
			t.Fatal("imputed feedback", commands)
		}
	}
}
