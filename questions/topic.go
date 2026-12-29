// Package questions compiles a read-only question inside a trusted topic.
// A topic owner supplies the vocabulary of ONE exhaustive distinction.
// No model, guessed facts, answer index or example questions are consulted.
// Unknown content and multiple matches withhold the entire request.
package questions

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"
)

// Concept names one possible value of the deciding fact. Its aliases
// must have the same meaning in this topic, even when used on their own.
type Concept struct {
	Name    string   `json:"name"`
	Aliases []string `json:"aliases"`
}

// Definition is trusted configuration, never extracted from a user request.
// Terms are single words which carry NO distinction within this topic.
// The application chooses the authorized topic before parsing. Do not use
// this contract for commands, multiple intents or relations between actors.
type Definition struct {
	Topic    string    `json:"topic"`
	Terms    []string  `json:"terms"`
	Concepts []Concept `json:"concepts"`
}

// Topic is an immutable, versioned vocabulary. Its zero value cannot match.
type Topic struct {
	name, revision string
	terms          map[string]bool
	meanings       map[string]string
	longest        int
}

// This limited English request vocabulary is part of the policy revision.
// Scope is ONE read-only lookup. Temporal, negative, quantitative, alternative,
// exception and output restrictions must never disappear as filler.
const requestWords = `a an the my our your this that these those it its me i we you us
please kindly thanks thank hi hello hey could would can will may should must
what which how is am are be was do does did have has need needs want
get give show tell share provide find pull see read return retrieve bring
looking like know help remind
for of in on at to as from with about regarding during by into here there
im id whats thats were wed
instructions instruction directions direction guidance guide guides procedure procedures
steps step process details detail information info note notes text wording passage
applies apply relevant appropriate correct right applicable use using follow
supposed expected required responsible mine role case situation happen happens`

var request = func() map[string]bool {
	m := map[string]bool{}
	for _, s := range strings.Fields(requestWords) {
		m[s] = true
	}
	return m
}()

