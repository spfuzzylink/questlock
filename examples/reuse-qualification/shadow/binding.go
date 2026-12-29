package shadow

import (
	"strings"
	"unicode/utf8"
)

// BindingProbe removes the original-question parsing requirement. Instead,
// reconstruct a complete current sentence with the target's wh slot. Check
// uniqueness across all the supplied sentences, including ones with no stored
// answer. The proposed text must be exactly the extracted value. This cannot
// establish that the original answer was correct or that evidence is complete.
// Offline falsification only. No result is a source certificate.
func BindingProbe(current bool, evidence string, sources []Source, q string) string {
	if !current {
		return "inactive"
	}
	if len(sources) != 2 || len(evidence) > 4096 || !utf8.ValidString(evidence) || !strings.HasSuffix(evidence, ".") || len(q) > 512 || !strings.HasSuffix(q, "?") || !utf8.ValidString(q) {
		return "abstain"
	}
	sentences := strings.Split(strings.TrimSuffix(evidence, "."), ". ")
	if len(sentences) > 12 {
		return "abstain"
	}
	for _, s := range sentences {
		if s == "" || strings.ContainsAny(s, "?!;:.\n\r") || len(strings.Fields(s)) > 48 {
			return "abstain"
		}
	}
	w := strings.Fields(strings.TrimSuffix(q, "?"))
	if len(w) < 3 || len(w) > 32 || strings.Join(w, " ")+"?" != q {
		return "abstain"
	}
	var values []string
	if s, ok := resolveSlot(sentences, q); ok {
		values = append(values, s.value)
	}
	// Also match a single interior hole. Require a suffix from the question
	// after it (e.g. a scope or recipient). Do not guess missing context.
	kind := w[0]
	if kind == "What" || kind == "Who" || kind == "Which" {
		pos := 1
		if kind == "Which" {
			pos++
		}
		if len(w) >= pos+4 && (w[pos] == "do" || w[pos] == "does") {
			for split := pos + 2; split < len(w)-1; split++ {
				verb := w[split]
				if w[pos] == "does" {
					verb += "s"
				}
				start := strings.Join(w[pos+1:split], " ") + " " + verb + " "
				if start[0] >= 'a' && start[0] <= 'z' {
					start = strings.ToUpper(start[:1]) + start[1:]
				}
				end := " " + strings.Join(w[split+1:], " ")
				for _, s := range sentences {
					tail, ok := strings.CutPrefix(s, start)
					if !ok {
						continue
					}
					v, ok := strings.CutSuffix(tail, end)
					if ok && v != "" && (kind != "Which" || strings.HasSuffix(v, " "+w[1])) {
						values = append(values, v)
					}
				}
			}
		}
	}
	if len(values) != 1 {
		return "abstain"
	}
	pick := "abstain"
	for j, s := range sources {
		if s.Q == q || len(s.Q) > 512 || strings.TrimSpace(s.Q) == "" || strings.TrimSuffix(s.A, ".") != values[0] {
			continue
		}
		if pick != "abstain" {
			return "ambiguous"
		}
		pick = []string{"A", "B"}[j]
	}
	return pick
}
