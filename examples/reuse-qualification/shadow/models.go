package shadow

import (
	"math"
	"math/rand/v2"
	"strings"
	"unicode"
)

type Model struct {
	Name    string
	K       int
	Predict func(Case, int) Prediction
}

type Prediction struct {
	Rank       [2]int // retrieval order before reranking
	Pick       int
	Raw, Score float64
}

func tokens(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// Binary bag-of-words cosine and directional coverage.
func overlap(a, b []string) (cos, ab, ba float64) {
	x, y := map[string]bool{}, map[string]bool{}
	for _, t := range a {
		x[t] = true
	}
	for _, t := range b {
		y[t] = true
	}
	if len(x)*len(y) == 0 {
		return
	}
	var n float64
	for t := range x {
		if y[t] {
			n++
		}
	}
	return n / math.Sqrt(float64(len(x)*len(y))), n / float64(len(x)), n / float64(len(y))
}

func lexical(c Case, i int) (scores [2]float64) {
	a := tokens(c.Targets[i].Q)
	for j, q := range c.Sources {
		scores[j], _, _ = overlap(a, tokens(q.Q))
	}
	return
}

// Hybrid weights lexical and dense cosine equally.
func Hybrid(c Case, i int, sim Similarity) [2]float64 {
	x := lexical(c, i)
	for j := range x {
		x[j] = (x[j] + sim.Target[i][j]) / 2
	}
	return x
}

type vector [21]float64

func dot(a, b *vector) (v float64) {
	for i, x := range a {
		v += x * b[i]
	}
	return
}
func add(w, x *vector, step float64) {
	for i, v := range x {
		w[i] += step * v
	}
}

func bigrams(words []string) (pairs []string) {
	for i := 1; i < len(words); i++ {
		pairs = append(pairs, words[i-1]+" "+words[i])
	}
	return
}

func pair(a, b []string, cos float64) vector {
	freq, ab, ba := overlap(a, b)
	ordered, forward, backward := overlap(bigrams(a), bigrams(b))
	return vector{1, freq, ab, ba, ordered, forward, backward, cos}
}

// Joint token interaction encoder. Each token attends in a common pool
// across all four fields. Encode its role, relative position and unigram
// and left/right bigram alignments in each field, without a fixed vocabulary.
func joint(fields [4][]string) (rows []vector) {
	for role, words := range fields {
		for i, t := range words {
			x := vector{1}
			x[1+role] = 1
			for k, other := range fields {
				p := 5 + 4*k
				for j, u := range other {
					if t != u {
						continue
					}
					x[p] = 1
					x[p+1] = float64(j+1) / float64(len(other))
					if i > 0 && j > 0 && words[i-1] == other[j-1] {
						x[p+2] = 1
					}
					if i+1 < len(words) && j+1 < len(other) && words[i+1] == other[j+1] {
						x[p+3] = 1
					}
				}
			}
			rows = append(rows, x)
		}
	}
	return
}

type example struct {
	x     vector
	rows  []vector
	label float64
}

func encode(c Case, i, j int, cos float64, full bool) example {
	q, s := tokens(c.Targets[i].Q), tokens(c.Sources[j].Q)
	e := example{x: pair(q, s, cos)}
	if full {
		e.rows = joint([4][]string{q, s, tokens(c.Sources[j].A), tokens(c.Evidence)})
	}
	return e
}

func sigmoid(x float64) float64 { return 1 / (1 + math.Exp(-x)) }

// Binary cross entropy SGD. A zero rate is read-only prediction.
// Logistic uses the pair features directly. The pair MLP adds six
// tanh units. Joint uses learned softmax attention over token interactions
// and trains both attention and token values with the same loss.
type classifier struct {
	name              string
	hidden            [6]vector
	output, attention vector
}

func (m *classifier) run(e example, rate float64) float64 {
	x := e.x
	var weights []float64
	switch m.name {
	case "pair":
		x = vector{1}
		for i := range m.hidden {
			x[i+1] = math.Tanh(dot(&m.hidden[i], &e.x))
		}
	case "joint":
		weights = make([]float64, len(e.rows))
		peak := math.Inf(-1)
		for i := range weights {
			weights[i] = dot(&m.attention, &e.rows[i])
			peak = max(peak, weights[i])
		}
		sum := 0.
		for i, w := range weights {
			weights[i] = math.Exp(w - peak)
			sum += weights[i]
		}
		x = vector{1}
		if sum > 0 {
			x = vector{}
			for i, w := range weights {
				weights[i] /= sum
				add(&x, &e.rows[i], w/sum)
			}
		}
	}
	logit := dot(&m.output, &x)
	p := sigmoid(logit)
	if rate == 0 {
		return p
	}
	step := rate * (e.label - p)
	switch m.name {
	case "pair":
		for i := range m.hidden {
			v := x[i+1]
			add(&m.hidden[i], &e.x, step*m.output[i+1]*(1-v*v))
		}
	case "joint":
		for i, w := range weights {
			add(&m.attention, &e.rows[i], step*w*(dot(&m.output, &e.rows[i])-logit))
		}
	}
	add(&m.output, &x, step)
	return p
}

func train(name string, data []example) *classifier {
	m := &classifier{name: name}
	rng := rand.New(rand.NewPCG(51, 1))
	for i := range m.hidden {
		for j := range m.hidden[i] {
			m.hidden[i][j] = rng.Float64() - 0.5
		}
	}
	for epoch := range 80 {
		for _, i := range rng.Perm(len(data)) {
			m.run(data[i], 0.08/(1+float64(epoch)/20))
		}
	}
	return m
}

func current(cases []Case, keys Labels, visit func(Case, int, Label)) {
	for _, c := range cases {
		for i, t := range c.Targets {
			if t.State == "current" {
				visit(c, i, keys[c.ID])
			}
		}
	}
}

// Fit a nondecreasing logistic calibration curve on the selected candidates
// only. Constrain slope to prevent inverted rankings on small samples.
func calibrated(s Study, name string, k int, predict func(Case, int) Prediction) Model {
	var samples []example
	current(s.Calibrate, s.Keys, func(c Case, i int, l Label) {
		p := predict(c, i)
		e := example{x: vector{1, p.Raw}}
		if l.Valid(c, i, p.Pick) {
			e.label = 1
		}
		samples = append(samples, e)
	})
	var w vector
	for range 400 {
		var gradient vector
		for _, e := range samples {
			add(&gradient, &e.x, e.label-sigmoid(dot(&w, &e.x)))
		}
		add(&w, &gradient, 1/float64(max(1, len(samples))))
		w[1] = max(0, w[1])
	}
	return Model{name, k, func(c Case, i int) Prediction {
		p := predict(c, i)
		p.Score = sigmoid(w[0] + w[1]*p.Raw)
		return p
	}}
}

// Models fits on current training pairs, including both competing sources.
// Learned probes rerank a lexical shortlist (hybrid when dense is present).
// For retrieval-only controls widening K affects recall, never the best pick.
func Models(s Study, dense Dense) []Model {
	var data []example
	current(s.Train, s.Keys, func(c Case, i int, l Label) {
		for j, cos := range dense[c.ID].Target[i] {
			e := encode(c, i, j, cos, true)
			if l.Valid(c, i, j) {
				e.label = 1
			}
			data = append(data, e)
		}
	})
	var models []Model
	names := []string{"lexical", "logistic", "pair", "joint"}
	if dense != nil {
		names = append(names, "dense", "hybrid", "adjusted")
	}
	for _, name := range names {
		var learner *classifier
		switch name {
		case "logistic", "pair", "joint":
			learner = train(name, data)
		}
		for _, k := range []int{1, 2} {
			predict := func(c Case, i int) Prediction {
				sim := dense[c.ID]
				var scores [2]float64
				switch {
				case name == "lexical" || dense == nil:
					scores = lexical(c, i)
				case name == "dense":
					scores = sim.Target[i]
				default:
					scores = Hybrid(c, i, sim)
					if name == "adjusted" {
						pairCos, _, _ := overlap(tokens(c.Sources[0].Q), tokens(c.Sources[1].Q))
						penalty := 0.5 * max(0, (pairCos+sim.Pair)/2)
						for j := range scores {
							scores[j] -= penalty
						}
					}
				}
				p := Prediction{Rank: [2]int{0, 1}, Raw: math.Inf(-1)}
				if scores[1] > scores[0] {
					p.Rank = [2]int{1, 0}
				}
				for _, j := range p.Rank[:k] {
					raw := scores[j]
					if learner != nil {
						raw = learner.run(encode(c, i, j, sim.Target[i][j], name == "joint"), 0)
					}
					if raw > p.Raw {
						p.Pick, p.Raw = j, raw
					}
				}
				return p
			}
			models = append(models, calibrated(s, name, k, predict))
		}
	}
	return models
}
