// Command feedback separates a business operator's blind stopwatch from
// the custodian's private mapping. It handles no prompts or answer text.
package main

import (
	"bufio"
	"bytes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/spfuzzylink/questlock/semantic"
)

var (
	invalid = errors.New("incomplete or mismatched review")
	alias   = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,63}$`)
	token   = regexp.MustCompile(`^[a-f0-9]{64}$`)
)

const resultsHeader = "ticket,operator,result,human_ms"

type job struct {
	ticket      string
	row, offset int
}
type batch struct {
	rows           [][]string
	jobs           []job
	private, queue bytes.Buffer
}

// Derive an opaque, study-specific ticket per displayed output and use
// ticket order for a random permutation. Keep the random key private.
func plan(cohort io.Reader, key []byte) (*batch, error) {
	if len(key) != 32 {
		return nil, invalid
	}
	study, err := semantic.ReadFieldStudy(cohort)
	if err != nil {
		return nil, err
	}
	var form bytes.Buffer
	if err = study.WriteFeedbackTemplate(&form); err != nil {
		return nil, err
	}
	b := new(batch)
	for i, line := range strings.Split(strings.TrimSpace(form.String()), "\n") {
		row := strings.Split(line, ",")
		b.rows = append(b.rows, row)
		if i == 0 {
			continue
		}
		for _, offset := range []int{3, 6} {
			if offset == 6 && !slices.Contains([]string{"A", "B", "clarify", "refuse"}, row[5]) {
				continue
			}
			mac := hmac.New(sha256.New, key)
			fmt.Fprintf(mac, "%s/%d", row[1], offset)
			b.jobs = append(b.jobs, job{hex.EncodeToString(mac.Sum(nil)), i, offset})
		}
	}
	if len(b.jobs) == 0 {
		return nil, invalid
	}
	slices.SortFunc(b.jobs, func(a, c job) int { return strings.Compare(a.ticket, c.ticket) })
	fmt.Fprintln(&b.private, "ticket,id,receipt,output")
	for _, j := range b.jobs {
		row := b.rows[j.row]
		arm := "fresh"
		if j.offset == 6 {
			arm = row[5]
		}
		fmt.Fprintf(&b.private, "%s,%s,%s,%s\n", j.ticket, row[0], row[1], arm)
		fmt.Fprintln(&b.queue, j.ticket)
	}
	return b, nil
}

func terminal(s string) bool { return s == "accepted" || s == "corrected" || s == "rejected" }

// Commands take effect when submitted. Include correction and rejection
// work. Never assign a verdict on a timeout, interruption or empty input.
func measure(in *bufio.Scanner, now func() time.Time) (string, int64, error) {
	if !in.Scan() || in.Text() != "start" {
		return "", 0, invalid
	}
	start := now()
	var active time.Duration
	for in.Scan() {
		end := now()
		if end.Before(start) || end.Sub(start) > 1e9*time.Millisecond-active {
			return "", 0, invalid
		}
		active += end.Sub(start)
		cmd := in.Text()
		if terminal(cmd) && active > 0 {
			return cmd, int64((active + time.Millisecond - 1) / time.Millisecond), nil
		}
		if cmd != "pause" || !in.Scan() || in.Text() != "resume" {
			return "", 0, invalid
		}
		start = now()
	}
	return "", 0, invalid
}

func review(queue io.Reader, op string, input io.Reader, prompt, output io.Writer, now func() time.Time) error {
	if !alias.MatchString(op) {
		return invalid
	}
	var tickets []string
	lines := bufio.NewScanner(queue)
	for lines.Scan() {
		id := lines.Text()
		if !token.MatchString(id) || len(tickets) >= 400000 || len(tickets) > 0 && id <= tickets[len(tickets)-1] {
			return invalid
		}
		tickets = append(tickets, id)
	}
	if len(tickets) == 0 || lines.Err() != nil {
		return invalid
	}
	if _, err := fmt.Fprintln(output, resultsHeader); err != nil {
		return err
	}
	in := bufio.NewScanner(input)
	for _, id := range tickets {
		if _, err := fmt.Fprintf(prompt, "Ticket %s\nEnter start before viewing. Use pause and resume for breaks. Finish with accepted, corrected or rejected.\n", id); err != nil {
			return err
		}
		result, ms, err := measure(in, now)
		if err != nil {
			return err
		}
		if _, err := fmt.Fprintf(output, "%s,%s,%s,%d\n", id, op, result, ms); err != nil {
			return err
		}
	}
	return nil
}

func (b *batch) join(results io.Reader) ([]byte, error) {
	s := bufio.NewScanner(results)
	if !s.Scan() || s.Text() != resultsHeader {
		return nil, invalid
	}
	// A review session takes one operator alias. Never splice another
	// person's rows into the session, even on a shared fallback.
	var operator string
	for _, j := range b.jobs {
		if !s.Scan() {
			return nil, invalid
		}
		r := strings.Split(s.Text(), ",")
		row := b.rows[j.row]
		if len(r) != 4 || r[0] != j.ticket || !alias.MatchString(r[1]) || operator != "" && operator != r[1] || !terminal(r[2]) {
			return nil, invalid
		}
		operator = r[1]
		ms, err := strconv.ParseInt(r[3], 10, 64)
		if err != nil || ms < 1 || ms > 1e9 || strconv.FormatInt(ms, 10) != r[3] {
			return nil, invalid
		}
		row[2], row[j.offset], row[j.offset+1] = r[1], r[2], r[3]
	}
	if s.Scan() || s.Err() != nil {
		return nil, invalid
	}
	var out bytes.Buffer
	for _, row := range b.rows {
		fmt.Fprintln(&out, strings.Join(row, ","))
	}
	return out.Bytes(), nil
}

// Leave an interrupted file intact. Never overwrite or silently resume it.
func exclusive(path string, write func(io.Writer) error) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	err = write(f)
	return errors.Join(err, f.Sync(), f.Close())
}
func save(path string, data []byte) error {
	return exclusive(path, func(w io.Writer) error { _, err := w.Write(data); return err })
}
func matches(path string, want []byte) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	got, err := io.ReadAll(io.LimitReader(f, int64(len(want))+1))
	return err == nil && bytes.Equal(got, want)
}

func run(a []string) error {
	if len(a) == 4 && a[0] == "review" {
		f, err := os.Open(a[1])
		if err != nil {
			return err
		}
		defer f.Close()
		return exclusive(a[3], func(w io.Writer) error { return review(f, a[2], os.Stdin, os.Stderr, w, time.Now) })
	}
	if !(len(a) == 3 && a[0] == "prepare" || len(a) == 5 && a[0] == "join") {
		return invalid
	}
	cohort, err := os.Open(a[1])
	if err != nil {
		return err
	}
	defer cohort.Close()
	path := func(name string) string { return filepath.Join(a[2], name) }
	key := make([]byte, 32)
	if a[0] == "prepare" {
		if _, err := rand.Read(key); err != nil {
			return err
		}
		b, err := plan(cohort, key)
		if err != nil {
			return err
		}
		if err := os.Mkdir(a[2], 0700); err != nil {
			return err
		}
		if err := save(path("private.key"), key); err != nil {
			return err
		}
		if err := save(path("private.csv"), b.private.Bytes()); err != nil {
			return err
		}
		return save(path("queue.txt"), b.queue.Bytes())
	}
	f, err := os.Open(path("private.key"))
	if err != nil {
		return err
	}
	defer f.Close()
	key, err = io.ReadAll(io.LimitReader(f, 33))
	if err != nil {
		return err
	}
	b, err := plan(cohort, key)
	if err != nil {
		return err
	}
	if !matches(path("private.csv"), b.private.Bytes()) || !matches(path("queue.txt"), b.queue.Bytes()) {
		return invalid
	}
	r, err := os.Open(a[3])
	if err != nil {
		return err
	}
	defer r.Close()
	data, err := b.join(r)
	if err != nil {
		return err
	}
	return save(a[4], data)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "Stopped. Check the field guide, cohort, commands and private files. Preserve any partial evidence for reconciliation.")
		os.Exit(1)
	}
}
