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
