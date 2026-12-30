package shadow

import (
	"regexp"
	"strings"
)

// Development only, after the book screen. Treat a reversed explicit
// route as a veto, never as support for the competing answer.
func checkDirection(base Policy) Policy {
	return func(c Case, i int, read reader) (ContrastDecision, error) {
		d, err := base(c, i, read)
		if err != nil || d.Choice != "A" && d.Choice != "B" {
			return d, err
		}
		j := int(d.Choice[0] - 'A')
		if reversedRoute(c.Evidence, c.Sources[j], c.Targets[i].Q) {
			d.Choice = "F"
			d.Reasons[j] = "opposing transfer direction"
		}
		return d, nil
	}
}

// Deliberately narrow. Capture both endpoints within a clause, without
// erasing punctuation. Multiword places and implicit directions can fail.
var route = regexp.MustCompile(`(?i)\b(?:from|leaving|departing)\s+([\pL\pN_-]+)\s+(?:to|for|toward|towards)\s+([\pL\pN_-]+)`)

func reversedRoute(evidence string, pick Source, q string) bool {
	ev := ridgeSet{}
	for _, w := range tokens(evidence) {
		ev[w] = true
	}
	for _, pair := range route.FindAllStringSubmatch(q, -1) {
		start, end := strings.ToLower(pair[1]), strings.ToLower(pair[2])
		if start == end || !ev[start] || !ev[end] {
			continue
		}
		for _, s := range []string{pick.Q, pick.A} {
			for _, clause := range strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(".!?;,:\n", r) }) {
				words := tokens(clause)
				for i, w := range words {
					if w != end {
						continue
					}
					// The source mentions the target destination first and
					// names the target origin as its own destination.
					for j := i + 1; j+1 < len(words) && j <= i+8; j++ {
						if (words[j] == "to" || words[j] == "for" || words[j] == "toward" || words[j] == "towards") && words[j+1] == start {
							return true
						}
					}
				}
			}
		}
	}
	return false
}
