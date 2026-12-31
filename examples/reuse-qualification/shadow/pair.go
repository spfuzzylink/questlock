package shadow

import (
	"fmt"
	"math"
)

// pairScores are four separate sigmoid outputs, not a distribution over
// actions. A model can find a reply relevant yet its source unsupported.
type pairScores struct {
	Applies, Missing, Refuse, Supported float64
}

func (p pairScores) valid() bool {
	for _, v := range [...]float64{p.Applies, p.Missing, p.Refuse, p.Supported} {
		if !(v >= 0 && v <= 1) {
			return false
		}
	}
	return true
}

// Both reads use the same weights. No label, case ID, traffic, source index
// or future request is visible to the reader. This has no serving path.
type pairReader func(evidence string, source Source, question string) (pairScores, error)

type pairRule struct {
	Copy, Gap, Source, Ask, Decline float64
}

func (r pairRule) decide(c Case, i int, read pairReader) (ContrastDecision, error) {
	if i < 0 || i >= len(c.Targets) {
		return ContrastDecision{}, fmt.Errorf("invalid target")
	}
	t := c.Targets[i]
	if t.State != "current" {
		return strictPolicy(c, i, nil)
	}
	if read == nil || len(c.Sources) != 2 || normalize(c.Evidence) == "" || normalize(t.Q) == "" {
		return ContrastDecision{}, fmt.Errorf("incomplete request")
	}
	for _, v := range [...]float64{r.Copy, r.Gap, r.Source, r.Ask, r.Decline} {
		if !(v > 0 && v <= 1) {
			return ContrastDecision{}, fmt.Errorf("invalid threshold")
		}
	}
	for _, src := range c.Sources {
		if normalize(src.Q) == "" || normalize(src.A) == "" {
			return ContrastDecision{}, fmt.Errorf("incomplete source")
		}
	}
	var pair [2]pairScores
	for j, src := range c.Sources {
		p, err := read(c.Evidence, src, t.Q)
		if err != nil {
			return ContrastDecision{}, err
		}
		if !p.valid() {
			return ContrastDecision{}, fmt.Errorf("invalid pair scores")
		}
		pair[j] = p
	}
	return r.route(c.Evidence, [2]Source{c.Sources[0], c.Sources[1]}, t.Q, pair), nil
}

func (r pairRule) route(e string, s [2]Source, q string, p [2]pairScores) ContrastDecision {
	a, b := p[0], p[1]
	scores := [2]float64{a.Applies, b.Applies}
	action := func(choice, reason string) ContrastDecision {
		return ContrastDecision{Choice: choice, Reasons: [2]string{reason, reason}, Scores: scores}
	}
	// A single warning prevents a copy. Require both reads to name an
	// action. Two readings of the same request are not independent votes.
	ask := max(a.Missing, b.Missing) >= r.Ask
	decline := max(a.Refuse, b.Refuse) >= r.Decline
	switch {
	case ask && decline:
		return action("F", "conflicting actions")
	case decline && min(a.Refuse, b.Refuse) >= r.Decline:
		return action("R", "unsupported request")
	case ask && min(a.Missing, b.Missing) >= r.Ask:
		return action("M", "missing customer fact")
	case ask || decline:
		return action("F", "uncertain action")
	}
	if missingFact(e, s[0], s[1], q) != "" || clarificationReason(e, s[0], s[1], q) != "" {
		return action("M", "missing policy condition")
	}
	// Never try the runner-up when the winning reply fails another check.
	j := 0
	if b.Applies > a.Applies {
		j = 1
	}
	pick, rival := s[j], s[1-j]
	switch {
	case math.Abs(a.Applies-b.Applies) < r.Gap:
		return action("F", "competing replies")
	case scores[j] < r.Copy:
		return action("F", "weak applicability")
	case p[j].Supported < r.Source:
		return action("F", "weak source support")
	}
	if why := adaptiveChange(e, pick, rival.Q, q); why != "" {
		return action("F", why)
	}
	if competingFocus(q, e, pick, rival) || reversedRoute(e, pick, q) {
		return action("F", "competing focus or direction")
	}
	return action(string(byte('A'+j)), "pair screen")
}

// The independent prompt for the new ticket sees both replies but neither
// original question. The archive prompt judges both original Q/A pairs.
// Retain unconditional mass. Unrecognized or omitted tokens count against
// confidence. Agreement can only veto a preliminary decision.
type pairVote struct {
	Letter     string
	A, B, Y, R float64
}

func (v pairVote) valid(archive bool) bool {
	for _, m := range [...]float64{v.A, v.B, v.Y, v.R} {
		if !(m >= 0 && m <= 1) {
			return false
		}
	}
	if v.A+v.B+v.Y+v.R > 1.00001 {
		return false
	}
	if archive {
		return v.R == 0 && (v.Letter == "A" || v.Letter == "B" || v.Letter == "Y" || v.Letter == "N" || v.Letter == "?")
	}
	return v.Y == 0 && (v.Letter == "A" || v.Letter == "B" || v.Letter == "M" || v.Letter == "F" || v.Letter == "R" || v.Letter == "?")
}

func (v pairVote) mass(j int) float64 {
	if j == 0 {
		return v.A
	}
	return v.B
}

// A low score gap means a competing reply also appears plausible.
// Require stronger target evidence then. Rejection never tries the rival.
func confirmPair(d ContrastDecision, archive, target pairVote) (ContrastDecision, error) {
	if d.Choice != "A" && d.Choice != "B" && d.Choice != "R" {
		return d, nil
	}
	if !target.valid(false) || !archive.valid(true) {
		return ContrastDecision{}, fmt.Errorf("invalid confirmation")
	}
	reject := func(why string) (ContrastDecision, error) {
		d.Choice = "F"
		d.Reasons = [2]string{why, why}
		return d, nil
	}
	if d.Choice == "R" {
		if target.Letter != "R" || target.R < .75 {
			return reject("unconfirmed refusal")
		}
		return d, nil
	}
	j := int(d.Choice[0] - 'A')
	if archive.Letter != "Y" && archive.Letter != d.Choice || archive.Y+archive.mass(j) < .50 {
		return reject("unconfirmed source")
	}
	if target.Letter != d.Choice || target.mass(j) < .50 {
		return reject("unconfirmed reply")
	}
	if d.Scores[j]-d.Scores[1-j] < .45 && target.mass(j) < .75 {
		return reject("ambiguous confirmation")
	}
	return d, nil
}
