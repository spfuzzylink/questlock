package shadow

import (
	"encoding/json"
	"strings"
	"testing"
)

type novelCase struct {
	ID, Evidence string
	Sources      []Source
	Targets      []string
}

type probeTrial struct {
	name, inputHash, keyHash         string
	probe                            func(bool, string, []Source, string) string
	count, eligible, proposed, wrong int
}

var spanTrial = probeTrial{"novel", "08e90d62fcc4262d787948e5b65f20eb667c15bed56a0cf179a8d3a33a00c6f8", "c585704a008d06fad805b7e6fcfb060cc3b95e8a7b4dc5f99de1b9100f44e95d", SpanProbe, 12, 23, 0, 0}
var bindingTrial = probeTrial{"hold", "fd722d5a91698e663fa93968f960236cb2458e7ca965e2203598d9140ed264bf", "ac134f2c1468907912c218809021ca04a3e47e8031273410918e391de36a81c4", BindingProbe, 16, 32, 0, 0}

func (p probeTrial) load(t testing.TB) []novelCase {
	t.Helper()
	data, err := fixtures.ReadFile("testdata/" + p.name + ".json")
	var cases []novelCase
	if err != nil || digest(data) != p.inputHash || json.Unmarshal(data, &cases) != nil || len(cases) != p.count {
		t.Fatal("changed novel inputs")
	}
	return cases
}

func TestNovelSpan(t *testing.T)   { spanTrial.run(t) }
func TestHeldBinding(t *testing.T) { bindingTrial.run(t) }
func (p probeTrial) run(t *testing.T) {
	cases := p.load(t)
	data, err := fixtures.ReadFile("testdata/" + p.name + ".txt")
	if err != nil || digest(data) != p.keyHash {
		t.Fatal("changed key")
	}
	keys := strings.Fields(string(data))
	if len(keys) != 7*len(cases) {
		t.Fatal("incomplete keys")
	}
	var proposed, wrong, eligible int
	for j, c := range cases {
		k := keys[j*7:]
		if k[0] != c.ID || len(c.Targets) != 4 || len(c.Sources) != 2 || len(k[5]) != 2 || len(k[6]) != 4 {
			t.Fatal("bad case")
		}
		var out []string
		for i, q := range c.Targets {
			got := p.probe(true, c.Evidence, c.Sources, q)
			out = append(out, got)
			want := string(k[6][i])
			if want == "X" || want == "A" || want == "B" {
				eligible++
			}
			if got == "A" || got == "B" {
				proposed++
				if k[5][got[0]-'A'] != 'Y' || (want != "X" && got != want) {
					wrong++
				}
			}
		}
		t.Log(c.ID, k[6], out)
	}
	if eligible != p.eligible || proposed != p.proposed || wrong != p.wrong {
		t.Fatal(eligible, proposed, wrong)
	}
}

func BenchmarkSpanProbe(b *testing.B)    { spanTrial.bench(b) }
func BenchmarkBindingProbe(b *testing.B) { bindingTrial.bench(b) }
func (p probeTrial) bench(b *testing.B) {
	cases := p.load(b)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		c := cases[(i/4)%len(cases)]
		p.probe(true, c.Evidence, c.Sources, c.Targets[i%4])
	}
}

var witnessTrial = probeTrial{"final", "ea87fb7f70db86bdd021bc269ba39214aa6d8de043a93c4ece84a75731d96305", "5df63e60cdecdfb5ed5da89cc04cc36b5e01089c211687855758a5e53649ef9b", WitnessProbe, 18, 34, 4, 0}

func TestFinalWitness(t *testing.T)      { witnessTrial.run(t) }
func BenchmarkWitnessProbe(b *testing.B) { witnessTrial.bench(b) }

// A post-audit falsification. Ordered evidence terms do not bind the role
// of the extracted name. Keep this wrong proposal visible until a separately
// evaluated replacement can reject it without learning a question list.
func TestWitnessKnownRoleFailure(t *testing.T) {
	sources := []Source{{"Who receives the refund Mira approves?", "Sam"}, {"Who confirms delivery?", "Pat"}}
	evidence := "Mira approves the refund for Sam. Pat confirms delivery."
	const target = "Who approves the refund?"
	if got := WitnessProbe(true, evidence, sources, target); got != "A" {
		t.Fatalf("record change in the retained finding: %s", got)
	}
	for _, p := range []probeTrial{spanTrial, bindingTrial, witnessTrial} {
		if p.probe(false, evidence, sources, target) != "inactive" || p.probe(true, evidence, nil, target) != "abstain" {
			t.Fatal(p.name)
		}
	}
}

func TestNovelQuestionSeparation(t *testing.T) {
	s, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, c := range s.All() {
		for _, v := range c.Sources {
			seen[normalize(v.Q)] = true
		}
		for _, v := range c.Targets {
			seen[normalize(v.Q)] = true
		}
	}
	for _, p := range []probeTrial{spanTrial, bindingTrial, witnessTrial} {
		for _, c := range p.load(t) {
			check := func(q string) {
				k := normalize(q)
				if k == "" || seen[k] {
					t.Errorf("repeated or empty question %s %q", c.ID, q)
				}
				seen[k] = true
			}
			for _, v := range c.Sources {
				check(v.Q)
			}
			for _, q := range c.Targets {
				check(q)
			}
		}
	}
}
