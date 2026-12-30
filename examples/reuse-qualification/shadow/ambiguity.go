package shadow

import (
	"fmt"
	"strings"
)

// AmbiguityPolicy is a post hoc shadow experiment. Only the additional
// clarification path bypasses the existing direction and reader checks.
func AmbiguityPolicy() (Policy, error) {
	base, err := FocusedPolicy()
	if err != nil {
		return nil, err
	}
	return ambiguityBefore(checkDirection(base)), nil
}

func ambiguityBefore(base Policy) Policy {
	return func(c Case, i int, read reader) (ContrastDecision, error) {
		if i < 0 || i >= len(c.Targets) || len(c.Sources) != 2 {
			return ContrastDecision{}, fmt.Errorf("invalid ambiguity request")
		}
		if c.Targets[i].State != "current" {
			return strictPolicy(c, i, read)
		}
		if reason := clarificationReason(c.Evidence, c.Sources[0], c.Sources[1], c.Targets[i].Q); reason != "" {
			return ContrastDecision{Choice: "M", Reasons: [2]string{reason, reason}}, nil
		}
		return base(c, i, read)
	}
}

// A relative clause can express the discriminator with different
// words. Keep the full reader checks in that case.
func clarificationReason(evidence string, a, b Source, q string) string {
	for _, clause := range strings.FieldsFunc(q, func(r rune) bool { return strings.ContainsRune(".!;\n", r) }) {
		parts := tokens(clause)
		for i, w := range parts {
			if i > 0 && i+1 < len(parts) && (w == "which" || w == "that" || w == "who" || w == "whose") {
				return ""
			}
		}
	}
	if omittedCondition(evidence, a, b, q) {
		return "missing condition between competing source questions"
	}
	if missingAlternative(evidence, a, b, q) {
		return "missing distinction between parallel evidence clauses"
	}
	return ""
}

// Look for two different modifiers in the same position beside a
// requested term. Require each pair in its own source question and an
// evidence clause with a distinguishing word from its answer. This is
// lexical support only. Unseen synonyms can still select a branch.
func missingAlternative(evidence string, a, b Source, q string) bool {
	q = strings.TrimSpace(q)
	if !strings.HasSuffix(q, "?") || strings.Count(q, "?") != 1 || strings.ContainsAny(q, "!;:\n") ||
		formatRequest.MatchString(q) || negate.MatchString(q) || extraQuestion.MatchString(strings.ToLower(q)) || amount.MatchString(q) {
		return false
	}
	x, y, t, e := anchors(a.Q), anchors(b.Q), anchors(q), anchors(evidence)
	for w := range t {
		// Respect setup, third alternatives and other evidence details.
		if e[w] && !x[w] && !y[w] {
			return false
		}
	}
	type slot struct {
		word   string
		offset int
	}
	stem := func(text string) []string {
		words := tokens(text)
		for i, w := range words {
			words[i] = strings.TrimSuffix(w, "s")
		}
		return words
	}
	slots := func(s, other Source, rival ridgeSet) map[slot]int {
		found := map[slot]int{}
		answer, alt := anchors(s.A), anchors(other.A)
		clauses := strings.FieldsFunc(evidence, func(r rune) bool { return strings.ContainsRune(".!?;:\n", r) })
		for n, clause := range clauses {
			words := anchors(clause)
			supported := false
			for w := range answer {
				if words[w] && !alt[w] {
					supported = true
					break
				}
			}
			if !supported {
				continue
			}
			ev := " " + strings.Join(stem(clause), " ") + " "
			source := stem(s.Q)
			for i := 1; i < len(source); i++ {
				l, r := source[i-1], source[i]
				if !strings.Contains(ev, " "+l+" "+r+" ") {
					continue
				}

				if t[l] && !t[r] && words[r] && !rival[r] {
					found[slot{l, 1}] = n + 1
				}
				if t[r] && !t[l] && words[l] && !rival[l] {
					found[slot{r, -1}] = n + 1
				}
			}
		}
		return found
	}
	left, right := slots(a, b, y), slots(b, a, x)
	for k := range left {
		if right[k] != 0 && left[k] != right[k] {
			return true
		}
	}
	return false
}
