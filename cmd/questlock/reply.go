package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/spfuzzylink/questlock/protocol"
	"github.com/spfuzzylink/questlock/replies"
)

const replyHelp = `Usage: questlock reply --catalog PATH --scope NAME [--fact key=value ...] [--candidate PATH]
       questlock reply quest

Use an authorized local catalog and trusted application facts. Only a ready
decision contains text. An optional candidate file must match byte for byte.
Catalog limit: 256 rules in 2 MiB. Candidate limit: 16 KiB.
No model, broker or network connection is used. No message is sent.`

func replyFile(path string, limit int64) ([]byte, error) {
	bad := errors.New("reply input must be a bounded regular UTF-8 file")
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > limit {
		return nil, bad
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, bad
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil || !os.SameFile(info, actual) {
		return nil, bad
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || int64(len(data)) > limit || !utf8.Valid(data) {
		return nil, bad
	}
	return data, nil
}

func replyCommandIO(args []string, out, diagnostics io.Writer) error {
	if len(args) == 1 && (args[0] == "help" || args[0] == "--help" || args[0] == "-h") {
		_, err := fmt.Fprintln(diagnostics, replyHelp)
		return err
	}
	if len(args) == 1 && args[0] == "quest" {
		return replyQuest(out)
	}
	bad := errors.New("invalid reply arguments; use reply --help")
	fs := flag.NewFlagSet("reply", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var facts []replies.Fact
	var path, scope, candidate string
	single := func(dest *string) func(string) error {
		return func(s string) error {
			if s == "" || *dest != "" {
				return bad
			}
			*dest = s
			return nil
		}
	}
	fs.Func("catalog", "approved replies JSON", single(&path))
	fs.Func("scope", "authorized scope", single(&scope))
	fs.Func("candidate", "exact draft file", single(&candidate))
	fs.Func("fact", "trusted field", func(s string) error {
		k, v, ok := strings.Cut(s, "=")
		if !ok || len(facts) >= 16 {
			return bad
		}
		facts = append(facts, replies.Fact{Key: k, Value: v})
		return nil
	})
	if fs.Parse(args) != nil || fs.NArg() != 0 || path == "" || scope == "" {
		return bad
	}
	data, err := replyFile(path, 2<<20)
	if err != nil {
		return err
	}
	var policy struct {
		Scope string         `json:"scope"`
		Rules []replies.Rule `json:"rules"`
	}
	// The shared decoder rejects unpaired surrogate escapes, duplicate keys
	// and noncanonical field names before Go can normalize the approved text.
	if protocol.DecodeDataJSON(data, &policy) != nil {
		return errors.New("invalid reply catalog JSON")
	}
	c, err := replies.New(policy.Scope, policy.Rules)
	if err != nil {
		return err
	}
	var result replies.Decision
	if candidate == "" {
		result = c.Resolve(scope, facts)
	} else {
		text, err := replyFile(candidate, 16384)
		if err != nil {
			return err
		}
		result = c.Verify(scope, facts, string(text))
	}
	return json.NewEncoder(out).Encode(result)
}

func replyQuest(out io.Writer) error {
	const scope = "support/invitations"
	missing := []replies.Fact{{Key: "delivery", Value: "missing"}}
	expired := []replies.Fact{{Key: "delivery", Value: "expired"}}
	c, err := replies.New(scope, []replies.Rule{
		{ID: "missing", When: missing, Text: "Check your spam folder and confirm the email address on your account."},
		{ID: "expired", When: expired, Text: "Ask the workspace owner for a new invitation link."},
	})
	if err != nil {
		return err
	}
	selected := c.Resolve(scope, missing)
	changed := c.Verify(scope, expired, selected.Text)
	unknown := c.Resolve(scope, nil)
	if selected.Status != replies.Ready || changed.Status != replies.Mismatch || changed.Text != "" || unknown.Status != replies.Clarify || unknown.Text != "" {
		return errors.New("approved reply check failed")
	}
	_, err = fmt.Fprintf(out, "Missing invitation: %s\nExpired link: previous reply withheld.\nUnknown delivery state: ask for clarification.\nNo model calls or messages sent.\n", selected.Text)
	return err
}
