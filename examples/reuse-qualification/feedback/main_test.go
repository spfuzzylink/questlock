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
	for _, arm := range []string{"A", "B"} {
		input := strings.Replace(raw, ",A,", ","+arm+",", 1)
		b, err := plan(strings.NewReader(input), make([]byte, 32))
		if err != nil {
			t.Fatal(err)
		}
		if len(b.jobs) != 4 || strings.Contains(b.private.String(), "q4") || !strings.Contains(b.private.String(), ","+arm+"\n") {
			t.Fatal("incorrect audience")
		}
		var commands strings.Builder
		for i, j := range b.jobs {
			if !token.MatchString(j.ticket) || j.ticket != strings.Fields(b.queue.String())[i] {
				t.Fatal("queue")
			}
			verdict := "accepted"
			if j.offset == 6 {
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
		if strings.Contains(prompt.String(), "q1") || strings.Contains(prompt.String(), "candidate") || strings.Count(result.String(), ",2\n") != 4 {
			t.Fatal("timer or blinding")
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
		grades := func(name string) *bytes.Buffer {
			var w bytes.Buffer
			fmt.Fprintln(&w, "id,receipt,reviewer,truth,fresh_ok,sources_ok")
			for i, v := range []string{arm + ",true,YY", "clarify,true,YY", "fresh,true,na"} {
				fmt.Fprintf(&w, "q%d,%s,%s,%s\n", i+1, b.rows[i+1][1], name, v)
			}
			return &w
		}
		report, err := study.Evaluate(grades("one"), grades("two"), nil, bytes.NewReader(joined))
		if err != nil || report.Policy.Corrected != 1 || report.Fresh.Rejected != 1 || report.Policy.HumanMS != 6 || report.Status != "blocked" {
			t.Fatal("field join", err)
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
