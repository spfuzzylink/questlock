package shadow

import (
	"fmt"
	"strings"
)

// ClarificationPolicy is a read-only veto. A missing discriminator can
// suppress a guess but can never make a rejected answer reusable.
func ClarificationPolicy() (Policy, error) {
	base, err := FocusedPolicy()
	if err != nil {
		return nil, err
	}
	return clarifyBefore(base), nil
}

func clarifyBefore(base Policy) Policy {
	return func(c Case, i int, read reader) (ContrastDecision, error) {
		if i < 0 || i >= len(c.Targets) || len(c.Sources) != 2 {
			return ContrastDecision{}, fmt.Errorf("invalid contrast request")
		}
		t := c.Targets[i]
		if t.State != "current" {
			return strictPolicy(c, i, read)
		}
		if omittedCondition(c.Evidence, c.Sources[0], c.Sources[1], t.Q) {
			const reason = "missing condition between competing source questions"
			return ContrastDecision{Choice: "M", Reasons: [2]string{reason, reason}}, nil
		}
		return base(c, i, read)
	}
}

// Find competing conditions without a per-topic dictionary. Restrict this
// probe to parallel, single questions. Free text outside that envelope
// keeps its original checks and fallback.
func omittedCondition(evidence string, a, b Source, q string) bool {
	if a.A == "" || b.A == "" || normalize(a.A) == normalize(b.A) || !strings.HasSuffix(strings.TrimSpace(q), "?") || strings.ContainsAny(q, ".!;:\n") || strings.Count(q, "?") != 1 || formatRequest.MatchString(q) || negate.MatchString(q) || extraQuestion.MatchString(strings.ToLower(q)) {
		return false
	}
	left, right, request := tokens(a.Q), tokens(b.Q), tokens(q)
	if len(left) == 0 || len(right) == 0 || len(request) == 0 || left[0] != right[0] || left[0] != request[0] {
		return false
	}
	switch request[0] {
	case "who", "where", "what", "when", "which", "how":
	default:
		return false
	}
	// Keep numbers and short units visible. Avoid matching via a
	// question word, an auxiliary or an article alone.
	terms := func(words []string) ridgeSet {
		set := ridgeSet{}
		for _, w := range words {
			if strings.Contains(" a an the is my do i in of on to at me this our for can should would could does it we are where who what when which how much many with about from by as ", " "+w+" ") {
				continue
			}
			if len(w) > 3 {
				w = strings.TrimSuffix(w, "s")
			}
			set[w] = true
		}
		return set
	}
	x, y, t, e := terms(left), terms(right), terms(request), terms(tokens(evidence))
	// Both questions must specify distinct conditions. Neither condition
	// may be named in the request. Require at least two shared content
	// terms in all four texts and a distinguishing term in the evidence.
	if x.missing(y, nil) == 0 || y.missing(x, nil) == 0 {
		return false
	}
	common, distinct := 0, 0
	for w := range e {
		switch {
		case x[w] && y[w] && t[w]:
			common++
		case x[w] != y[w]:
			distinct++
		}
	}
	if common < 2 || distinct == 0 {
		return false
	}
	answers := terms(tokens(a.A + " " + b.A))
	for w := range t {
		// Third possibilities in the evidence, or new quantities, can
		// change the request instead of leaving a condition unspecified.
		if x[w] != y[w] || !x[w] && (e[w] && !answers[w] || amount.MatchString(w)) {
			return false
		}
	}
	// Added setup may itself contain the deciding fact. Do not imply
	// equivalent meanings for long or compound requests.
	return t.missing(x, y) <= 3 && !strings.Contains(" "+strings.Join(request, " ")+" ", " and ")
}