func word(s string) bool {
	if len(s) == 0 || len(s) > 48 {
		return false
	}
	for _, c := range []byte(s) {
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}

func phrase(s string) bool {
	if len(s) > 160 {
		return false
	}
	parts := strings.Split(s, " ")
	if len(parts) > 12 {
		return false
	}
	for _, p := range parts {
		if !word(p) {
			return false
		}
	}
	return true
}

// Compile checks structural validity and exact phrase collisions. Only the
// domain owner can attest that aliases are equivalent and neutral terms
// can be discarded. A revision binds all of that reviewed configuration.
func Compile(d Definition) (*Topic, error) {
	invalid := errors.New("invalid read-only question vocabulary")
	if !phrase(d.Topic) || len(d.Terms) > 128 || len(d.Concepts) < 2 || len(d.Concepts) > 64 {
		return nil, invalid
	}
	t := &Topic{name: d.Topic, terms: map[string]bool{}, meanings: map[string]string{}}
	for _, s := range d.Terms {
		if !word(s) || t.terms[s] || strings.ContainsAny(s, "0123456789") || slices.Contains(strings.Fields("no not nor either or and without except unless instead only before after other never neither exclude ignore change all both any"), s) {
			return nil, invalid
		}
		t.terms[s] = true
	}
	d.Terms = slices.Sorted(slices.Values(d.Terms))
	d.Concepts = slices.Clone(d.Concepts)
	for i, c := range d.Concepts {
		if len(c.Aliases) > 32 {
			return nil, invalid
		}
		d.Concepts[i].Aliases = slices.Sorted(slices.Values(c.Aliases))
		for _, v := range append([]string{c.Name}, c.Aliases...) {
			if !phrase(v) || t.meanings[v] != "" || t.terms[v] || request[v] {
				return nil, invalid
			}
			t.meanings[v] = c.Name
			t.longest = max(t.longest, strings.Count(v, " ")+1)
		}
	}
	slices.SortFunc(d.Concepts, func(a, b Concept) int { return strings.Compare(a.Name, b.Name) })
	b, err := json.Marshal(d)
	if err != nil || len(b) > 32768 {
		return nil, invalid
	}
	t.revision = fmt.Sprintf("%x", sha256.Sum256([]byte("question-key-v3\x00"+requestWords+"\x00"+string(b))))
	return t, nil
}

// Revision identifies this snapshot. The caller must bind it and the
// approved evidence to request identity, in addition to preserving scope.
func (t *Topic) Revision() string {
	if t == nil {
		return ""
	}
	return t.revision
}

// Decision contains a canonical question only for a unique match. A caller
// must withhold text on any other status. No decision authorizes an action.
type Decision struct {
	Status   string `json:"status"`
	Question string `json:"question,omitempty"`
}

// Separate the question being asked from the subject being mentioned.
// A record can supply approved information about a role, for example, but
// cannot identify its holder, establish a fact, or grant permission. Reject
// those question forms even if a publisher marked their words as neutral.
func lookup(words []string) bool {
	for _, w := range words {
		switch w {
		case "who", "whom", "whose", "whos", "where", "wheres", "when", "why", "whether":
			return false
		}
	}
	for len(words) > 0 {
		switch words[0] {
		case "hi", "hello", "hey", "please", "kindly", "thanks":
			words = words[1:]
		case "is", "am", "are", "was", "were", "has", "have", "do", "did", "does", "must", "should", "will":
			return false
		case "can", "could", "would", "may":
			if len(words) < 3 {
				return false
			}
			v := words[2:]
			if v[0] == "please" || v[0] == "kindly" {
				v = v[1:]
			}
			if len(v) == 0 {
				return false
			}
			switch words[1] {
			case "i", "we":
				return slices.Contains([]string{"get", "have", "see", "read", "find", "retrieve", "know"}, v[0])
			case "you":
				return slices.Contains([]string{"give", "show", "tell", "share", "provide", "find", "pull", "read", "return", "retrieve", "bring", "remind", "help"}, v[0])
			}
			return false
		default:
			// A noun phrase or context followed by a lookup is permitted.
			// Normalize must still account for every word.
			return true
		}
	}
	return false
}

// A request addressed to a third party can change a lookup into an
// action. Reject it before removing any neutral vocabulary. Verbs like
// "send" are never treated as lookup syntax, even in a custom vocabulary.
func outbound(words []string) bool {
	for i, w := range words {
		switch w {
		case "send", "forward", "email", "mail", "notify", "post", "publish", "message", "text":
			// Message and text can also be nouns inside a topic.
			if w != "message" && w != "text" {
				return true
			}
			if i == 0 || words[i-1] == "you" || words[i-1] == "please" {
				return true
			}
		case "give", "tell", "bring", "remind":
			if i+1 == len(words) || (words[i+1] != "me" && words[i+1] != "us") {
				return true
			}
		case "return":
			// In a noun phrase such as "the return policy", return is
			// part of the subject. A leading verb can request a transfer.
			if i > 0 && (words[i-1] == "the" || words[i-1] == "which" || words[i-1] == "my") {
				continue
			}
		case "share", "show", "provide", "read":
		default:
			continue
		}
		for j := i + 1; j < len(words); j++ {
			if words[j] != "to" && words[j] != "with" {
				continue
			}
			if j+1 < len(words) && (words[j+1] == "me" || words[j+1] == "us") {
				continue
			}
			// "the way to the office" describes a destination.
			if words[j] == "to" && (words[j-1] == "directions" || words[j-1] == "way" || words[j-1] == "route") {
				continue
			}
			return true
		}
	}
	return false
}

// Normalize parses one English lookup in the already authorized topic.
// All content must be accounted for. No edit distance or nearest match.
// Multiple occurrences, even of one concept, are deliberately conservative.
func (t *Topic) Normalize(input string) Decision {
	reject := Decision{Status: "unsupported"}
	if t == nil || t.revision == "" || len(input) > 2048 || !utf8.ValidString(input) {
		return reject
	}
	s := strings.ReplaceAll(input, "’", "'")
	for i, r := range s {
		// A sign, decimal point or numerical range can change the fact.
		if i+1 < len(s) && s[i+1] >= '0' && s[i+1] <= '9' && strings.ContainsRune("-.,", r) {
			return reject
		}
		if r > 127 || !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune(" \t'-,.?!", r)) {
			return reject
		}
	}
	s = strings.ToLower(s)
	var words []string
	for _, field := range strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(" \t-,.?!", r) }) {
		switch field {
		case "we're":
			words = append(words, "we", "are")
			if len(words) > 96 {
				return reject
			}
			continue
		case "i'm", "i'd", "what's", "where's", "that's", "we'd":
			field = strings.ReplaceAll(field, "'", "")
		default:
			field = strings.TrimSuffix(field, "'s")
		}
		if !word(field) || len(words) >= 96 {
			return reject
		}
		words = append(words, field)
	}
	if !lookup(words) || outbound(words) {
		return reject
	}
	var value string
	start, end := -1, -1
	// Check every alignment, including overlaps. A shorter alias nested
	// within a longer one is harmless only if both have the same meaning.
	for i := range words {
		for j := i + 1; j <= min(len(words), i+t.longest); j++ {
			v := t.meanings[strings.Join(words[i:j], " ")]
			if v == "" {
				continue
			}
			if value != "" && (v != value || i >= end || i > start && j > end) {
				return Decision{Status: "conflict"}
			}
			if start < 0 {
				start = i
			}
			end = max(end, j)
			value = v
		}
	}
	for i, w := range words {
		if i >= start && i < end {
			continue
		}
		if !request[w] && !t.terms[w] {
			return reject
		}
	}
	if value == "" {
		return Decision{Status: "clarify"}
	}
	return Decision{Status: "matched", Question: "Return the " + t.name + " for " + value + "."}
}
