package shadow

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCanonicalTrace(t *testing.T) {
	file := filepath.Join(t.TempDir(), "sample.json")
	for _, value := range []string{`{"Status":"complete"}`, `{"private":"text"}`, `{"Status":"","Status":"","In":0,"Out":0,"MS":0,"WaitMS":0}`, `{}{}`} {
		if err := os.WriteFile(file, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
		if canonical(file, &Event{}) == nil {
			t.Fatalf("accepted %s", value)
		}
	}
}

const retained = "../../../docs/benchmarks/reuse-qualification/shadow"

func TestRetainedShadow(t *testing.T) {
	s, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for path, pin := range map[string]string{"trace.json": "22c5949db61c0d7e297e659a9997635863aebd18b62e504864eafb0e21eb681a", "grades.json": "f11016e6d7b18115b802e8b53004b8f35dcaa6f53e320d0d7d8064357d3b0325"} {
		data, err := os.ReadFile(filepath.Join(retained, path))
		if err != nil || digest(data) != pin {
			t.Fatalf("changed %s: %v", path, err)
		}
	}
	want, err := os.ReadFile(filepath.Join(retained, "report.md"))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := Replay(&buf, s, retained, false); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatal("retained report does not match observations")
	}
	buf.Reset()
	if err := Replay(&buf, s, retained, true); err != nil {
		t.Fatal(err)
	}
	var r Report
	if err = json.Unmarshal(buf.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if len(r.Grid) != 112 || r.Audit.Groups["all"].Wrong != 1 || r.Audit.Groups["all"].Correct != 0 {
		t.Fatal("lost held-out failure")
	}
}

func BenchmarkFitAndCalibrate(b *testing.B) {
	s, err := Load()
	if err != nil {
		b.Fatal(err)
	}
	var tr Trace
	if err := canonical(filepath.Join(retained, "trace.json"), &tr); err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		Models(s, tr.Cosines)
	}
}
