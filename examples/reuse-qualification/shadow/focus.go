package shadow

import "strings"

// FocusedPolicy adds a post-selection veto to the frozen adaptive experiment.
// A mention in background context is insufficient when the question singles
// out the other candidate. Never switch to the rival without verifying it.
func FocusedPolicy() (Policy, error) {
	p, err := AdaptivePolicy()
	if err != nil {
		return nil, err
	}
	return focused(p), nil
}

func focused(p Policy) Policy {
	return func(c Case, i int, read reader) (ContrastDecision, error) {
		d, err := p(c, i, read)
		if err != nil || d.Choice != "A" && d.Choice != "B" {
			return d, err
		}
		j := int(d.Choice[0] - 'A')
		if competingFocus(c.Targets[i].Q, c.Evidence, c.Sources[j], c.Sources[1-j]) {
			d.Choice = "F"
			d.Reasons[j] = "competing detail in question"
		}
		return d, nil
	}
}

// Retain the full context for the readers. In the final request compare
// evidence-backed terms unique to each candidate. This lexical cross-check
// is deliberately one-sided. It cannot establish semantic equivalence.
func competingFocus(q, evidence string, pick, rival Source) bool {
	tail := strings.TrimSpace(q)
	if i := strings.LastIndexAny(tail, ".!;\n"); i >= 0 {
		tail = tail[i+1:]
	}
	ev, request := anchors(evidence), anchors(tail)
	chosen := anchors(pick.Q + " " + pick.A)
	other := anchors(rival.Q + " " + rival.A)
	conflict := false
	for word := range request {
		if !ev[word] {
			continue
		}
		if chosen[word] && !other[word] {
			return false
		}
		if other[word] && !chosen[word] {
			conflict = true
		}
	}
	return conflict
}
