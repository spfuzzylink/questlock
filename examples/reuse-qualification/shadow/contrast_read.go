package shadow

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

type observation struct {
	Result                    Reads
	ColdUS, WaitUS, ElapsedUS int64
}

func readContrast(data []byte, cases []Case, n int) ([]observation, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	var out []observation
	for r := 0; r < n; r++ {
		for _, c := range cases {
			var marker struct {
				Begin  string
				Repeat int
			}
			var v observation
			if err := dec.Decode(&marker); err != nil || marker.Begin != c.ID || marker.Repeat != r {
				return nil, fmt.Errorf("missing observation %s/%d", c.ID, r)
			}
			if err := dec.Decode(&v); err != nil {
				return nil, err
			}
			if err := v.Result.check(c); err != nil {
				return nil, err
			}
			var service int64
			for _, rows := range [][][]Readout{v.Result.Sources, v.Result.Targets} {
				for _, row := range rows {
					for _, d := range row {
						service += d.US
					}
				}
			}
			if v.ColdUS < 0 || v.ColdUS > int64(30*time.Minute/time.Microsecond) || (v.ColdUS > 0) != (len(out) == 0) || v.WaitUS < 0 || v.ElapsedUS > 1800000000 || v.ElapsedUS < service || v.WaitUS > v.ElapsedUS-service {
				return nil, fmt.Errorf("invalid observation accounting %s", c.ID)
			}
			out = append(out, v)
		}
	}
	if dec.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("unexpected trailing observations")
	}
	return out, nil
}

func developmentLabels() (Labels, error) {
	s, err := Load()
	if err != nil {
		return nil, err
	}
	out := s.Keys
	for _, name := range []string{"novel", "hold", "final"} {
		data, err := fixtures.ReadFile("testdata/" + name + ".txt")
		if err != nil {
			return nil, err
		}
		for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
			f := strings.Fields(line)
			if len(f) != 7 || len(f[5]) != 2 || len(f[6]) != 4 || out[f[0]].Sources != "" {
				return nil, fmt.Errorf("invalid development labels")
			}
			out[f[0]] = Label{f[5], f[6]}
		}
	}
	return out, nil
}

// ContrastStep is a single scalar measurement. The request coordinate
// binds the read to a particular cached source or new question.
type ContrastStep struct {
	Source        bool
	Index, Column int
	Value         Readout
}

type Sequence struct {
	ID    string
	Steps []ContrastStep
	RSS   int64
}

type ReadPair func(first, second string, qa bool) (Readout, int64, error)

// ReadSequential performs only those reads required by the frozen vetoes.
// Values live for one case only. Each source value and target span is paid
// for once even when multiple comparisons need it.
func (p Policy) ReadSequential(c Case, read ReadPair) (Sequence, error) {
	seq := Sequence{ID: c.ID}
	_, err := p.sequence(c, func(source bool, i, k int, a, b string, qa bool) (Readout, error) {
		v, rss, err := read(a, b, qa)
		if err != nil {
			return Readout{}, err
		}
		if rss <= 0 {
			return Readout{}, fmt.Errorf("missing working set")
		}
		seq.RSS = max(seq.RSS, rss)
		seq.Steps = append(seq.Steps, ContrastStep{source, i, k, v})
		return v, nil
	})
	return seq, err
}

func (p Policy) sequence(c Case, read reader) ([4]ContrastDecision, error) {
	var out [4]ContrastDecision
	if len(c.Sources) != 2 || len(c.Targets) != 4 || c.ID == "" || c.Evidence == "" {
		return out, fmt.Errorf("invalid case")
	}
	type slot struct {
		source bool
		i, k   int
	}
	cache := map[slot]Readout{}
	once := func(source bool, i, k int, a, b string, qa bool) (Readout, error) {
		key := slot{source, i, k}
		if v, ok := cache[key]; ok {
			return v, nil
		}
		if strings.HasPrefix(c.ID, "guard") && len(cache) >= guardLimit {
			return Readout{}, errGuardLimit
		}
		if a == "" || b == "" {
			return Readout{}, fmt.Errorf("empty model input")
		}
		v, err := read(source, i, k, a, b, qa)
		if err != nil {
			return Readout{}, err
		}
		text := ""
		if qa {
			text = b
		}
		if !v.valid(text) {
			return Readout{}, fmt.Errorf("invalid read %s", c.ID)
		}
		cache[key] = v
		return v, nil
	}
	for i := range out {
		d, err := p(c, i, once)
		if err != nil {
			return [4]ContrastDecision{}, err
		}
		out[i] = d
	}
	return out, nil
}

// replay requires exactly the reads made by the frozen policy, in order.
// There is no implicit zero value for a missing read.
func (seq Sequence) replay(c Case, p Policy) ([4]ContrastDecision, error) {
	missing := fmt.Errorf("unmatched sequential reads %s", c.ID)
	if seq.ID != c.ID || len(seq.Steps) > 0 && seq.RSS <= 0 || len(seq.Steps) == 0 && seq.RSS != 0 {
		return [4]ContrastDecision{}, missing
	}
	n := 0
	d, err := p.sequence(c, func(source bool, i, k int, _, _ string, _ bool) (Readout, error) {
		if n >= len(seq.Steps) {
			return Readout{}, missing
		}
		step := seq.Steps[n]
		n++
		if step.Source != source || step.Index != i || step.Column != k {
			return Readout{}, missing
		}
		return step.Value, nil
	})
	if n != len(seq.Steps) {
		return [4]ContrastDecision{}, missing
	}
	return d, err
}
