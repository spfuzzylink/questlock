package shadow

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// These are diagnostic observations, never proof of correctness. Each
// strength is the unconditional model mass on the selected symbol.
type isolatedVote struct {
	symbol   string
	strength float64
}

func (v isolatedVote) valid(alphabet string) bool {
	return len(v.symbol) == 1 && strings.Contains(alphabet, v.symbol) && v.strength >= 0 && v.strength <= 1
}

// The three entailment tests compare policy to reply, finding to reply,
// and reply back to finding. Even a strong match cannot authorize reuse.
type evidenceScores struct{ Policy, Contradiction, Forward, Reverse float64 }

func (s evidenceScores) valid() bool {
	for _, x := range [...]float64{s.Policy, s.Contradiction, s.Forward, s.Reverse} {
		if !(x >= 0 && x <= 1) {
			return false
		}
	}
	return s.Policy+s.Contradiction <= 1.00001
}

// The first two reads have no access to the earlier customer's facts.
// The last read audits the original replies without seeing the new ticket.
// All are local to one immutable case. The study replays recorded reads.
type isolatedReader struct {
	support   func(policy, fact string, reply string) (evidenceScores, error)
	resolve   func(policy, question string) (string, error)
	challenge func(policy, question, fact string) (isolatedVote, error)
	compare   func(policy, question string, pair [2]Source) (isolatedVote, error)
	audit     func(policy string, pair [2]Source) (isolatedVote, error)
}

// Only the final letter is a class. Never interpret a partial generation,
// embedded command, or ambiguous delimiter as a second decision.
func parseFinding(line string) (string, string, bool) {
	note, tag, ok := strings.Cut(line, "|")
	note, tag = strings.TrimSpace(note), strings.TrimSpace(tag)
	if !ok || !utf8.ValidString(line) || len(line) > 512 || strings.IndexFunc(line, unicode.IsControl) >= 0 || normalize(note) == "" ||
		len(tag) != 1 || !strings.Contains("KMR", tag) {
		return "", "", false
	}
	return note, tag, true
}

// A detail supplied by the question itself cannot distinguish replies.
// Require at least one new policy term supported by the selected answer
// alone. Reject unaccounted policy details in the finding and new
// unsupported terms in the reply, even when both readers liked it.
// This lexical check cannot establish entailment or preserve word order.
func distinguishes(policy, question, fact string, pick, rival Source, scores evidenceScores) bool {
	evidence, given := anchors(policy), anchors(question)
	left, right := anchors(pick.A), anchors(rival.A)
	// For one unmatched term only, allow a paraphrase if the policy
	// supports the reply or the finding and reply entail each other.
	bridge := scores.Policy >= .9 || min(scores.Forward, scores.Reverse) >= .9
	if n := left.missing(evidence, given); n > 1 || n > 0 && !bridge {
		return false
	}
	original := anchors(pick.Q)
	gaps := 0
	unique := false
	for w := range anchors(fact) {
		if !evidence[w] || given[w] {
			continue
		}
		if !left[w] && right[w] {
			return false
		}
		if !left[w] && !original[w] {
			gaps++
		}
		if left[w] && !right[w] {
			unique = true
		}
	}
	return unique && (gaps == 0 || gaps == 1 && bridge)
}

func isolatedAction(choice, reason string) ContrastDecision {
	return ContrastDecision{Choice: choice, Reasons: [2]string{reason, reason}}
}

// H is an unresolved hold. It cannot send a reply, request generation,
// count as a clarification or contribute to reuse coverage.
func (r isolatedReader) decide(c Case, i int) (ContrastDecision, error) {
	if i < 0 || i >= len(c.Targets) {
		return ContrastDecision{}, fmt.Errorf("invalid target")
	}
	target := c.Targets[i]
	if target.State != "current" {
		return strictPolicy(c, i, nil)
	}
	e, q := c.Evidence, target.Q
	if normalize(e) == "" || normalize(q) == "" || len(c.Sources) != 2 || r.resolve == nil || r.challenge == nil || r.compare == nil || r.audit == nil || r.support == nil {
		return ContrastDecision{}, fmt.Errorf("incomplete comparison")
	}
	pair := [2]Source{c.Sources[0], c.Sources[1]}
	for _, src := range pair {
		if normalize(src.Q) == "" || normalize(src.A) == "" {
			return ContrastDecision{}, fmt.Errorf("empty source")
		}
	}
	line, err := r.resolve(e, q)
	if err != nil {
		return ContrastDecision{}, err
	}
	fact, kind, ok := parseFinding(line)
	if !ok {
		return isolatedAction("H", "unresolved evidence"), nil
	}
	check, err := r.challenge(e, q, fact)
	if err != nil {
		return ContrastDecision{}, err
	}
	choice, err := r.compare(e, q, pair)
	if err != nil {
		return ContrastDecision{}, err
	}
	if !check.valid("KMR") || !choice.valid("ABFMR") {
		return isolatedAction("H", "invalid judgment"), nil
	}
	// Agreement from a shared model is correlated. Use the product to
	// screen weak selections, never as a probability of correctness.
	if kind != check.symbol || check.strength < .5 && (kind != "K" || check.strength < 1.0/3 || check.strength*choice.strength < .25) {
		return isolatedAction("H", "unconfirmed action"), nil
	}
	switch kind {
	case "M", "R":
		if choice.symbol == "M" && kind == "R" || choice.symbol == "R" && kind == "M" {
			return isolatedAction("H", "conflicting actions"), nil
		}
		if kind == "M" {
			return isolatedAction("M", "missing customer fact"), nil
		}
		if choice.symbol != "R" || choice.strength < .50 {
			return isolatedAction("H", "disputed refusal"), nil
		}
		return isolatedAction("R", "unsupported or forbidden"), nil
	}
	if choice.symbol == "M" || choice.symbol == "R" || missingFact(e, pair[0], pair[1], q) != "" || clarificationReason(e, pair[0], pair[1], q) != "" {
		return isolatedAction("H", "disputed answerability"), nil
	}
	if choice.symbol == "F" || choice.strength < .5 {
		return isolatedAction("F", "no clear reply"), nil
	}
	j := int(choice.symbol[0] - 'A')
	pick, rival := pair[j], pair[1-j]
	if why := adaptiveChange(e, pick, rival.Q, q); why != "" {
		return isolatedAction("F", why), nil
	}
	if competingFocus(q, e, pick, rival) || reversedRoute(e, pick, q) {
		return isolatedAction("F", "competing focus or direction"), nil
	}
	scores, err := r.support(e, fact, pick.A)
	if err != nil {
		return ContrastDecision{}, err
	}
	if !scores.valid() {
		return isolatedAction("H", "invalid entailment read"), nil
	}
	if scores.Contradiction >= .5 {
		return isolatedAction("F", "possible contradiction"), nil
	}
	if !distinguishes(e, q, fact, pick, rival, scores) {
		return isolatedAction("F", "insufficient distinguishing evidence"), nil
	}
	source, err := r.audit(e, pair)
	if err != nil {
		return ContrastDecision{}, err
	}
	if !source.valid("YABN") || source.strength < .5 || source.symbol != "Y" && source.symbol != choice.symbol {
		return isolatedAction("F", "unconfirmed original"), nil
	}
	return isolatedAction(choice.symbol, "corroborated reply"), nil
}
