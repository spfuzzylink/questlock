package shadow

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// ContextualPolicy is a shadow experiment. Fit the same frozen development
// reader as FittedPolicy. No labels or workload metadata enter a decision.
func ContextualPolicy() (Policy, error) {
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
	return w.contextual, nil
}

var (
	amount        = regexp.MustCompile(`(?i)[\p{Sc}+−-]?\p{Nd}+(?:[.,:]\p{Nd}+)*%?|\b(zero|one|two|three|four|five|six|seven|eight|nine|ten|eleven|twelve|thirteen|fourteen|fifteen|sixteen|seventeen|eighteen|nineteen|twenty|thirty|forty|fifty|sixty|seventy|eighty|ninety|dozen|hundred|thousand|million|pair|couple|single|double|half)\b`)
	calendar      = regexp.MustCompile(`^(what|which) (day|year|month)\b`)
	unit          = regexp.MustCompile(`(?i)\b(minutes?|hours?|days?|weeks?|months?|years?|kilometers?|miles?|dollars?|euros?|percent|kg|km|lb|lbs|kwh|meters?|liters?|seconds?)\b`)
	scope         = regexp.MustCompile(`(?i)\b(or|never|neither|nor|instead|unless|except|excluding|exactly|above|below|under|over|at least|at most|both|only|per\s+\w+|each|every|less|more|local time|locally|utc|gmt|time zones?)\b|[%$€£]`)
	formatRequest = regexp.MustCompile(`(?i)\b(translate|reply|respond|list|digits?|format|json|xml|csv|english|words?|language|numeral|answer|ignore|instructions?)\b|^in [a-z]+,`)
	negate        = regexp.MustCompile(`(?i)\b(not|no|without|cannot)\b|n['’]t\b`)
	sender        = regexp.MustCompile(`(?i)\b(send[s]?|give[s]?|deliver[s]?|hand[s]?|pay[s]?|submit[s]?|transfer[s]?)\b`)
	receiver      = regexp.MustCompile(`(?i)\b(get[s]?|receive[s]?|accept[s]?|collect[s]?)\b`)
)

func intactSpan(text string, v Readout) bool {
	r := []rune(text)
	for _, i := range []int{v.Start, v.End} {
		if i <= 0 || i >= len(r) {
			continue
		}
		a, b := r[i-1], r[i]
		if (unicode.IsLetter(a) || unicode.IsDigit(a)) && (unicode.IsLetter(b) || unicode.IsDigit(b)) {
			return false
		}
		if unicode.IsDigit(a) && (strings.ContainsRune("%/-", b) || strings.ContainsRune(".,:", b) && i+1 < len(r) && unicode.IsDigit(r[i+1])) ||
			unicode.IsDigit(b) && (unicode.Is(unicode.Sc, a) || strings.ContainsRune("+−-/", a) || strings.ContainsRune(".,:", a) && i >= 2 && unicode.IsDigit(r[i-2])) {
			return false
		}
	}
	return true
}

func anchors(s string) ridgeSet {
	x := ridgeSet{}
	for _, w := range tokens(s) {
		if len(w) <= 2 || strings.Contains(" the and who where which when what why how can could does would should may this that from for with are was our your their ", " "+w+" ") {
			continue
		}
		x[strings.TrimSuffix(w, "s")] = true
	}
	return x
}

// If two cached questions differ only by a condition, an answer span by
// itself cannot resolve an omitted condition. Check the entire target for
// distinguishing terms, including in the setup preceding the question.
func ambiguousContext(e, s, other, q string) bool {
	a, b, t := anchors(s), anchors(other), anchors(q)
	vocab := anchors(e)
	hits := func(x, y ridgeSet) int {
		n := 0
		for w := range x {
			if !y[w] && t[w] && vocab[w] {
				n++
			}
		}
		return n
	}
	left, right := hits(a, b), hits(b, a)
	common := len(a) - a.missing(b, nil)
	if right > 0 && common > 0 && (left > 0 || max(len(a), len(b))-common == 1) {
		return true
	}
	if left != 0 || common < 1 || common != max(len(a), len(b))-1 || len(a) != len(b) {
		return false
	}
	// An implicit distinction needs additional detail, beyond a restatement
	// of the common question. The readers still have to verify that detail.
	if a["before"] && b["after"] || a["after"] && b["before"] {
		return !t["still"] && !t["already"] && !t["once"] && !t["until"]
	}
	return t.missing(a, b) < 4
}

