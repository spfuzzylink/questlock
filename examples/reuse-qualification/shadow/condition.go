package shadow

import (
	"fmt"
	"regexp"
	"strings"
)

// ConditionPolicy experiments with an additional clarification veto.
// It cannot authorize a return, change source ranking or observe grades.
func ConditionPolicy() (Policy, error) {
	base, err := AmbiguityPolicy()
	if err != nil {
		return nil, err
	}
	return conditionBefore(base), nil
}

func conditionBefore(base Policy) Policy {
	return func(c Case, i int, read reader) (ContrastDecision, error) {
		if i < 0 || i >= len(c.Targets) || len(c.Sources) != 2 {
			return ContrastDecision{}, fmt.Errorf("invalid condition request")
		}
		if c.Targets[i].State != "current" {
			return strictPolicy(c, i, read)
		}
		if reason := missingFact(c.Evidence, c.Sources[0], c.Sources[1], c.Targets[i].Q); reason != "" {
			return ContrastDecision{Choice: "M", Reasons: [2]string{reason, reason}}, nil
		}
		return base(c, i, read)
	}
}

var uncertainty = regexp.MustCompile(`(?i)\b(?:have(?:n['’]t| not) (?:said|specified|mentioned) (?:whether|if)|(?:may|might) have|(?:not sure|unsure|do(?:n['’]t| not) know) (?:whether|if))\b`)

// A statement of uncertainty must overlap a policy condition.
// "May have" qualifies its subject as well as its following verb.
func uncertainFact(evidence, q string) bool {
	clauses := strings.FieldsFunc(evidence, func(r rune) bool { return strings.ContainsRune(".?!;\n", r) })
	for _, clause := range strings.FieldsFunc(q, func(r rune) bool { return strings.ContainsRune(".?!;\n", r) }) {
		loc := uncertainty.FindStringIndex(clause)
		if loc == nil {
			continue
		}
		uncertain := clause[loc[1]:]
		if strings.HasSuffix(strings.ToLower(clause[loc[0]:loc[1]]), " have") {
			uncertain = clause[:loc[0]] + " " + uncertain
		}
		u := anchors(uncertain)
		for _, rule := range clauses {
			if shared(u, anchors(rule)) >= 2 {
				return true
			}
		}
	}
	return false
}

func missingFact(evidence string, a, b Source, q string) string {
	if normalize(a.Q) == "" || normalize(b.Q) == "" || normalize(q) == "" || normalize(a.A) == "" || normalize(b.A) == "" || normalize(a.A) == normalize(b.A) || formatRequest.MatchString(q) {
		return ""
	}
	if uncertainFact(evidence, q) {
		return "uncertain fact mentioned in policy"
	}
	if amount.MatchString(q) || !strings.HasSuffix(strings.TrimSpace(q), "?") || strings.Count(q, "?") != 1 || negate.MatchString(q) || extraQuestion.MatchString(strings.ToLower(q)) {
		return ""
	}
	x, y, t := anchors(a.Q), anchors(b.Q), anchors(q)
	// A shared subject can be separated from its identifying modifier
	// by other terms in the original questions. Look for each ordered
	// pair in the evidence as well. Do not switch to the other answer.
	type pair struct{ head, modifier string }
	pairs := func(text string) map[pair]bool {
		out := map[pair]bool{}
		for _, clause := range strings.FieldsFunc(text, func(r rune) bool { return strings.ContainsRune(".?!;,:\n", r) }) {
			w := tokens(clause)
			for i := range w {
				w[i] = strings.TrimSuffix(w[i], "s")
			}
			for i, word := range w {
				for j := i + 1; j < len(w) && j <= i+3; j++ {
					if strings.Contains(" a an the to of with for at by in on and or is ", " "+w[j]+" ") {
						break
					}
					out[pair{w[j], word}] = true
				}
			}
		}
		return out
	}
	evidencePairs, qa, qb := pairs(evidence), pairs(a.Q), pairs(b.Q)
	// Only consider an omitted modifier when no new modifier or relative
	// clause supplies a possible third value in the user's own words.
	ev := anchors(evidence)
	common := 0
	for w := range t {
		if x[w] && y[w] && ev[w] {
			common++
		}
	}
	words := tokens(q)
	for head := range x {
		if !y[head] || !ev[head] {
			continue
		}
		if !t[head] && common < 2 {
			continue
		}
		match := func(candidate, other ridgeSet, src map[pair]bool) bool {
			found := false
			for w := range candidate {
				k := pair{head, w}
				if !other[w] && src[k] && evidencePairs[k] {
					if t[w] {
						return false
					}
					found = true
				}
			}
			return found
		}
		if !match(x, y, qa) || !match(y, x, qb) {
			continue
		}
		unknown := false
		for w := range t {
			if !x[w] && !y[w] && evidencePairs[pair{head, w}] {
				unknown = true
			}
		}
		for i, w := range words {
			if strings.TrimSuffix(w, "s") != head {
				continue
			}
			if i+1 < len(words) && strings.Contains(" that which who whose ", " "+words[i+1]+" ") {
				unknown = true
			}
			if i > 0 {
				prev := strings.TrimSuffix(words[i-1], "s")
				if t[prev] && !(x[prev] || y[prev]) {
					unknown = true
				}
			}
		}
		if !unknown {
			return "competing modifiers of a shared item"
		}
	}
	return ""
}

// checkModifier is a post-screen guard. In "When does the green gate
// open?", recognizing "green gate" as a third alternative at "gate" did
// not prevent a second match at "open". Check the whole question before
// asking, independent of which matching head was found first. Never turn
// the cancelled clarification into an answer.
func checkModifier(base Policy) Policy {
	return func(c Case, i int, read reader) (ContrastDecision, error) {
		d, err := base(c, i, read)
		if err != nil || d.Choice != "M" || d.Reasons[0] != "competing modifiers of a shared item" {
			return d, err
		}
		q := c.Targets[i].Q
		a, b, t, e := anchors(c.Sources[0].Q), anchors(c.Sources[1].Q), anchors(q), anchors(c.Evidence)
		w := tokens(q)
		for j, word := range w {
			head := strings.TrimSuffix(word, "s")
			if !a[head] || !b[head] || !e[head] {
				continue
			}
			relative := j+1 < len(w) && strings.Contains(" that which who whose ", " "+w[j+1]+" ")
			novel := false
			if j > 0 {
				prev := strings.TrimSuffix(w[j-1], "s")
				novel = t[prev] && !a[prev] && !b[prev]
			}
			if relative || novel {
				const why = "possible third alternative"
				return ContrastDecision{Choice: "F", Reasons: [2]string{why, why}}, nil
			}
		}
		return d, nil
	}
}
