package shadow

import "strings"

// agreementVeto is an offline development diagnostic for a proposed copy. It may reject, never select a different answer.
// Grader flags and other target requests are deliberately unavailable.
func agreementVeto(evidence string, pick, rival Source, q string) string {
	if reason := adaptiveChange(evidence, pick, rival.Q, q); reason != "" {
		return reason
	}
	if competingFocus(q, evidence, pick, rival) || reversedRoute(evidence, pick, q) {
		return "competing focus or direction"
	}
	if missingFact(evidence, pick, rival, q) != "" || clarificationReason(evidence, pick, rival, q) != "" {
		return "unresolved condition"
	}
	return bindingVeto(evidence, pick, rival, q)
}

// New policy terms in the ticket can change which answer applies. In
// the other direction, each new answer term must have a witness outside
// clauses tied only to the rival's question. Word overlap is necessary
// here by design and is never sufficient for entailment.
func bindingVeto(evidence string, pick, rival Source, q string) string {
	a, b := anchors(pick.Q), anchors(rival.Q)
	policy, reply := anchors(evidence), anchors(pick.A)
	for w := range anchors(q) {
		if policy[w] && !a[w] && !reply[w] {
			return "new policy term"
		}
	}
	witness := ridgeSet{}
	for _, clause := range strings.FieldsFunc(evidence, func(r rune) bool { return strings.ContainsRune(".?!;\n", r) }) {
		words := anchors(clause)
		chosen, other := false, false
		for w := range words {
			chosen = chosen || a[w] && !b[w]
			other = other || b[w] && !a[w]
		}
		if other && !chosen {
			continue
		}
		for w := range words {
			witness[w] = true
		}
	}
	for w := range reply {
		if !witness[w] && !a[w] {
			return "unbound answer term"
		}
	}
	return ""
}