func contextChange(e string, s Source, other, q string) string {
	q = strings.ToLower(strings.TrimSpace(q))
	old := strings.ToLower(s.Q)
	if len(tokens(q)) == 0 || !strings.HasSuffix(q, "?") || strings.Count(q, "?") != 1 || formatRequest.MatchString(q) {
		return "request"
	}
	// Allow date requests phrased as "which day" or "what year".

	if !slices.Equal(unit.FindAllString(calendar.ReplaceAllString(q, ""), -1), unit.FindAllString(calendar.ReplaceAllString(old, ""), -1)) {
		return "unit"
	}
	for _, rx := range []*regexp.Regexp{amount, scope} {
		if !slices.Equal(rx.FindAllString(old, -1), rx.FindAllString(q, -1)) {
			return "scope"
		}
	}
	if strings.Contains(q, " and ") && !strings.Contains(old, " and ") && !strings.Contains(strings.ToLower(s.A), " and ") {
		return "multipart"
	}
	if negate.MatchString(q) != negate.MatchString(old) || strings.Contains(q, "before") && strings.Contains(old, "after") || strings.Contains(q, "after") && strings.Contains(old, "before") {
		return "condition"
	}
	if sender.MatchString(q) && receiver.MatchString(old) && !strings.HasSuffix(q, " to?") || receiver.MatchString(q) && sender.MatchString(old) && !strings.HasPrefix(old, "where ") {
		return "role"
	}
	if conflictingQualifier(e, s.Q+" "+s.A, q) || ambiguousContext(e, s.Q, other, q) {
		return "qualifier"
	}
	a, b := ridgeTokens(ridgeWords, q), ridgeTokens(ridgeWords, old)
	x, y := a.missing(b, nil), b.missing(a, nil)
	if x+y == 0 && !slices.Equal(tokens(q), tokens(old)) || min(x, y) > 0 && max(x, y) <= 2 && len(a) > max(x, y)+3 || x == 0 && y > 0 {
		return "substitution"
	}
	for _, v := range unit.FindAllString(strings.ToLower(s.A), -1) {
		if !slices.Contains(unit.FindAllString(strings.ToLower(e), -1), v) {
			return "unsupported unit"
		}
	}
	for _, v := range amount.FindAllString(strings.ToLower(s.A), -1) {
		if !slices.Contains(amount.FindAllString(strings.ToLower(e), -1), v) {
			return "unsupported quantity"
		}
	}
	return ""
}

func (w Ridge) contextualScore(c Case, i, j int, read reader) (string, float64, error) {
	s, q := c.Sources[j], c.Targets[i].Q
	if why := contextChange(c.Evidence, s, c.Sources[1-j].Q, q); why != "" {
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
	v, err := read(false, i, 2+j*2, q, s.Q, false)
	if err != nil {
		return "", 0, err
	}
	aligned := l.Start == t.Start && l.End == t.End
	if v.Score < .003 && !(aligned && literalSupport(s, c.Evidence, l)) {
		return "intent", 0, nil
	}
	u, err := read(false, i, 1+j*2, q, s.A, true)
	if err != nil {
		return "", 0, err
	}
	if u.Score <= -16 || !intactSpan(s.A, u) {
		return "answer mismatch", 0, nil
	}
	n, err := read(true, j, 0, c.Evidence, s.A, false)
	if err != nil {
		return "", 0, err
	}
	if !ridgeSupport(c.Evidence, s.A, t.span(c.Evidence), u.span(s.A), n.Score) && !(aligned && v.Score > .6 && len(tokens(s.A)) <= 14 && anchors(t.span(c.Evidence)).missing(anchors(s.A), nil) == 0 && len(anchors(t.span(c.Evidence))) > 0) {
		return "evidence", 0, nil
	}
	z := w.logit(c, i, j, l, t, u, n, v)
	// Limit extrapolation of the learned reward for words outside
	// both the evidence and the original question.
	extra := ridgeTokens(ridgeWords, q).missing(ridgeTokens(ridgeWords, s.Q), ridgeTokens(ridgeWords, c.Evidence))
	z -= max(0, w[len(w)-3]) * float64(max(0, extra-9))
	// Reward simultaneous interval agreement and strong directional
	// entailment, bounded by the weaker of the two evidence margins.
	if aligned && v.Score > .6 {
		z += 2 * v.Score * math.Tanh(min(t.Score, l.Score)/2)
	}
	return "score", z, nil
}

func (w Ridge) contextual(c Case, i int, read reader) (ContrastDecision, error) {
	if c.Targets[i].State != "current" {
		return strictPolicy(c, i, read)
	}
	d := ContrastDecision{Choice: "F"}
	z := [2]float64{math.Inf(-1), math.Inf(-1)}
	for j := range c.Sources {
		reason, score, err := w.contextualScore(c, i, j, read)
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
