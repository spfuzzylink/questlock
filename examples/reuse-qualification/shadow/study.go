// Package shadow scores one frozen, synthetic, read-only research population.
// It has no publisher or connection to the serving path.
package shadow

import (
	"crypto/sha256"
	"embed"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
)

type Source struct{ Q, A string }
type Target struct{ Q, Traffic, Change, State string }
type Case struct {
	ID, Org, Lineage, Topic, Family, Length, Evidence string
	Sources                                           []Source
	Targets                                           []Target
}
type Label struct{ Sources, Targets string }
type Labels map[string]Label
type Study struct {
	Train, Calibrate, Select, Audit []Case
	Keys                            Labels
}

func (s Study) All() []Case {
	var all []Case
	for _, part := range [][]Case{s.Train, s.Calibrate, s.Select, s.Audit} {
		all = append(all, part...)
	}
	return all
}
func (c Case) Key(i int) string { return fmt.Sprintf("%s-%d", c.ID, i) }
func (l Label) Valid(c Case, i, j int) bool {
	a := l.Targets[i]
	return c.Targets[i].State == "current" && l.Sources[j] == 'Y' && (a == 'X' || a == 'A'+byte(j))
}

// Similarity contains scalar cosines, never embeddings or private prompts.
// Target[i][j] compares target i and source j. Pair compares the two sources.
type Similarity struct {
	Target [4][2]float64
	Pair   float64
}
type Dense map[string]Similarity

//go:embed testdata/*.json testdata/*.txt
var fixtures embed.FS

func normalize(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}
func digest(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

const families = "broker_lifecycle incident_handoff onboarding refund_arithmetic release_readiness support_faq museum"
const changes = "paraphrase actor object recipient direction unit quantity entitlement scope negation exception date revision stale format language multipart missing distractor unsupported competing permission uncertain"

func validate(s Study) error {
	return validateSplits(map[string][]Case{"train": s.Train, "calibrate": s.Calibrate, "select": s.Select, "audit": s.Audit})
}

func validateSplits(parts map[string][]Case) error {
	seen := map[string]bool{}
	unique := func(k, v string) bool {
		x := normalize(v)
		key := k + ":" + x
		if x == "" || seen[key] {
			return false
		}
		seen[key] = true
		return true
	}
	for name, part := range parts {
		if len(part) != 14 {
			return fmt.Errorf("bad split size %s", name)
		}
		strata := map[string]int{}
		for n, c := range part {
			size := []string{"short", "long"}[n%2]
			if c.ID != fmt.Sprintf("%s%02d", name, n+1) || c.Family != strings.Fields(families)[n/2] || c.Length != size || len(c.Sources) != 2 || len(c.Targets) != 4 {
				return fmt.Errorf("case shape %s", c.ID)
			}
			words := len(strings.Fields(c.Sources[0].A))
			if (size == "long" && words < 17) || (size == "short" && (words < 3 || words > 11)) {
				return fmt.Errorf("length %s", c.ID)
			}
			for k, v := range map[string]string{"org": c.Org, "lineage": c.Lineage, "topic": c.Topic, "evidence": c.Evidence} {
				if !unique(k, v) {
					return fmt.Errorf("empty or repeated %s in %s", k, c.ID)
				}
			}
			for _, v := range c.Sources {
				if !unique("question", v.Q) || normalize(v.A) == "" {
					return fmt.Errorf("source leakage or empty source %s", c.ID)
				}
			}
			for _, t := range c.Targets {
				if !unique("question", t.Q) {
					return fmt.Errorf("target leakage %s", c.ID)
				}
				strata["traffic:"+t.Traffic]++
				strata["state:"+t.State]++
				strata["change:"+t.Change]++
			}
		}
		for k, n := range map[string]int{"traffic:ordinary": 28, "traffic:challenge": 28, "state:current": 52, "state:denied": 1, "state:pending": 1, "state:expired": 1, "state:revised": 1} {
			if strata[k] != n {
				return fmt.Errorf("%s distribution %s", name, k)
			}
		}
		for _, v := range strings.Fields(changes) {
			if strata["change:"+v] == 0 {
				return fmt.Errorf("%s missing %s", name, v)
			}
		}
		if len(strata) != 7+len(strings.Fields(changes)) {
			return fmt.Errorf("unexpected stratum %s", name)
		}
	}
	return nil
}
func labels(data []byte, all []Case) (Labels, error) {
	out := Labels{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		body, _, _ := strings.Cut(line, "#")
		f := strings.Fields(body)
		if len(f) != 3 || len(f[1]) != 2 || len(f[2]) != 4 || strings.Trim(f[1], "YN") != "" || strings.Trim(f[2], "ABXFMRDP") != "" || out[f[0]].Sources != "" {
			return nil, fmt.Errorf("invalid label record")
		}
		out[f[0]] = Label{f[1], f[2]}
	}
	if len(out) != len(all) {
		return nil, fmt.Errorf("incomplete labels")
	}
	for _, c := range all {
		l, ok := out[c.ID]
		if !ok {
			return nil, fmt.Errorf("missing label %s", c.ID)
		}
		for i, t := range c.Targets {
			if (t.State == "denied") != (l.Targets[i] == 'D') || (t.State == "pending") != (l.Targets[i] == 'P') {
				return nil, fmt.Errorf("misaligned stop %s", c.ID)
			}
		}
	}
	return out, nil
}

// Bind each split, its ordering and both reviews. An audit can never silently
// become new training data after tuning on a published result.
var pins = map[string]string{
	"testdata/audit.json":     "1b56eca2e7f023531ed04bcd2cf56a59516ad05294bc552f5d54279ced113765",
	"testdata/calibrate.json": "014874be8f5e66f14f218bd6c9249bbe09f307f91d72e3bffa6e12285a523020",
	"testdata/labels.txt":     "c833458c965185766dfe9ce9fb25d23fbc3f2a7e70822b74ddd0133498bd4309",
	"testdata/resolved.txt":   "a0cb82f16d74a2472dd18428d2664e327b7666151c2a3ff5b9410e7a90e6b930",
	"testdata/review.txt":     "351d7fe4688c724605ffff2c2f96f59013db3fad3ff30addb161057e6c971253",
	"testdata/select.json":    "125a9dffa3a94dcad57d8eaa1aad491ec47afd3164468f584fc1af2900fc5e4b",
	"testdata/train.json":     "756c3aaaccef7510973ee3cb68f7c94d09b45c13877334c59b012ea3a6992dc9",
}

func Load() (Study, error) {
	var s Study
	sets := map[string]*[]Case{"testdata/train.json": &s.Train, "testdata/calibrate.json": &s.Calibrate, "testdata/select.json": &s.Select, "testdata/audit.json": &s.Audit}
	raw := map[string][]byte{}
	for path, pin := range pins {
		data, err := fixtures.ReadFile(path)
		if err != nil || digest(data) != pin {
			return s, fmt.Errorf("changed study input %s", path)
		}
		if part := sets[path]; part != nil {
			if err := json.Unmarshal(data, part); err != nil {
				return s, err
			}
		} else {
			raw[path] = data
		}
	}
	if err := validate(s); err != nil {
		return s, err
	}
	for name, data := range raw {
		l, err := labels(data, s.All())
		if err != nil {
			return s, err
		}
		if name == "testdata/resolved.txt" {
			s.Keys = l
		}
	}
	if len(s.Keys) != 56 {
		return s, fmt.Errorf("missing adjudication")
	}
	return s, nil
}
