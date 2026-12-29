package shadow

import "testing"

func TestShadowModels(t *testing.T) {
	c := Case{ID: "one", Sources: []Source{{"BLUE blue?", "sky"}, {"Red apple", "fruit"}}, Targets: []Target{{Q: "blue", State: "current"}}, Evidence: "sky blue fruit red"}
	other := c
	other.ID = "two"
	s := Study{Train: []Case{c}, Calibrate: []Case{other}, Keys: Labels{"one": {"YY", "A"}, "two": {"YY", "B"}}}
	dense := Dense{"one": {Target: [4][2]float64{{-.5, 1}}, Pair: .5}}
	if h := Hybrid(c, 0, dense[c.ID]); h != [2]float64{.25, .5} {
		t.Fatal(h)
	}
	models := Models(s, dense)
	if len(models) != 14 {
		t.Fatal(len(models))
	}
	for _, m := range models {
		p := m.Predict(c, 0)
		if m.K == 1 && p.Pick != p.Rank[0] {
			t.Fatal(m.Name, p)
		}
		if m.Name == "adjusted" && (p.Raw != .375 || p.Pick != 1) {
			t.Fatal(p)
		}
		if m.Name == "lexical" && (p.Raw != 1 || p.Score >= .5) {
			t.Fatal(p)
		}
	}
	before := Models(s, nil)
	if len(before) != 8 {
		t.Fatal(len(before))
	}
	s.Keys["held"] = Label{"NN", "F"}
	other.ID = "held"
	s.Audit = []Case{other}
	for i, m := range Models(s, nil) {
		p := m.Predict(other, 0)
		if p != before[i].Predict(c, 0) || p.Pick != 0 {
			t.Fatal(m.Name, p)
		}
	}
}

// Both sources tie under token-set cosine. Ordered phrase alignment
// distinguishes the valid source only if the learned model sees both.
func TestLearnedReranking(t *testing.T) {
	c := Case{ID: "fit", Sources: []Source{{"B to A", "left"}, {"A to B", "right"}}, Targets: []Target{{Q: "A to B", State: "current"}}, Evidence: "A to B right"}
	s := Study{Train: []Case{c}, Keys: Labels{"fit": {"YY", "B"}}}
	for _, m := range Models(s, nil) {
		p := m.Predict(c, 0)
		want := 0
		if m.Name != "lexical" && m.K == 2 {
			want = 1
		}
		if p.Rank != [2]int{0, 1} || p.Pick != want {
			t.Errorf("%s k=%d: %v", m.Name, m.K, p)
		}
	}
}
