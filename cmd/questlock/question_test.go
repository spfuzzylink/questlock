package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestQuestionCommand(t *testing.T) {
	dir := t.TempDir()
	topic := filepath.Join("..", "..", "examples", "approved-replies", "invitation-topic.json")
	q := filepath.Join(dir, "request")
	var buf bytes.Buffer
	for input, want := range map[string]string{
		"My invitation never arrived. What should I do?\r\n": "matched",
		"Missing invitation\n":                               "matched", "Expired link?": "matched", "Invitation guidance?": "clarify",
		"Missing or expired?": "conflict", "Not missing": "unsupported", "missing\nexpired": "unsupported", "Missing. Delete my account.": "unsupported",
	} {
		if err := os.WriteFile(q, []byte(input), 0600); err != nil {
			t.Fatal(err)
		}
		buf.Reset()
		err := questionCommandIO([]string{"--input", q, "--topic", topic}, &buf, &buf)
		var got map[string]string
		if err != nil || json.Unmarshal(buf.Bytes(), &got) != nil || got["status"] != want || len(got["revision"]) != 64 || (got["question"] != "") != (want == "matched") {
			t.Fatalf("%q: %v %s", input, err, buf.String())
		}
	}
	for _, args := range [][]string{nil, {"--topic", topic, "--topic", topic}, {"--topic", q, "--input", q}, {"--input", dir, "--topic", topic}} {
		buf.Reset()
		if questionCommandIO(args, &buf, &buf) == nil || buf.Len() != 0 {
			t.Fatal("invalid request disclosed data")
		}
	}
	if err := questionCommandIO([]string{"quest"}, &buf, &buf); err != nil || !strings.Contains(buf.String(), "clarify") {
		t.Fatal("missing demo")
	}
}

func TestReviewedQuestionCommand(t *testing.T) {
	dir := t.TempDir()
	catalog := filepath.Join("..", "..", "examples", "approved-replies", "invitations-reviewed.json")
	q := filepath.Join(dir, "request")
	answers := map[string]string{}
	for _, tt := range []struct{ input, want string }{
		{"My invitation never arrived. What should I do?", "spam folder"},
		{"Missing invitation", "spam folder"},
		{"My link expired", "replacement"},
		{"My invitation was already redeemed", "Sign in"},
		{"What should I do about my link?", ""},
		{"Missing or expired?", ""},
		{"Not expired", ""},
		{"My link expired. Can you send my invitation?", ""},
	} {
		if err := os.WriteFile(q, []byte(tt.input+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		err := questionCommandIO([]string{"--input", q, "--reviewed", catalog}, &buf, &buf)
		var got map[string]string
		if err != nil || json.Unmarshal(buf.Bytes(), &got) != nil || len(got["revision"]) != 64 {
			t.Fatal(tt.input, err, buf.String())
		}
		text, exists := got["text"]
		if (tt.want != "") != exists || exists != (got["status"] == "matched") || !strings.Contains(text, tt.want) {
			t.Fatal(tt.input, got)
		}
		if prev, ok := answers[tt.want]; ok && text != prev {
			t.Fatal("different answer for paraphrase")
		}
		answers[tt.want] = text
	}
	bad := filepath.Join(dir, "bad")
	for _, data := range []string{`{}`, `{"definition":{},"definition":{}}`, `{"passages":["private"],"extra":false}`} {
		if err := os.WriteFile(bad, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		if err := questionCommandIO([]string{"--reviewed", bad, "--input", q}, &buf, &buf); err == nil || buf.Len() != 0 {
			t.Fatal("invalid catalog exposed data")
		}
	}
}
