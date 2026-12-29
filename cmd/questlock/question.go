package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/spfuzzylink/questlock/examples/reuse-qualification/passage"
	"github.com/spfuzzylink/questlock/protocol"
	"github.com/spfuzzylink/questlock/questions"
)

const questionHelp = `Usage: questlock question --topic PATH --input PATH
       questlock question --reviewed PATH --input PATH
       questlock question quest

Check a single read-only lookup against a trusted topic. The topic is a
reviewed JSON vocabulary, the input is a short English question in a file.
Use --topic to prepare a canonical question or --reviewed for a publisher-
reviewed catalog of three complete, authorized passages. Only a matched
catalog lookup supplies text. No model, network, cache or automatic sending.
Authorize access to the entire current catalog before looking up a question.`

func questionCommandIO(args []string, out, diagnostics io.Writer) error {
	if len(args) == 1 {
		switch args[0] {
		case "help", "-h", "--help":
			_, err := fmt.Fprintln(diagnostics, questionHelp)
			return err
		case "quest":
			return questionQuest(out)
		}
	}
	if len(args) != 4 {
		return errors.New("invalid question arguments, use question --help")
	}
	paths := map[string]string{args[0]: args[1], args[2]: args[3]}
	config := paths["--topic"]
	reviewed := paths["--reviewed"] != ""
	if reviewed {
		config = paths["--reviewed"]
	}
	if config == "" || paths["--input"] == "" {
		return errors.New("provide one topic and one question file")
	}
	data, err := replyFile(config, 65536)
	if err != nil {
		return errors.New("cannot read bounded UTF-8 topic file")
	}
	input, err := replyFile(paths["--input"], 2050)
	if err != nil {
		return errors.New("cannot read bounded UTF-8 question file")
	}
	// Permit a single terminal line ending from a text editor.
	n := len(input)
	if n > 0 && input[n-1] == '\n' {
		n--
		if n > 0 && input[n-1] == '\r' {
			n--
		}
	}
	if reviewed {
		var catalog struct {
			Definition questions.Definition `json:"definition"`
			Passages   []string             `json:"passages"`
			Layouts    bool                 `json:"layouts"`
		}
		if protocol.DecodeDataJSON(data, &catalog) != nil {
			return errors.New("invalid reviewed catalog JSON")
		}
		index, err := passage.BindReviewed(catalog.Definition, catalog.Passages, catalog.Layouts)
		if err != nil {
			return err
		}
		text, decision := index.Lookup(string(input[:n]))
		return json.NewEncoder(out).Encode(struct {
			questions.Decision
			Revision string `json:"revision"`
			Text     string `json:"text,omitempty"`
		}{decision, index.Revision(), text})
	}
	var d questions.Definition
	if protocol.DecodeDataJSON(data, &d) != nil {
		return errors.New("invalid topic JSON")
	}
	t, err := questions.Compile(d)
	if err != nil {
		return err
	}
	return json.NewEncoder(out).Encode(struct {
		questions.Decision
		Revision string `json:"revision"`
	}{t.Normalize(string(input[:n])), t.Revision()})
}

func questionQuest(out io.Writer) error {
	t, err := questions.Compile(questions.Definition{
		Topic: "invitation guidance", Terms: []string{"invitation", "invite", "link"},
		Concepts: []questions.Concept{{Name: "missing", Aliases: []string{"never arrived"}}, {Name: "expired", Aliases: []string{"timed out"}}},
	})
	if err != nil {
		return err
	}
	inputs := []string{"My invitation never arrived. What should I do?", "Please show me the guidance for a missing invite.", "My link expired. What do I do?", "What should I do about my invitation?", "What if my invitation is not missing?"}
	decisions := make([]questions.Decision, len(inputs))
	for i, q := range inputs {
		decisions[i] = t.Normalize(q)
	}
	if decisions[0].Status != "matched" || decisions[0] != decisions[1] || decisions[2].Status != "matched" || decisions[2] == decisions[0] || decisions[3].Status != "clarify" || decisions[4].Status != "unsupported" {
		return errors.New("question checks failed")
	}
	for i, d := range decisions {
		line := d.Status
		if d.Question != "" {
			line = d.Question
		}
		if _, err := fmt.Fprintf(out, "%s\n  %s\n", inputs[i], line); err != nil {
			return err
		}
	}
	index, err := passage.BindReviewed(questions.Definition{
		Topic: "member invitation guidance", Terms: []string{"invitation", "invite", "link"},
		Concepts: []questions.Concept{{Name: "missing", Aliases: []string{"never arrived"}}, {Name: "expired", Aliases: []string{"timed out"}}, {Name: "already used"}},
	}, []string{"An expired invitation needs a new link. Ask the workspace owner for a replacement.", "For a missing invitation, check your spam folder. Confirm the delivery address with the workspace owner.", "An invitation already used has been redeemed. Sign in with the account that accepted it."}, false)
	if err != nil {
		return err
	}
	missing, _ := index.Lookup(inputs[0])
	expired, _ := index.Lookup(inputs[2])
	if missing == "" || expired == "" || !index.Verify(inputs[1], missing) || index.Verify(inputs[2], missing) || index.Verify(inputs[3], expired) {
		return errors.New("reviewed lookup failed")
	}
	_, err = fmt.Fprintf(out, "\n%s\n%s\nTwo wordings share one answer. A changed fact stays separate. No model calls or messages sent.\n", missing, expired)
	return err
}
