package shadow

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
)

// AdaptivePolicy is a shadow experiment. Fit the same frozen development
// reader as FittedPolicy. No labels or workload metadata enter a decision.
func AdaptivePolicy() (Policy, error) {
	if digest(developmentReads) != "d70423bff27fff4a21df2364756086d26b59ebf21fa1ca761a0f81139f15a3db" {
		return nil, fmt.Errorf("changed development observations")
	}
	cs, err := ContrastDevelopment()
	if err != nil {
		return nil, err
	}
	rows, err := readContrast(developmentReads, cs, 1)
	if err != nil {
		return nil, err
	}
	labels, err := developmentLabels()
	if err != nil {
		return nil, err
	}
	w, err := fitRidge(cs, rows, labels, "")
	if err != nil {
		return nil, err
	}
	return w.adaptive, nil
}

var (
	rate          = regexp.MustCompile(`\b(hourly|daily|weekly|monthly|yearly|annually)\b`)
	logic         = regexp.MustCompile(`\b(never|neither|nor|instead|unless|except|excluding|exactly|above|below|under|over|at least|at most|both|only|per\s+\w+|less|more|local time|locally|utc|gmt|time zones?)\b|[%$€£]`)
	dateWord      = regexp.MustCompile(`\b(january|february|march|april|may\s+\d+|june|july|august|september|october|november|december|monday|tuesday|wednesday|thursday|friday|saturday|sunday)\b`)
	extraQuestion = regexp.MustCompile(`\b(and|or) (who|what|where|when|which|why|how|can|do|is|are|should|would)\b`)
)

func adaptiveScope(text string) string {
	text = calendar.ReplaceAllString(strings.ToLower(strings.TrimSpace(text)), "")
	return rate.ReplaceAllStringFunc(text, func(word string) string {
		switch word {
		case "daily":
			return "per day"
		case "annually":
			return "per year"
		}
		return "per " + strings.TrimSuffix(word, "ly")
	})
}

func adaptiveChange(e string, s Source, other, q string) string {
	old, cur, a := adaptiveScope(s.Q), adaptiveScope(q), strings.ToLower(s.A)
	if len(tokens(q)) == 0 || len(tokens(s.Q)) == 0 || len(tokens(s.A)) == 0 || !strings.HasSuffix(cur, "?") || strings.Count(cur, "?") != 1 || formatRequest.MatchString(q) {
		return "request"
	}
	if !slices.Equal(amount.FindAllString(old, -1), amount.FindAllString(cur, -1)) {
		return "quantity"
	}
	for _, rx := range []*regexp.Regexp{unit, logic} {
		before, after := rx.FindAllString(old, -1), rx.FindAllString(cur, -1)
		if slices.Equal(before, after) {
			continue
		}
		// A newly requested unit must already appear in the answer.
		if len(before) == 0 && len(after) == 1 && (rx == unit || strings.HasPrefix(after[0], "per ")) && slices.Contains(rx.FindAllString(a, -1), after[0]) {
			continue
		}
		return "scope"
	}
	if dates := dateWord.FindAllString(old, -1); len(dates) > 0 && !slices.Equal(dates, dateWord.FindAllString(cur, -1)) {
		return "date"
	}
	if negate.MatchString(cur) != negate.MatchString(old) || strings.Contains(cur, "before") && strings.Contains(old, "after") || strings.Contains(cur, "after") && strings.Contains(old, "before") {
		return "condition"
	}
	if sender.MatchString(cur) && receiver.MatchString(old) && !strings.HasSuffix(cur, " to?") || receiver.MatchString(cur) && sender.MatchString(old) && !strings.HasPrefix(old, "where ") {
		return "role"
	}
	if conflictingQualifier(e, s.Q+" "+s.A, q) {
		return "qualifier"
	}
	left, right, query := anchors(s.Q), anchors(other), anchors(q)
	shared := len(left) - left.missing(right, nil)
	// Parallel questions differing in a single slot need a discriminator.
	parallel := len(left) == shared+1 && len(right) == shared+1 && tokens(s.Q)[0] == tokens(other)[0]
	conflictingRole := shared > 0 && query.missing(left, nil) > 0 && strings.Contains(" "+cur, " as ")
	if (parallel || conflictingRole) && ambiguousContext(e, s.Q, other, q) {
		return "ambiguity"
	}
	x, y := ridgeTokens(ridgeWords, q), ridgeTokens(ridgeWords, s.Q)
	p, r := x.missing(y, nil), y.missing(x, nil)
	// In an otherwise unchanged transfer, a preamble cannot excuse
	// exchanging participants.
	if r == 0 && sender.MatchString(old) {
		var order []string
		for _, word := range tokens(q) {
			if y[word] {
				order = append(order, word)
			}
		}
		if !slices.Equal(order, tokens(s.Q)) {
			return "role"
		}
	}
	if p == 1 && r == 1 && len(x) >= 3 || p == 0 && !slices.Equal(tokens(q), tokens(s.Q)) || min(p, r) > 0 && max(p, r) <= 2 && len(x) > max(p, r)+3 {
		return "substitution"
	}
	for _, rx := range []*regexp.Regexp{unit, amount} {
		known := rx.FindAllString(strings.ToLower(e), -1)
		for _, v := range rx.FindAllString(a, -1) {
			if !slices.Contains(known, v) {
				return "unsupported"
			}
		}
	}
	// Distinguish a conjunction in the setup from a new request.
	if len(extraQuestion.FindAllString(cur, -1)) > len(extraQuestion.FindAllString(old, -1)) && len(tokens(a)) < 9 || strings.Contains(cur, " or ") && !strings.Contains(old, " or ") && !strings.Contains(a, " or ") {
		return "multipart"
	}
	return ""
}

