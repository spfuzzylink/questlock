package shadow

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// WitnessProbe is an offline retrieval hypothesis. Look for a unique
// sentence containing all target content in order, even if some of its
// words occur between query terms. Require the answer as a whole span and
// an independently matching original question type. This is fallible.
// Order in a subsequence cannot prove role or qualifier agreement.
func WitnessProbe(current bool, evidence string, sources []Source, q string) string {
	if !current {
		return "inactive"
	}
	if len(sources) != 2 || len(evidence) > 4096 || !utf8.ValidString(evidence) || !strings.HasSuffix(evidence, ".") {
		return "abstain"
	}
	kind, terms := witnessTerms(q)
	if kind == "" {
		return "abstain"
	}
	winner := ""
	var words []string
	for _, s := range strings.Split(strings.TrimSuffix(evidence, "."), ". ") {
		w := tokens(s)
		if len(w) > 64 || len(w) == 0 {
			return "abstain"
		}
		// One monotone alignment. A single evidence word cannot pay twice.
		i := 0
		for _, word := range w {
			if i < len(terms) && sameInflection(word, terms[i]) {
				i++
			}
		}
		if i == len(terms) {
			if winner != "" {
				return "ambiguous"
			}
			winner, words = s, w
		}
	}
	if winner == "" {
		return "abstain"
	}
	for _, v := range []string{"not", "never", "except", "only", "unless", "without", "no", "if", "cannot"} {
		if slices.Contains(words, v) {
			return "abstain"
		}
	}
	pick := "abstain"
	for j, source := range sources {
		old, a := witnessTerms(source.Q)
		if old != kind || source.Q == q || len(source.A) == 0 || len(source.A) > 256 {
			continue
		}
		span := strings.TrimSuffix(source.A, ".")
		if span == "" || !strings.Contains(" "+winner+" ", " "+span+" ") {
			continue
		}
		// A shared wh form alone is weak. Demand two distinct words
		// present in both questions and the same supporting sentence.
		same := map[string]bool{}
		for _, term := range terms {
			for _, u := range a {
				if sameInflection(u, term) {
					same[term] = true
				}
			}
		}
		if len(same) < 2 {
			continue
		}
		if pick != "abstain" {
			return "ambiguous"
		}
		pick = []string{"A", "B"}[j]
	}
	return pick
}

func sameInflection(a, b string) bool {
	if a == b {
		return true
	}
	if len(b) < 3 {
		return false
	}
	for _, ending := range []string{"s", "es", "d", "ed", "ing"} {
		if a == b+ending {
			return true
		}
	}
	return false
}
func witnessTerms(q string) (string, []string) {
	if len(q) > 512 || !utf8.ValidString(q) || !strings.HasSuffix(q, "?") || strings.ContainsAny(q, "\n,;!") {
		return "", nil
	}
	w := tokens(q)
	if len(w) < 3 || len(w) > 32 {
		return "", nil
	}
	kind := w[0]
	w = w[1:]
	switch kind {
	case "who", "what", "when", "where", "which":
	case "how":
		kind += " " + w[0]
		w = w[1:]
	default:
		return "", nil
	}
	var terms []string
	for _, word := range w {
		switch word {
		case "a", "an", "the", "is", "are", "was", "were", "do", "did", "does":
			continue
		case "and", "or", "except", "not", "never", "unless":
			return "", nil
		}
		terms = append(terms, word)
	}
	if len(terms) < 2 {
		return "", nil
	}
	return kind, terms
}
