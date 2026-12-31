package shadow

import (
	"errors"
	"strings"
)

// This is a post-study veto, separate from the frozen measurement. If a
// policy-only finding introduced a missing qualification, stop before
// consulting any models about the archive. A word absent from the ticket
// might have been expressed by a paraphrase. Absence cannot prove that the
// customer should be asked a question.
func (r isolatedReader) guard(c Case, i int) (ContrastDecision, error) {
	resolve := r.resolve
	if resolve == nil {
		return r.decide(c, i)
	}
	hold := errors.New("finding supplied an unconfirmed condition")
	// The frozen reader retains scope and input validation. The callback
	// only runs on a current, complete request.
	r.resolve = func(e, q string) (string, error) {
		line, err := resolve(e, q)
		if err != nil {
			return "", err
		}
		fact, kind, ok := parseFinding(line)
		if ok && kind == "K" && introducedCondition(e, [2]Source(c.Sources), q, fact) {
			return "", hold
		}
		return line, nil
	}
	d, err := r.decide(c, i)
	if err == hold {
		return isolatedAction("H", hold.Error()), nil
	}
	return d, err
}

// Look for two different conditions modifying the same subject in the
// source questions and policy. Each policy clause must also support a
// distinct part of its corresponding reply. Inspect the entire customer
// request, including setup and negated facts.
func introducedCondition(policy string, pair [2]Source, question, fact string) bool {
	// Keep this inflection normalization local to the veto. It can only
	// withhold a decision, never authorize a copy.
	root := func(w string) string {
		if len(w) > 4 && strings.HasSuffix(w, "ies") {
			return strings.TrimSuffix(w, "ies") + "y"
		}
		return strings.TrimSuffix(w, "s")
	}
	terms := func(text string) ridgeSet {
		raw := anchors(text)
		set := ridgeSet{}
		for _, w := range tokens(text) {
			if raw[strings.TrimSuffix(w, "s")] {
				set[root(w)] = true
			}
		}
		return set
	}
	given, added := terms(question), terms(fact)
	type link struct{ modifier, head string }
	links := func(s string) map[link]bool {
		out := map[link]bool{}
		for _, clause := range strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(".!?;,:\n", r) }) {
			present := terms(clause)
			w := tokens(clause)
			for j := range w {
				w[j] = root(w[j])
				if !present[w[j]] || !given[w[j]] || !added[w[j]] {
					continue
				}
				for k := max(0, j-2); k < j; k++ {
					if present[w[k]] {
						out[link{w[k], w[j]}] = true
					}
				}
			}
		}
		return out
	}
	clauses := strings.FieldsFunc(policy, func(r rune) bool { return strings.ContainsRune(".!?;\n", r) })
	var choices [2]map[string]ridgeSet
	for j, s := range pair {
		choices[j] = map[string]ridgeSet{}
		src := links(s.Q)
		other := terms(pair[1-j].Q)
		reply, rival := terms(s.A), terms(pair[1-j].A)
		for _, clause := range clauses {
			words := terms(clause)
			distinct := false
			for w := range reply {
				if words[w] && !rival[w] {
					distinct = true
					break
				}
			}
			if !distinct {
				continue
			}
			for k := range links(clause) {
				if !src[k] || other[k.modifier] {
					continue
				}
				if choices[j][k.head] == nil {
					choices[j][k.head] = ridgeSet{}
				}
				choices[j][k.head][k.modifier] = true
			}
		}
	}
	for head, left := range choices[0] {
		right := choices[1][head]
		if len(right) > 0 && shared(given, left)+shared(given, right) == 0 && shared(added, left)+shared(added, right) > 0 {
			return true
		}
	}
	return false
}
