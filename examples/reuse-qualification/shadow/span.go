package shadow

import (
	"strings"
	"unicode/utf8"
)

// SpanProbe is a research baseline for two current, authorized candidates.
// It emits only a diagnostic. Never use it for authorization, truth or serving.
// Matching the same surface relation can still hide an unsupported inference.
func SpanProbe(current bool, evidence string, sources []Source, question string) string {
	if !current {
		return "inactive"
	}
	if len(sources) != 2 || len(evidence) > 8192 || !utf8.ValidString(evidence) || !strings.HasSuffix(evidence, ".") {
		return "abstain"
	}
	sentences := strings.Split(strings.TrimSuffix(evidence, "."), ". ")
	if len(sentences) > 32 {
		return "abstain"
	}
	for _, s := range sentences {
		if s == "" || strings.ContainsAny(s, "?!;:\n\r") {
			return "abstain"
		}
	}
	target, ok := resolveSlot(sentences, question)
	if !ok {
		return "abstain"
	}
	pick := "abstain"
	for i, source := range sources {
		if len(source.A) > 8192 || source.A == "" {
			continue
		}
		original, found := resolveSlot(sentences, source.Q)
		if !found || original != target {
			continue
		}
		a := strings.TrimSuffix(source.A, ".")
		if a != target.value && a != sentences[target.index] {
			continue
		}
		if pick != "abstain" {
			return "ambiguous"
		}
		pick = []string{"A", "B"}[i]
	}
	return pick
}

type slot struct {
	index       int
	kind, value string
}

// A wh-question can leave a hole at the start or end of a sentence.
// Require the whole remainder to match. Reject multiple bindings, even
// when the answers appear to agree. No vocabulary of business terms.
func resolveSlot(sentences []string, q string) (slot, bool) {
	if len(q) > 1024 || !utf8.ValidString(q) || !strings.HasSuffix(q, "?") {
		return slot{}, false
	}
	q = strings.TrimSuffix(q, "?")
	for _, prefix := range []string{"Could you tell me ", "Please tell me ", "Can you tell me "} {
		q = strings.TrimPrefix(q, prefix)
	}
	words := strings.Fields(q)
	if len(words) < 3 || strings.Join(words, " ") != q {
		return slot{}, false
	}
	kind := strings.ToLower(words[0])
	switch kind {
	case "who", "what", "where", "when", "how":
	default:
		return slot{}, false
	}
	rest := strings.Join(words[1:], " ")
	var result slot
	matches := 0
	for i, s := range sentences {
		bind := func(value string) {
			if value == "" || len(strings.Fields(value)) > 12 || strings.ContainsAny(value, ",?!.") {
				return
			}
			result = slot{i, kind, value}
			matches++
		}
		if kind == "who" || kind == "what" {
			if stem, ok := strings.CutSuffix(s, " "+rest); ok {
				bind(stem)
			}
		}
		aux := words[1]
		var starts []string
		switch aux {
		case "is", "are", "was", "were", "can", "will", "must":
			// Undo subject/auxiliary inversion at every possible boundary.
			for j := 3; j <= len(words); j++ {
				parts := append([]string{}, words[2:j]...)
				parts = append(parts, aux)
				starts = append(starts, strings.Join(append(parts, words[j:]...), " "))
			}
		case "do", "does", "did":
			if len(words) < 4 {
				continue
			}
			body := words[2:]
			if aux == "do" {
				starts = append(starts, strings.Join(body, " "))
			}
			for j := 1; j < len(body); j++ {
				for _, suffix := range map[string][]string{"does": {"s", "es"}, "did": {"d", "ed"}}[aux] {
					parts := append([]string{}, body...)
					parts[j] += suffix
					starts = append(starts, strings.Join(parts, " "))
				}
			}
		}
		for _, start := range starts {
			if len(start) == 0 || len(s) <= len(start)+1 {
				continue
			}
			// Sentence-initial capitalization only. Preserve case in identifiers.
			if start[0] >= 'a' && start[0] <= 'z' {
				start = strings.ToUpper(start[:1]) + start[1:]
			}
			value, ok := strings.CutPrefix(s, start+" ")
			if !ok {
				continue
			}
			switch kind {
			case "where", "when":
				if p, v, ok := strings.Cut(value, " "); ok && (p == "at" || p == "on" || p == "in") {
					value = v
				}
			}
			bind(value)
		}
	}
	return result, matches == 1
}
