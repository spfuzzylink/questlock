package shadow

import (
	"fmt"
	"math"
	"regexp"
	"strings"
)

// Ridge stores the uncalibrated logistic coefficients, intercept first.
type Ridge []float64

var ridgeWords = regexp.MustCompile(`[\pL\pN_]+`)
var ridgeDigits = regexp.MustCompile(`\p{Nd}+`)

type ridgeSet map[string]bool

func ridgeTokens(re *regexp.Regexp, text string) ridgeSet {
	set := ridgeSet{}
	for _, word := range re.FindAllString(strings.ToLower(text), -1) {
		set[word] = true
	}
	return set
}

func (x ridgeSet) missing(y, z ridgeSet) (n int) {
	for w := range x {
		if !y[w] && !z[w] {
			n++
		}
	}
	return
}

func ridgeBit(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// Only the five named readouts and text enter the feature vector. Intervals
// for l and t refer to the evidence, while u refers to the cached answer.
func ridgeFeatures(c Case, i, j int, l, t, u, n, v Readout) Ridge {
	src := c.Sources[j]
	a, q, s, e := src.A, c.Targets[i].Q, src.Q, c.Evidence
	x := make(Ridge, 1, 71)
	x[0] = 1
	for _, score := range []float64{l.Score, t.Score, u.Score} {
		x = append(x, .1*score, math.Tanh(score/3))
	}
	for _, score := range []float64{n.Score, v.Score} {
		x = append(x, score, .09*math.Log((score+.000001)/(1.000001-score)))
	}
	tok := func(text string) ridgeSet { return ridgeTokens(ridgeWords, text) }
	A, Q, S, E := tok(a), tok(q), tok(s), tok(e)
	L, T, U := tok(l.span(e)), tok(t.span(e)), tok(u.span(a))
	for _, pair := range [][2]ridgeSet{{A, T}, {A, E}, {S, Q}, {S, E}, {Q, E}, {L, T}, {T, U}, {A, S}, {A, Q}} {
		p, r := pair[0], pair[1]
		common := len(p) - p.missing(r, nil)
		x = append(x, float64(common)/float64(max(1, len(p)+len(r)-common)),
			float64(len(p)-common)/float64(max(1, len(p))), float64(len(r)-common)/float64(max(1, len(r))),
			ridgeBit(common == len(p) && common == len(r)))
	}
	var first [3]string
	for k, text := range []string{q, s, a} {
		set := []ridgeSet{Q, S, A}[k]
		if fields := strings.Fields(text); len(fields) > 0 {
			first[k] = strings.ToLower(fields[0])
		}
		wh := false
		switch first[k] {
		case "who", "what", "where", "why", "which", "when", "how":
			wh = true
		}
		x = append(x, float64(len(set))/10, ridgeBit(strings.Contains(text, "?")), ridgeBit(strings.Contains(text, ",")),
			ridgeBit(strings.Contains(text, "-")), ridgeBit(set["and"]), ridgeBit(wh))
	}
	extra := func(x, y string) float64 {
		return ridgeBit(ridgeTokens(ridgeDigits, x).missing(ridgeTokens(ridgeDigits, y), nil) > 0)
	}
	return append(x, ridgeBit(first[0] == first[1]), ridgeBit(t.Start == l.Start), ridgeBit(t.End == l.End),
		float64(Q.missing(S, E)), extra(a, e), extra(q, s))
}

func (w Ridge) score(x Ridge) (sum float64) {
	for k, value := range x {
		sum += w[k] * value
	}
	return
}

func (w Ridge) logit(c Case, i, j int, l, t, u, n, v Readout) float64 {
	return w.score(ridgeFeatures(c, i, j, l, t, u, n, v))
}

func fitRidge(cases []Case, rows []observation, labels Labels, omit string) (Ridge, error) {
	if len(cases) != len(rows) {
		return nil, fmt.Errorf("incomplete ridge observations")
	}
	var features []Ridge
	var gold []float64
	omitted := false
	for k, c := range cases {
		if omit != "" && strings.HasPrefix(c.ID, omit) {
			omitted = true
			continue
		}
		r, label := rows[k].Result, labels[c.ID]
		if err := r.check(c); err != nil {
			return nil, err
		}
		if len(label.Sources) != 2 || len(label.Targets) != 4 || strings.Trim(label.Sources, "YN") != "" || strings.Trim(label.Targets, "ABXFMRDP") != "" {
			return nil, fmt.Errorf("invalid ridge labels %s", c.ID)
		}
		for i, target := range c.Targets {
			if target.State != "current" {
				continue
			}
			for j, source := range r.Sources {
				row := r.Targets[i]
				features = append(features, ridgeFeatures(c, i, j, source[1], row[0], row[1+2*j], source[0], row[2+2*j]))
				gold = append(gold, ridgeBit(label.Valid(c, i, j)))
			}
		}
	}
	if len(features) == 0 || omit != "" && !omitted {
		return nil, fmt.Errorf("empty ridge training or omitted group")
	}
	// Unit L2 penalty on every coefficient, including the intercept.
	w := make(Ridge, len(features[0]))
	for range 14 {
		h, g := make([]Ridge, len(w)), make(Ridge, len(w))
		for j := range w {
			h[j] = make(Ridge, j+1)
			h[j][j], g[j] = 1, -w[j]
		}
		for k, x := range features {
			p := sigmoid(w.score(x))
			for j, value := range x {
				g[j] += value * (gold[k] - p)
				d := value * p * (1 - p)
				for m := range h[j] {
					h[j][m] += d * x[m]
				}
			}
		}
		if err := ridgeSolve(h, g); err != nil {
			return nil, err
		}
		for j := range w {
			w[j] += g[j]
		}
	}
	return w, nil
}

// Solve the positive definite Newton system by Cholesky factorization in
// the lower triangle. The right-hand side becomes the update.
func ridgeSolve(h []Ridge, g Ridge) error {
	for i, row := range h {
		for j, v := range row {
			for k := range j {
				v -= row[k] * h[j][k]
			}
			if i == j {
				if !(v > 0) || math.IsInf(v, 0) {
					return fmt.Errorf("invalid ridge curvature")
				}
				row[i] = math.Sqrt(v)
			} else {
				row[j] = v / h[j][j]
				g[i] -= row[j] * g[j]
			}
		}
		g[i] /= row[i]
	}
	for i := len(g) - 1; i >= 0; i-- {
		for j := i + 1; j < len(g); j++ {
			g[i] -= h[j][i] * g[j]
		}
		g[i] /= h[i][i]
		if math.IsNaN(g[i]) || math.IsInf(g[i], 0) {
			return fmt.Errorf("invalid ridge update")
		}
	}
	return nil
}
