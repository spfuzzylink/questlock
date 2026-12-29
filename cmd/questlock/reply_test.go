package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spfuzzylink/questlock/replies"
)

func TestReplyCLI(t *testing.T) {
	const scope = "support/invitations"
	path := filepath.Join("..", "..", "examples", "approved-replies", "invitations.json")
	base := []string{"--catalog", path, "--scope", scope}
	file := filepath.Join(t.TempDir(), "draft")
	check := func(want replies.Status, args ...string) replies.Decision {
		t.Helper()
		var b bytes.Buffer
		err := replyCommandIO(append(base, args...), &b, &b)
		var got replies.Decision
		if err != nil || json.Unmarshal(b.Bytes(), &got) != nil || got.Status != want {
			t.Fatalf("want %s got %s err %v", want, b.String(), err)
		}
		if want != replies.Ready && (got.Text != "" || got.ID != "" || strings.Contains(b.String(), `"text"`)) {
			t.Error("blocked answer exposed")
		}
		return got
	}
	check(replies.Clarify)
	check(replies.Clarify, "--fact", "delivery=missing")
	check(replies.Conflict, "--fact", "delivery=missing", "--fact", "delivery=expired")
	check(replies.Unsupported, "--fact", "delivery=delivered")
	facts := []string{"--fact", "delivery=expired", "--fact", "audience=member"}
	answer := check(replies.Ready, facts...)
	if answer.ID != "expired-invitation" {
		t.Fatal("wrong approved response")
	}
	if err := os.WriteFile(file, []byte(answer.Text), 0600); err != nil {
		t.Fatal(err)
	}
	check(replies.Ready, append(facts, "--candidate", file)...)
	check(replies.Mismatch, "--fact", "delivery=missing", "--fact", "audience=member", "--candidate", file)
	if err := os.WriteFile(file, []byte(answer.Text+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	check(replies.Mismatch, append(facts, "--candidate", file)...)
	for _, args := range [][]string{{"quest"}, {"--help"}} {
		var b bytes.Buffer
		if err := replyCommandIO(args, &b, &b); err != nil || b.Len() == 0 {
			t.Fatal("missing demo or help")
		}
	}
}
func TestReplyCLIRejectsUntrustedInput(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "catalog")
	for _, bad := range []string{`null`, `{"scope":"secret","rules":[]}`, `{"scope":"secret","extra":"abc"}`, "\xff", strings.Repeat("x", 2<<20+1),
		`{"scope":"secret","ſcope":"test","rules":[{"id":"a","when":[{"key":"k","value":"v"}],"text":"secret"}]}`,
		`{"scope":"secret","Scope":"test","rules":[{"id":"a","when":[{"key":"k","value":"v"}],"text":"secret"}]}`,
		`{"scope":"test","rules":[{"id":"a","when":[{"key":"k","value":"v"}],"text":"secret","text":"ok"}]}`,
		`{"scope":"test","rules":[{"id":"a","when":[{"key":"k","value":"v"}],"text":"secret"}]} {}`} {
		if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		var b bytes.Buffer
		err := replyCommandIO([]string{"--catalog", path, "--scope", "test", "--fact", "k=v"}, &b, &b)
		if err == nil || strings.Contains(err.Error(), "secret") || b.Len() != 0 {
			t.Fatal("invalid or sensitive input not contained")
		}
	}
	for _, args := range [][]string{{}, {"--catalog", dir, "--scope", "test"}, {"--catalog", path, "--scope", "test", "--scope", "other"}, {"--candidate", ""}, {"--fact", "invalid"}} {
		var b bytes.Buffer
		if replyCommandIO(args, &b, &b) == nil || b.Len() != 0 {
			t.Fatal("invalid arguments accepted")
		}
	}
}

func TestReplyCatalogUnicode(t *testing.T) {
	path := filepath.Join(t.TempDir(), "catalog")
	for escaped, want := range map[string]string{
		`ask\ud800 now`: "", `\udfff`: "", `\ud83d\ude00`: "😀",
		`\\ud800`: `\ud800`, `\ufffd`: "�", "café": "café",
	} {
		data := `{"scope":"test","rules":[{"id":"a","when":[{"key":"k","value":"v"}],"text":"` + escaped + `"}]}`
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		var output bytes.Buffer
		err := replyCommandIO([]string{"--catalog", path, "--scope", "test", "--fact", "k=v"}, &output, &output)
		if want == "" {
			if err == nil || output.Len() != 0 {
				t.Errorf("accepted invalid Unicode %q", escaped)
			}
			continue
		}
		var d replies.Decision
		if err != nil || json.Unmarshal(output.Bytes(), &d) != nil || d.Status != replies.Ready || d.Text != want {
			t.Errorf("%q did not round trip: %s, %v", escaped, output.String(), err)
		}
	}
}
