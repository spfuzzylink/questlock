package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/spfuzzylink/questlock/protocol"
	"github.com/spfuzzylink/questlock/questions"
)

const questionHelp = `Usage: questlock question --topic PATH --input PATH
       questlock question quest

Check a single read-only lookup against a trusted topic. The topic is a
reviewed JSON vocabulary, the input is a short English question in a file.
Only a matched decision contains a canonical question. No answer is served,
model contacted or cache changed. A revision alone never authorizes access.`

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
	if paths["--topic"] == "" || paths["--input"] == "" {
		return errors.New("provide one topic and one question file")
	}
	data, err := replyFile(paths["--topic"], 65536)
	if err != nil {
		return errors.New("cannot read bounded UTF-8 topic file")
	}
	var d questions.Definition
	if protocol.DecodeDataJSON(data, &d) != nil {
		return errors.New("invalid topic JSON")
	}
	t, err := questions.Compile(d)
	if err != nil {
		return err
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
	_, err = fmt.Fprintln(out, "Two wordings share one question. A changed fact stays separate. No model calls or messages sent.")
	return err
}
