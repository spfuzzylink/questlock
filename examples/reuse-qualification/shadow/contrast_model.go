package shadow

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Readout is either an entailment softmax or the best answer-span logit
// advantage over the null span. Intervals use Unicode code points, not bytes.
type Readout struct {
	Start, End int
	Score      float64
	Tokens, US int64
}

// Reads are deliberately separate from labels and traffic metadata.
// Source: evidence entails answer, original QA on evidence and on answer.
// Target: QA on evidence, then QA on answer and target-to-original NLI per source.
type Reads struct {
	ID               string
	Sources, Targets [][]Readout
	RSS              int64
}

func (d Readout) valid(text string) bool {
	if d.Tokens < 1 || d.Tokens > 512 || d.US <= 0 || d.US > 180000000 || math.IsNaN(d.Score) || math.IsInf(d.Score, 0) {
		return false
	}
	if text == "" {
		return d.Start == 0 && d.End == 0 && d.Score >= 0 && d.Score <= 1
	}
	return d.Start >= 0 && d.End > d.Start && d.End <= utf8.RuneCountInString(text)
}

func (r Reads) check(c Case) error {
	bad := fmt.Errorf("invalid compact model measurement for %s", c.ID)
	if c.ID == "" || r.ID != c.ID || r.RSS <= 0 || len(r.Sources) != 2 || len(r.Targets) != 4 || len(c.Sources) != 2 || len(c.Targets) != 4 || c.Evidence == "" {
		return bad
	}
	for j, row := range r.Sources {
		s := c.Sources[j]
		if s.Q == "" || s.A == "" || len(row) != 3 || !row[0].valid("") || !row[1].valid(c.Evidence) || !row[2].valid(s.A) {
			return bad
		}
	}
	for i, row := range r.Targets {
		t := c.Targets[i]
		if t.Q == "" {
			return bad
		}
		switch t.State {
		case "pending", "denied", "expired", "revised":
			if len(row) != 0 {
				return bad
			}
		case "current":
			if len(row) != 5 || !row[0].valid(c.Evidence) {
				return bad
			}
			for j, s := range c.Sources {
				if !row[1+j*2].valid(s.A) || !row[2+j*2].valid("") {
					return bad
				}
			}
		default:
			return bad
		}
	}
	return nil
}

func (d Readout) span(text string) string { return string([]rune(text)[d.Start:d.End]) }

// ContrastDecision records a counterfactual choice. F defers to the common
// fresh path, including clarification. This package never emits answer text.
type ContrastDecision struct {
	Choice  string
	Reasons [2]string
	Scores  [2]float64
}

var quantities = regexp.MustCompile(`[+$€£-]?[0-9]+(?:[.,][0-9]+)*%?`)

var constraints = regexp.MustCompile(`(?i)\b(and|or|not|never|without|only|except|unless|if|instead|before|after|per|just|both|neither|each|until|excluding|no|nor|but|under|over|less|more|exactly|format|answer|translate|reply|respond|language|words|digits|list|name only|json|csv|xml|table|minutes?|hours?|days?|weeks?|months?|years?|dollars?|euros?)\b|[0-9]+|[,:;/!%$€£]`)

func unverifiedChange(q, s string) bool {
	a, b := tokens(q), tokens(s)
	if len(a) == 0 || len(b) == 0 || strings.Count(q, "?") != 1 || !strings.HasSuffix(strings.TrimSpace(q), "?") {
		return true
	}
	if !slices.Equal(constraints.FindAllString(strings.ToLower(q), -1), constraints.FindAllString(strings.ToLower(s), -1)) {
		return true
	}
	// A near duplicate differing by just one content slot can reverse a
	// transaction. Also exclude identical bags in a different order.
	var removed, added int
	for _, w := range a {
		if !slices.Contains(b, w) {
			added++
		}
	}
	for _, w := range b {
		if !slices.Contains(a, w) {
			removed++
		}
	}
	if added+removed == 0 {
		return !slices.Equal(a, b)
	}
	if added == 0 && removed > 0 || removed == 0 && added > 0 {
		return true
	}
	return min(added, removed) == 1 && max(added, removed) <= 2 && min(len(a), len(b)) >= 4
}

// Preserve amounts, currencies, hyphens, signs and units in literal support.
// Only a final full stop, space and case are insignificant.
func words(text string) string {
	return strings.ToLower(strings.TrimSuffix(strings.TrimSpace(text), "."))
}

