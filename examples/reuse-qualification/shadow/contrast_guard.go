package shadow

import (
	"errors"
	"strings"
)

// Distinguish explicitly named subgroups without prescribing a business
// taxonomy. For example "public cabins" and "staff cabins" share a head
// noun but cannot inherit each other's permissions. Only veto proposals.
// This does not infer that equal modifiers imply equal rights.
type modifiers map[string]map[string]bool

func adjacent(s string) modifiers {
	out := modifiers{}
	for _, clause := range strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(".?!;,\n:", r) }) {
		words := tokens(clause)
		for i := 1; i < len(words); i++ {
			x, y := words[i-1], words[i]
			if len(x) < 3 || len(y) < 3 || strings.Contains(" the and are for has can may its his her not from you she was but our with that your ", " "+x+" ") {
				continue
			}
			if len(y) > 3 {
				y = strings.TrimSuffix(y, "s")
			}
			if out[y] == nil {
				out[y] = map[string]bool{}
			}
			out[y][x] = true
		}
	}
	return out
}

func conflictingQualifier(evidence, original, target string) bool {
	a, b := adjacent(original), adjacent(target)
	for head, values := range adjacent(evidence) {
		if len(values) < 2 {
			continue
		}
		for left := range a[head] {
			if !values[left] {
				continue
			}
			for right := range b[head] {
				if values[right] && left != right {
					return true
				}
			}
		}
	}
	return false
}

// Only 13 previously unseen reads per organization, in arrival order.
// If a contender could not be checked, discard the whole target decision.
const guardLimit = 13

var errGuardLimit = errors.New("case reader budget exhausted")

func (w Ridge) guarded(c Case, i int, read reader) (ContrastDecision, error) {
	if c.Targets[i].State != "current" {
		return strictPolicy(c, i, read)
	}
	d := ContrastDecision{Choice: "F"}
	for j, src := range c.Sources {
		if conflictingQualifier(c.Evidence, src.Q+" "+src.A, c.Targets[i].Q) {
			d.Reasons[j] = "conflicting qualifier"
			continue
		}
		reason, z, err := w.assess(c, i, j, read)
		if errors.Is(err, errGuardLimit) {
			return ContrastDecision{Choice: "F", Reasons: [2]string{"check limit", "check limit"}}, nil
		}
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

func GuardedPolicy() (Policy, error) {
	cs, err := ContrastDevelopment()
	if err != nil {
		return nil, err
	}
	rows, err := readContrast(developmentReads, cs, 1)
	if err != nil {
		return nil, err
	}
	keys, err := developmentLabels()
	if err != nil {
		return nil, err
	}
	w, err := fitRidge(cs, rows, keys, "")
	if err != nil {
		return nil, err
	}
	return w.guarded, nil
}

// GuardInstruction is appended to both matched fresh paths.
const GuardInstruction = " If the user's category, status or item would change the answer and they omitted it, ask a specific clarifying question before answering. Do not guess or merely list alternatives."
