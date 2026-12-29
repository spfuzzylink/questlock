// Package replies selects approved wording from trusted business facts.
// It does not interpret customer messages or authorize access. The caller
// must authenticate the reader and supply the current catalog and facts.
package replies

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Fact contains identifiers supplied by the application, such as
// delivery=expired. Never derive an authoritative fact from a model guess.
type Fact struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Rule requires an exact match on every fact. Text is returned unmodified.
type Rule struct {
	ID   string `json:"id"`
	When []Fact `json:"when"`
	Text string `json:"text"`
}

// Status distinguishes a request for more information from a rejected reply.
type Status string

const (
	Ready       Status = "ready"
	Clarify     Status = "clarify"
	Unsupported Status = "unsupported"
	Conflict    Status = "conflict"
	Invalid     Status = "invalid"
	Mismatch    Status = "mismatch"
)

// Decision exposes text and an ID only for Ready. Missing contains field
// names only. A revision identifies a snapshot, never a permission to serve it.
type Decision struct {
	Status   Status   `json:"status"`
	ID       string   `json:"id,omitempty"`
	Text     string   `json:"text,omitempty"`
	Revision string   `json:"revision,omitempty"`
	Missing  []string `json:"missing,omitempty"`
}

// Catalog is an immutable, concurrent-safe snapshot. Construct a new one
// when policy changes and resolve against the current snapshot on every use.
type Catalog struct {
	scope, revision string
	rules           []Rule
}

func label(s string) bool {
	if len(s) == 0 || len(s) > 64 {
		return false
	}
	for i, b := range []byte(s) {
		if (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') || i > 0 && (b == '-' || b == '_' || b == '.') {
			continue
		}
		return false
	}
	return true
}

// New compiles 1..1024 rules over the same 1..16 keys. All identifiers use
// lower-case ASCII letters, digits, dots, underscores or hyphens, starting
// with a letter or digit. Scopes can join labels with slashes. Each label
// is at most 64 bytes. Text is bounded to 16 KiB per reply and 1 MiB total.
func New(scope string, rules []Rule) (*Catalog, error) {
	invalid := errors.New("invalid approved reply catalog")
	if len(scope) > 256 || len(rules) < 1 || len(rules) > 1024 {
		return nil, invalid
	}
	for _, part := range strings.Split(scope, "/") {
		if !label(part) {
			return nil, invalid
		}
	}
	c := &Catalog{scope: scope, rules: slices.Clone(rules)}
	ids, combos := map[string]bool{}, map[string]bool{}
	size := 0
	for i, r := range c.rules {
		size += len(r.Text)
		if !label(r.ID) || ids[r.ID] || len(r.When) < 1 || len(r.When) > 16 || len(r.Text) > 16384 || size > 1<<20 ||
			strings.TrimSpace(r.Text) == "" || !utf8.ValidString(r.Text) || strings.ContainsRune(r.Text, 0) {
			return nil, invalid
		}
		ids[r.ID] = true
		facts := slices.Clone(r.When)
		slices.SortFunc(facts, func(a, b Fact) int { return strings.Compare(a.Key, b.Key) })
		schema := c.rules[0].When
		if len(facts) != len(schema) {
			return nil, invalid
		}
		for j, f := range facts {
			if !label(f.Key) || !label(f.Value) || j > 0 && f.Key == facts[j-1].Key || i > 0 && f.Key != schema[j].Key {
				return nil, invalid
			}
		}
		data, _ := json.Marshal(facts)
		if combos[string(data)] {
			return nil, errors.New("duplicate reply conditions")
		}
		combos[string(data)] = true
		c.rules[i].When = facts
	}
	slices.SortFunc(c.rules, func(a, b Rule) int { return strings.Compare(a.ID, b.ID) })
	data, _ := json.Marshal(c.rules)
	c.revision = fmt.Sprintf("%x", sha256.Sum256([]byte("approved-replies-v1\x00"+scope+"\x00"+string(data))))
	return c, nil
}

// Revision changes when any condition, ID, scope or byte of approved text
// changes. Rule and fact order do not affect it.
func (c *Catalog) Revision() string {
	if c == nil {
		return ""
	}
	return c.revision
}

// Resolve chooses only a complete, exact combination. Even if a partial
// match happens to leave one rule, it cannot supply a missing fact.
func (c *Catalog) Resolve(scope string, facts []Fact) Decision {
	if c == nil || c.revision == "" || c.scope != scope || len(facts) > 16 {
		return Decision{Status: Invalid}
	}
	d := Decision{Revision: c.revision, Status: Unsupported}
	values := make(map[string]string, len(facts))
	for _, f := range facts {
		if !label(f.Key) || !label(f.Value) {
			return Decision{Status: Invalid}
		}
		if _, ok := values[f.Key]; ok {
			d.Status = Conflict
			return d
		}
		values[f.Key] = f.Value
	}
	for _, r := range c.rules {
		matched := 0
		for _, f := range r.When {
			if values[f.Key] == f.Value {
				matched++
			}
		}
		if matched != len(values) {
			continue
		} // unknown key or conflicting value
		if matched != len(r.When) {
			d.Status = Clarify
			for _, f := range r.When {
				if _, ok := values[f.Key]; !ok {
					d.Missing = append(d.Missing, f.Key)
				}
			}
			return d
		}
		d.Status, d.ID, d.Text = Ready, r.ID, r.Text
		return d
	}
	return d
}

// Verify checks a draft or previously selected passage against the current
// facts. A valid passage for a different case is still rejected.
func (c *Catalog) Verify(scope string, facts []Fact, candidate string) Decision {
	d := c.Resolve(scope, facts)
	if d.Status == Ready && d.Text != candidate {
		return Decision{Status: Mismatch, Revision: d.Revision}
	}
	return d
}
