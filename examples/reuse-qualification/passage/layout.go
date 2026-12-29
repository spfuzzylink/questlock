package passage

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/spfuzzylink/questlock/delegation"
	"github.com/spfuzzylink/questlock/inference"
	"github.com/spfuzzylink/questlock/questions"
)

// Layout is a publisher-approved rendering of a sequence of plain lines.
type Layout string

const (
	Paragraph Layout = "paragraph"
	Bullets   Layout = "bullets"
	Numbered  Layout = "numbered"
)

var layoutPhrase = regexp.MustCompile(`(?i)\b(paragraph|prose|bullet points|bullets|bulleted list|numbered steps|numbered list|numbered items)\b`)

// WithLayout binds the presentation and original approved lines to the
// snapshot. Only use it when the publisher has approved all renderings.
// The selection prompt is unchanged. The native response is still a letter.
func (d *Record) WithLayout(layout Layout) (*Record, error) {
	invalid := errors.New("expected three approved sequences and a supported layout")
	if d == nil || d.third == "" || layout != Paragraph && layout != Bullets && layout != Numbered {
		return nil, invalid
	}
	var text []string
	for _, body := range []string{d.bodies[0], d.bodies[1], d.third} {
		lines := strings.Split(body, "\n")
		if len(lines) < 2 || len(lines) > 64 {
			return nil, invalid
		}
		for i, s := range lines {
			if s == "" || strings.TrimSpace(s) != s {
				return nil, invalid
			}
			switch layout {
			case Bullets:
				lines[i] = "- " + s
			case Numbered:
				lines[i] = fmt.Sprintf("%d. %s", i+1, s)
			}
		}
		sep := "\n"
		if layout == Paragraph {
			sep = " "
		}
		text = append(text, strings.Join(lines, sep))
	}
	rendered, err := FromBodies(text)
	if err != nil {
		return nil, err
	}
	rendered.prompt = d.prompt
	rendered.revision = hash("layout-v1\x00" + string(layout) + "\x00" + d.revision + "\x00" + rendered.revision)
	return rendered, nil
}

// LayoutRequest recognizes one explicit presentation and one independent
// business concept. Reserve the layout phrases for this purpose in the topic.
// Only execute a matched request. Use the returned record's Provider for
// that request so the broker stores the approved rendered text.
func (d *Record) LayoutRequest(t *questions.Topic, task, input, model string, limits inference.TokenBudget) (*Record, delegation.Request, questions.Decision, error) {
	var empty delegation.Request
	layout, body, status := splitLayout(input)
	if status != "" {
		return nil, empty, questions.Decision{Status: status}, nil
	}
	rendered, err := d.WithLayout(layout)
	if err != nil {
		return nil, empty, questions.Decision{}, err
	}
	req, decision, err := rendered.TopicRequest(t, task, body, model, limits)
	if err != nil || decision.Status != "matched" {
		return nil, empty, decision, err
	}
	return rendered, req, decision, nil
}

func splitLayout(input string) (Layout, string, string) {
	if len(input) > 2048 {
		return "", "", "unsupported"
	}
	matches := layoutPhrase.FindAllStringIndex(input, 2)
	if len(matches) != 1 {
		status := "clarify"
		if len(matches) > 1 {
			status = "conflict"
		}
		return "", "", status
	}
	i, j := matches[0][0], matches[0][1]
	layout := Paragraph
	switch strings.ToLower(input[i:j]) {
	case "bullets", "bullet points", "bulleted list":
		layout = Bullets
	case "numbered steps", "numbered list", "numbered items":
		layout = Numbered
	}
	// Retain a boundary so that removing a format cannot join two words.
	body := input[:i] + " " + input[j:]
	return layout, body, ""
}