func (w Ridge) adaptiveScore(c Case, i, j int, read reader) (string, float64, error) {
	s, q := c.Sources[j], c.Targets[i].Q
	if why := adaptiveChange(c.Evidence, s, c.Sources[1-j].Q, q); why != "" {
		return why, 0, nil
	}
	t, err := read(false, i, 0, q, c.Evidence, true)
	if err != nil {
		return "", 0, err
	}
	if t.Score <= 0 || !intactSpan(c.Evidence, t) {
		return "target support", 0, nil
	}
	l, err := read(true, j, 1, s.Q, c.Evidence, true)
	if err != nil {
		return "", 0, err
	}
	if l.Score <= 0 || !intactSpan(c.Evidence, l) {
		return "source support", 0, nil
	}

	aligned := l.Start == t.Start && l.End == t.End
	if len(tokens(s.A)) < 9 && max(t.Start, l.Start) >= min(t.End, l.End) {
		return "different span", 0, nil
	}
	v, err := read(false, i, 2+j*2, q, s.Q, false)
	if err != nil {
		return "", 0, err
	}
	// A verbatim answer at the same evidence position can avoid both
	// answer reads. Low entailment additionally requires two common
	// anchors and strong margins against the null from both questions.
	if aligned && literalSupport(s, c.Evidence, l) {
		x, y := anchors(s.Q), anchors(q)
		if v.Score > .2 || min(t.Score, l.Score) > 6 && len(x)-x.missing(y, nil) >= 2 {
			return "score", 1 + v.Score, nil
		}
	}
	if v.Score < .005 {
		return "intent", 0, nil
	}
	n, err := read(true, j, 0, c.Evidence, s.A, false)
	if err != nil {
		return "", 0, err
	}
	u, err := read(false, i, 1+j*2, q, s.A, true)
	if err != nil {
		return "", 0, err
	}
	if u.Score <= -16 || !intactSpan(s.A, u) {
		return "answer mismatch", 0, nil
	}
	target, value := t.span(c.Evidence), u.span(s.A)
	if !ridgeSupport(c.Evidence, s.A, target, value, n.Score) {
		if !aligned || v.Score < .8 || u.Score <= 0 || len(tokens(s.A)) > 14 || len(anchors(target)) == 0 || anchors(target).missing(anchors(s.A), nil) > 0 {
			return "unsupported", 0, nil
		}
	}
	z := w.logit(c, i, j, l, t, u, n, v)
	if aligned && v.Score > .5 {
		z += 2 * v.Score
	}
	if n.Score > .9 {
		z += v.Score
	}
	return "score", z, nil
}

func (w Ridge) adaptive(c Case, i int, read reader) (ContrastDecision, error) {
	if c.Targets[i].State != "current" {
		return strictPolicy(c, i, read)
	}
	d := ContrastDecision{Choice: "F"}
	z := [2]float64{math.Inf(-1), math.Inf(-1)}
	for j := range c.Sources {
		reason, score, err := w.adaptiveScore(c, i, j, read)
		if err != nil {
			return ContrastDecision{}, err
		}
		d.Reasons[j], d.Scores[j] = reason, score
		if reason == "score" {
			z[j] = score
		}
	}
	j := 0
	if z[1] > z[0] {
		j = 1
	}
	// Contrast the winner against the combined mass of abstention
	// (log weight zero) and its rival. These are uncalibrated margins.
	if z[1-j] <= 0 && z[j] > .5+math.Log1p(math.Exp(z[1-j])) {
		d.Choice = string(rune('A' + j))
		d.Reasons[j] = "match"
	}
	return d, nil
}