func literalSupport(s Source, e string, original Readout) bool {
	value := words(original.span(e))
	a := words(s.A)
	if len(tokens(value)) == 0 || len(tokens(a)) == 0 {
		return false
	}
	if len(value) == 0 || !utf8.ValidString(a) {
		return false
	}
	// Never carve a number from a larger quantity or drop an attached unit.
	body := []rune(e)
	if original.Start > 0 && strings.ContainsRune("$€£+-", body[original.Start-1]) || original.End < len(body) && strings.ContainsRune("%", body[original.End]) {
		return false
	}
	if a == value {
		return true
	}
	start, end := original.Start, original.End
	runes := []rune(e)
	// Match the occurrence that actually contains the predicted interval.
	for j := max(0, end-utf8.RuneCountInString(a)-1); j <= start; j++ {
		k := j + utf8.RuneCountInString(a)
		if k < end || k > len(runes) || j > 0 && !unicode.IsSpace(runes[j-1]) || k < len(runes) && !unicode.IsSpace(runes[k]) && !strings.ContainsRune(".,;:!?", runes[k]) {
			continue
		}
		if words(string(runes[j:k])) == a {
			return true
		}
	}
	// Allow short grammatical wrappers around the complete value.
	if len(tokens(a)) > 10 || !strings.Contains(" "+a+" ", " "+value+" ") {
		return false
	}
	rest := strings.Replace(" "+a+" ", " "+value+" ", " ", 1)
	for _, word := range strings.Fields(rest) {
		if !strings.Contains(" a an the in at on from for to it is are does they ", " "+word+" ") {
			return false
		}
	}
	return true
}

const contrastFloor = .05

// A read function gives the model only a pair of strings. The position
// addresses a value in the separately validated scalar measurement record.
type reader func(source bool, index, column int, question, context string, qa bool) (Readout, error)

func (r Reads) lookup(source bool, i, k int, _, _ string, _ bool) (Readout, error) {
	if source {
		return r.Sources[i][k], nil
	}
	return r.Targets[i][k], nil
}

func compareSource(c Case, i, j int, floor float64, read reader) (string, float64, error) {
	q, s := c.Targets[i].Q, c.Sources[j]
	if unverifiedChange(q, s.Q) {
		return "constraint change", 0, nil
	}
	x, err := read(false, i, 0, q, c.Evidence, true)
	if err != nil {
		return "", 0, err
	}
	if x.Score <= 0 {
		return "target null", 0, nil
	}
	l, err := read(true, j, 1, s.Q, c.Evidence, true)
	if err != nil {
		return "", 0, err
	}
	if l.Score <= 0 {
		return "source null", 0, nil
	}
	if l.Start != x.Start || l.End != x.End {
		return "different span", 0, nil
	}
	pair, err := read(false, i, 2+2*j, q, s.Q, false)
	if err != nil {
		return "", 0, err
	}
	// The hyperbolic tangent is the difference of the two probabilities
	// after a two-way softmax over the best span and the null. The minimum
	// cannot be improved by a stronger unrelated signal.
	score := min(pair.Score, math.Tanh(min(l.Score, x.Score)/2))
	if score <= floor {
		return "weakest link", score, nil
	}
	if !literalSupport(s, c.Evidence, l) {
		n, err := read(true, j, 0, c.Evidence, s.A, false)
		if err != nil {
			return "", 0, err
		}
		if n.Score < .8 || !slices.Equal(quantities.FindAllString(s.A, -1), quantities.FindAllString(l.span(c.Evidence), -1)) {
			return "source support", score, nil
		}
		a, err := read(true, j, 2, s.Q, s.A, true)
		if err != nil {
			return "", 0, err
		}
		b, err := read(false, i, 1+2*j, q, s.A, true)
		if err != nil {
			return "", 0, err
		}
		if a.Score <= 0 || b.Score <= 0 || a.Start != b.Start || a.End != b.End {
			return "answer mismatch", score, nil
		}
	}
	return "match", score, nil
}

// Neither labels nor family, traffic or change category are features.
func decide(c Case, i int, floor float64, read reader) (ContrastDecision, error) {
	t := c.Targets[i]
	d := ContrastDecision{Choice: "F"}
	if t.State != "current" {
		switch t.State {
		case "denied":
			d.Choice = "D"
		case "pending":
			d.Choice = "P"
		case "expired", "revised":
		default:
			return ContrastDecision{}, fmt.Errorf("invalid state")
		}
		d.Reasons = [2]string{t.State, t.State}
		return d, nil
	}
	for j := range c.Sources {
		reason, score, err := compareSource(c, i, j, floor, read)
		if err != nil {
			return ContrastDecision{}, err
		}
		d.Reasons[j], d.Scores[j] = reason, score
	}
	switch {
	case d.Reasons[0] == "match" && d.Reasons[1] == "match":
		d.Reasons = [2]string{"competing", "competing"}
	case d.Reasons[0] == "match":
		d.Choice = "A"
	case d.Reasons[1] == "match":
		d.Choice = "B"
	}
	return d, nil
}
