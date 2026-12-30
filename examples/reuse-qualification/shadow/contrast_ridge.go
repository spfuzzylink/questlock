package shadow

import (
	_ "embed"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

//go:embed testdata/contrast-dev.jsonl
var developmentReads []byte

type Policy func(Case, int, reader) (ContrastDecision, error)

func StrictPolicy() Policy { return strictPolicy }
func strictPolicy(c Case, i int, read reader) (ContrastDecision, error) {
	return decide(c, i, contrastFloor, read)
}

// FittedPolicy uses prior development data only. Neither prospective set
// enters fitting, feature normalization or threshold selection.
func FittedPolicy() (Policy, error) {
	if digest(developmentReads) != "d70423bff27fff4a21df2364756086d26b59ebf21fa1ca761a0f81139f15a3db" {
		return nil, fmt.Errorf("changed development observations")
	}
	cases, err := ContrastDevelopment()
	if err != nil {
		return nil, err
	}
	rows, err := readContrast(developmentReads, cases, 1)
	if err != nil {
		return nil, err
	}
	labels, err := developmentLabels()
	if err != nil {
		return nil, err
	}
	w, err := fitRidge(cases, rows, labels, "")
	if err != nil {
		return nil, err
	}
	return w.choose, nil
}

// Fail closed on new instructions or restrictions. These are additional
// vetoes, never an allowlist of domains or approved questions.
var qualifiers = regexp.MustCompile(`[,;:]|\b(and|only|no|less|more|not|per|without|or|except|both|single|separately|one|two|three|four|five|six|seven|eight|nine|ten|unless|translate|reply|instead|neither|nor|never|json|csv|xml|percent|digits|language)\b|[0-9]+`)

func ridgeChange(q, s string) bool {
	a, b := tokens(q), tokens(s)
	if len(a) == 0 || len(b) == 0 || strings.Count(q, "?") != 1 {
		return true
	}
	for _, v := range qualifiers.FindAllString(strings.ToLower(q), -1) {
		if !slices.Contains(b, v) {
			return true
		}
	}
	x, y := tokenSet(a), tokenSet(b)
	same := shared(x, y)
	// A small edit in a nearly identical question can exchange participants.
	return same == len(x) && !slices.Equal(a, b) ||
		same < len(x) && same < len(y) && max(len(x)-same, len(y)-same) <= 2 && float64(same) > .55*float64(len(x)+len(y)-same)
}

func tokenSet(a []string) map[string]bool {
	m := make(map[string]bool, len(a))
	for _, v := range a {
		m[v] = true
	}
	return m
}
func shared(a, b map[string]bool) int {
	n := 0
	for k := range a {
		if b[k] {
			n++
		}
	}
	return n
}

func ridgeSupport(e, a, span, value string, n float64) bool {
	if len(tokens(a)) == 0 {
		return false
	}
	// Do not manufacture a quantity, change its currency or strip a sign.
	for _, v := range quantities.FindAllString(a, -1) {
		if !slices.Contains(quantities.FindAllString(e, -1), v) {
			return false
		}
	}
	if strings.Contains(" "+strings.Join(tokens(e), " ")+" ", " "+strings.Join(tokens(a), " ")+" ") || n > .7 {
		return true
	}
	x, y := tokenSet(tokens(span)), tokenSet(tokens(value))
	k := shared(x, y)
	return len(tokens(a)) < 9 && 2*k > len(x)+len(y)-k
}

func (w Ridge) assess(c Case, i, j int, read reader) (string, float64, error) {
	q, s := c.Targets[i].Q, c.Sources[j]
	if ridgeChange(q, s.Q) {
		return "constraint change", 0, nil
	}
	t, err := read(false, i, 0, q, c.Evidence, true)
	if err != nil {
		return "", 0, err
	}
	if t.Score <= 0 {
		return "target null", 0, nil
	}
	l, err := read(true, j, 1, s.Q, c.Evidence, true)
	if err != nil {
		return "", 0, err
	}
	if l.Score <= 0 {
		return "source null", 0, nil
	}
	v, err := read(false, i, 2+2*j, q, s.Q, false)
	if err != nil {
		return "", 0, err
	}
	if v.Score <= .005 {
		return "question mismatch", 0, nil
	}
	u, err := read(false, i, 1+2*j, q, s.A, true)
	if err != nil {
		return "", 0, err
	}
	if u.Score < -10 {
		return "answer mismatch", 0, nil
	}
	n, err := read(true, j, 0, c.Evidence, s.A, false)
	if err != nil {
		return "", 0, err
	}
	if !ridgeSupport(c.Evidence, s.A, t.span(c.Evidence), u.span(s.A), n.Score) {
		return "source support", 0, nil
	}
	z := w.logit(c, i, j, l, t, u, n, v)
	if !(z > .5) {
		return "low logit", z, nil
	}
	return "match", z, nil
}

func (w Ridge) choose(c Case, i int, read reader) (ContrastDecision, error) {
	if c.Targets[i].State != "current" {
		return strictPolicy(c, i, read)
	}
	d := ContrastDecision{Choice: "F"}
	for j := range c.Sources {
		reason, z, err := w.assess(c, i, j, read)
		if err != nil {
			return ContrastDecision{}, err
		}
		d.Reasons[j], d.Scores[j] = reason, z
		if reason == "match" {
			if d.Choice != "F" {
				d.Choice = "F"
				d.Reasons = [2]string{"competing", "competing"}
			} else {
				d.Choice = string('A' + rune(j))
			}
		}
	}
	return d, nil
}
