package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func retainedFile(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "docs", "benchmarks", "reuse-qualification", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestRetainedScreen(t *testing.T) {
	cs, err := cases()
	if err != nil {
		t.Fatal(err)
	}
	read := func(name, want string) evidence {
		t.Helper()
		data := retainedFile(t, name)
		if hash(string(data)) != want {
			t.Fatalf("retained evidence changed: %s", name)
		}
		e, err := decodeEvidence(bytes.NewReader(data), cs)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	first := read("first-stop.json", "4100998fa0de04cf2de7905050ccd8e0339bf47db6da6e2632734589c53c232d")
	if !first.Rows[0].correct(cs[0]) || first.Rows[1].Reason != "resource_deferred" || !first.Rows[1].Recorded {
		t.Fatal("the original stop must remain visible")
	}
	for _, r := range first.Rows[2:] {
		if r.Status != "unattempted" {
			t.Fatal("unexpected work after deferral")
		}
	}
	e := read("observations.json", "9aedec8073ea9692e25bbe47ed839358282f33f05e7cc29dc59ac8f7d3b028b9")
	if !reflect.DeepEqual(first.Rows[0], e.Rows[0]) {
		t.Fatal("first source was replaced")
	}
	var out bytes.Buffer
	if err := report(&out, cs, e.Rows, e.Wall); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(out.Bytes(), retainedFile(t, "report.md")) {
		t.Fatal("offline metrics no longer reproduce the published report")
	}

	// Mutations exercise semantic validation independently of the file checksum.
	for _, mutate := range []func([]row){
		func(rows []row) { rows[0].Recorded = false },
		func(rows []row) { rows[0].Input = nil },
		func(rows []row) { rows[1].Work[0].InputTokens = nil },
		func(rows []row) { rows[1].Work[0].ReceiptKey = rows[1].Work[1].ReceiptKey },
		func(rows []row) { rows[2].Job = rows[0].Job },
		func(rows []row) { rows[2].Output = hash("changed") },
		func(rows []row) { rows[2].Generated = true },
		func(rows []row) { rows[3].Decisions = []string{"accept"} },
		func(rows []row) { rows[4].Job = rows[0].Job },
		func(rows []row) { rows[5].Embedding = rows[1].Embedding },
		func(rows []row) { rows[6].Route = "semantic" },
	} {
		var copy evidence
		raw, err := json.Marshal(e)
		if err != nil || json.Unmarshal(raw, &copy) != nil {
			t.Fatal("cannot copy fixture")
		}
		mutate(copy.Rows)
		if validateEvidence(copy, cs) == nil {
			t.Fatal("accepted altered evidence")
		}
	}
}

func TestRetainedSelectorScreen(t *testing.T) {
	cs, err := freshCases()
	if err != nil {
		t.Fatal(err)
	}
	data := retainedFile(t, "selector-observations.json")
	if hash(string(data)) != "ea7f0d5a1688dca4ac498fe64bc5bf20459bd74211b24b4faef7ca7f9288becd" {
		t.Fatal("selector evidence changed")
	}
	e, err := decodeEvidence(bytes.NewReader(data), cs)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := selectorReport(&out, cs, e); err != nil || !bytes.Equal(out.Bytes(), retainedFile(t, "selector-report.md")) {
		t.Fatalf("selector report did not reproduce: %v", err)
	}
	original, err := cases()
	if err != nil {
		t.Fatal(err)
	}
	if err := validateEvidence(e, original); err == nil {
		t.Fatal("selector data passed as original screen")
	}
	// Check each individual verdict against the native choice hash, separately
	// from the final answer. These receipts contain exactly A or B.
	checked := -1
	for i, r := range e.Rows {
		if len(r.Work) == 0 {
			continue
		}
		c := cs[(i/len(phases))%len(cs)]
		choice := ""
		switch r.Work[0].OutputSHA256 {
		case hash("A"):
			choice = "A"
		case hash("B"):
			choice = "B"
		default:
			t.Fatalf("unexpected choice at row %d", i)
		}
		want := c.Answer
		if r.Phase == "negative" {
			want = c.NegativeAnswer
		}
		if c.record.Render(choice) != want || (r.Decisions[0] == "accept") != (r.Phase == "positive") {
			t.Fatalf("decision mismatch at row %d", i)
		}
		checked = i
	}
	if checked < 0 {
		t.Fatal("no verdicts")
	}
	for _, mutate := range []func([]row){
		func(a []row) { a[checked].Work[0].Stage = "source" },
		func(a []row) { *a[checked].Work[0].OutputTokens = 17 },
		func(a []row) { a[checked].Work[0].ReceiptKey = "inference/v1/jobs/" + a[0].Job },
		func(a []row) { a[checked].Work = append(a[checked].Work, a[checked].Work[0]) },
		func(a []row) { a[6].Decisions = []string{"accept"} },
		func(a []row) { a[0].Output = hash("unknown passage") },
		func(a []row) { a[0].Reason = "abstained" },
		func(a []row) { *a[0].OutputTokens = 17 },
		func(a []row) { a[2].Input = a[0].Input },
		func(a []row) { a[3] = a[1] },
	} {
		var modified evidence
		if err := json.Unmarshal(data, &modified); err != nil {
			t.Fatal(err)
		}
		mutate(modified.Rows)
		if validateEvidence(modified, cs) == nil {
			t.Fatal("accepted altered selector evidence")
		}
	}
}

func TestRetainedBodyScreen(t *testing.T) {
	cs, err := bodyCases()
	if err != nil {
		t.Fatal(err)
	}
	read := func(name, pin string) evidence {
		t.Helper()
		b := retainedFile(t, name)
		if hash(string(b)) != pin {
			t.Fatalf("changed evidence: %s", name)
		}
		e, err := decodeEvidence(bytes.NewReader(b), cs)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	first := read("body-first-stop.json", "abdf2f7b71e767dff4a0e3e2193c6594bb3c7c978201b49b253a3d1cf2f62953")
	e := read("body-observations.json", "72211996c3bbaf58908a0daa80a0e9288634f431bf9f6be840e74579b6456d44")
	n := len(cs) * len(bodyPhases)
	if len(first.Wall) != 1 || len(e.Wall) != 2 || first.Wall["idle-1"] != e.Wall["idle-1"] ||
		!reflect.DeepEqual(first.Rows[:n], e.Rows[:n]) ||
		!first.Rows[80].Generated || first.Rows[80].Input != nil || first.Rows[80].Reason != "run_failed" ||
		e.Rows[n+3].Reason != "resource_deferred" || e.Rows[n+3].Generated {
		t.Fatal("stopped work or accounting changed")
	}
	for i, r := range first.Rows {
		if i > 80 && r.Status != "unattempted" || i >= n+4 && e.Rows[i].Status != "unattempted" {
			t.Fatal("work after stop")
		}
	}
	var out bytes.Buffer
	if err := bodyReport(&out, cs, e); err != nil || !bytes.Equal(out.Bytes(), retainedFile(t, "body-report.md")) {
		t.Fatalf("body report did not reproduce: %v", err)
	}
	if hash(string(retainedFile(t, "body-remaining.patch"))) != "acaa4c381172ff96d6b984dd047051eef3d554931bd874d5af452d130fd1c313" {
		t.Fatal("continuation driver changed")
	}
	verdicts := map[string]string{hash("YES"): "accept", hash("NO"): "reject"}
	for _, r := range e.Rows {
		for i, w := range r.Work {
			if i >= len(r.Decisions) || verdicts[w.OutputSHA256] != r.Decisions[i] || w.OutputTokens == nil || *w.OutputTokens > 16 {
				t.Fatalf("unconfirmed verdict %s/%s", r.Case, r.Phase)
			}
		}
	}
	for i, alter := range []func([]row){
		func(rs []row) { rs[7].Job = rs[1].Job },
		func(rs []row) { rs[6].Embedding = rs[1].Embedding },
		func(rs []row) { rs[4].Output = hash(abstain) },
		func(rs []row) { rs[0].Output = hash("arbitrary") },
		func(rs []row) { rs[n+3].Generated = true },
		func(rs []row) { rs[1].Work[0].InputTokens = nil },
	} {
		var mutated evidence
		if err := json.Unmarshal(retainedFile(t, "body-observations.json"), &mutated); err != nil {
			t.Fatal(err)
		}
		alter(mutated.Rows)
		if validateEvidence(mutated, cs) == nil {
			t.Errorf("accepted mutation %d", i)
		}
	}
}

func TestBodyHoldout(t *testing.T) {
	body, err := bodyCases()
	if err != nil {
		t.Fatal(err)
	}
	used := map[string]bool{}
	for _, load := range []func() ([]example, error){cases, freshCases} {
		previous, err := load()
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range previous {
			for _, s := range []string{c.Source, c.Positive, c.Negative, c.Answer, c.NegativeAnswer} {
				used[s] = true
			}
		}
	}
	for _, c := range body {
		if !c.record.Supports(c.Answer) || !c.record.Supports(c.NegativeAnswer) || c.Answer == c.NegativeAnswer {
			t.Fatal(c.id())
		}
		for _, s := range append([]string{c.Source, c.Positive, c.Negative, c.Ambiguous, c.Unanswerable}, c.Passages...) {
			if s == "" || used[s] {
				t.Errorf("reused or empty material in %s", c.id())
			}
			used[s] = true
		}
	}
}

func TestInterruptedQuestionTrial(t *testing.T) {
	cs, err := intentCases()
	if err != nil {
		t.Fatal(err)
	}
	raw := retainedFile(t, "intent-interrupted.json")
	var rs []row
	if hash(string(raw)) != "a8b7b981c35ceecf76a8b0366d7acce77ae5d75afba3320d0e1a520bf0e71bcf" || json.Unmarshal(raw, &rs) != nil || len(rs) != 112 {
		t.Fatal("interrupted evidence changed")
	}
	plan := planned(cs)
	seen := receipts{}
	var runs map[string]row
	var input, output int64
	var attempted, withheld, controls, rework int
	for i, r := range rs {
		want := plan.Rows[i]
		if want.Cell != r.Cell || want.Case != r.Case || want.Phase != r.Phase || want.Worker != r.Worker {
			t.Fatal("wrong recorded position")
		}
		c := cs[i/len(bodyPhases)]
		if r.Phase == "source" {
			runs = map[string]row{}
		}
		switch r.Status {
		case "started":
			if i != 111 || r.Phase != "negative" || r.Case != "onboarding-long" {
				t.Fatal("lost the pending claim")
			}
		case "withheld":
			if !dependentPhase(r.Phase) || runs["source"].correct(c) {
				t.Fatal("incorrect withholding")
			}
			withheld++
		case "complete":
			attempted++
			if !validIntent(c, r, runs, seen) {
				t.Fatalf("invalid completed row %d", i)
			}
			if r.Phase == "unsupported" {
				controls++
			} else if !r.correct(c) {
				rework++
			}
			if r.Generated {
				input += *r.Input
				output += *r.OutputTokens
			}
		default:
			t.Fatal(r.Status)
		}
		runs[r.Phase] = r
	}
	if attempted != 101 || withheld != 10 || controls != 9 || rework != 6 || input != 8120 || output != 70 {
		t.Fatal("interruption totals changed")
	}
}

func TestRetainedLayout(t *testing.T) {
	cs, err := layoutCases()
	if err != nil {
		t.Fatal(err)
	}
	raw := retainedFile(t, "layout-observations.json")
	if hash(string(raw)) != "dce5dd01464cc0abadd2dd371b3cfb60ece54285d96d704c59d78bb237d37b6a" {
		t.Fatal("layout evidence changed")
	}
	e, err := decodeEvidence(bytes.NewReader(raw), cs)
	if err != nil || len(e.Rows) != 576 {
		t.Fatalf("bad retained layout evidence: %v", err)
	}
	var out bytes.Buffer
	if err := intentReport(&out, cs, e); err != nil || !bytes.Equal(out.Bytes(), retainedFile(t, "layout-report.md")) {
		t.Fatalf("layout report is not reproducible: %v", err)
	}
	var input, output int64
	for _, cell := range cells {
		var keys, exact, declines, calls, controls int
		var in, generated int64
		for _, r := range e.Rows {
			if r.Cell != cell {
				continue
			}
			if r.Status != "complete" || r.Embedding != nil || len(r.Work) != 0 {
				t.Fatal("unexpected work or missing result", cell, r.Case, r.Phase)
			}
			switch r.Route {
			case "key":
				keys++
			case "exact":
				exact++
			case "decline":
				declines++
			case "withheld":
				controls++
			case "fresh":
				calls++
				in += *r.Input
				generated += *r.OutputTokens
			}
		}
		if keys != 12 || exact != 24 || declines != 48 || controls != 12 || calls != 48 || in > layoutBudget.InputTokens || generated > layoutBudget.OutputTokens {
			t.Fatal(cell, keys, exact, declines, controls, calls, in, generated)
		}
		input += in
		output += generated
	}
	if input != 45512 || output != 384 || input+8120+8192 > 524288 || output+70+16 > 32768 {
		t.Fatal("unexpected cumulative usage", input, output)
	}
	for _, mutate := range []func([]row){
		func(rs []row) { rs[1].Job = rs[3].Job },
		func(rs []row) { rs[1].Output = rs[3].Output },
		func(rs []row) { rs[1].Generated = true },
		func(rs []row) { rs[2].Recorded = false },
		func(rs []row) { rs[3].Job = rs[0].Job },
		func(rs []row) { rs[4].Guards = nil },
		func(rs []row) { rs[6].Input = nil },
		func(rs []row) { rs[7].Job = rs[0].Job },
		func(rs []row) { rs[11].Decisions = []string{"accept"} },
	} {
		copy := e
		copy.Rows = append([]row(nil), e.Rows...)
		mutate(copy.Rows)
		if validateEvidence(copy, cs) == nil {
			t.Fatal("accepted invalid replay, usage or decline")
		}
	}
}

func TestRetainedBound(t *testing.T) {
	cs, err := boundCases()
	if err != nil {
		t.Fatal(err)
	}
	raw := retainedFile(t, "bound-observations.json")
	if hash(string(raw)) != "1400c7e52f3a34e5a9aed68903cd576dcf80e9e705b1462fb4a1a1985b532cb9" {
		t.Fatal("bound evidence changed")
	}
	e, err := decodeEvidence(bytes.NewReader(raw), cs)
	if err != nil || len(e.Rows) != 576 {
		t.Fatalf("bad retained bound evidence: %v", err)
	}
	var out bytes.Buffer
	if err := intentReport(&out, cs, e); err != nil || !bytes.Equal(out.Bytes(), retainedFile(t, "bound-report.md")) {
		t.Fatalf("bound report is not reproducible: %v", err)
	}
	var input, output int64
	for _, cell := range cells {
		var keys, exact, declines, calls, controls int
		var in, generated int64
		for _, r := range e.Rows {
			if r.Cell != cell {
				continue
			}
			if r.Status != "complete" || r.Embedding != nil || len(r.Work) != 0 {
				t.Fatal("unexpected work or missing result", cell, r.Case, r.Phase)
			}
			switch r.Route {
			case "key":
				keys++
			case "exact":
				exact++
			case "decline":
				declines++
			case "withheld":
				controls++
			case "fresh":
				calls++
				in += *r.Input
				generated += *r.OutputTokens
			}
		}
		if keys != 12 || exact != 24 || declines != 48 || controls != 12 || calls != 48 || in > boundBudget.InputTokens || generated > boundBudget.OutputTokens {
			t.Fatal(cell, keys, exact, declines, controls, calls, in, generated)
		}
		input += in
		output += generated
	}
	if input != 40800 || output != 384 || input+45512+8120+8192 > 524288 || output+384+70+16 > 32768 {
		t.Fatal("unexpected cumulative usage", input, output)
	}
	for _, mutate := range []func([]row){
		func(rs []row) { rs[1].Job = rs[3].Job },
		func(rs []row) { rs[1].Output = rs[3].Output },
		func(rs []row) { rs[1].Generated = true },
		func(rs []row) { rs[2].Recorded = false },
		func(rs []row) { rs[3].Job = rs[0].Job },
		func(rs []row) { rs[4].Guards = nil },
		func(rs []row) { rs[6].Input = nil },
		func(rs []row) { rs[7].Job = rs[0].Job },
		func(rs []row) { rs[11].Decisions = []string{"accept"} },
	} {
		copy := e
		copy.Rows = append([]row(nil), e.Rows...)
		mutate(copy.Rows)
		if validateEvidence(copy, cs) == nil {
			t.Fatal("accepted invalid replay, usage or decline")
		}
	}
}
