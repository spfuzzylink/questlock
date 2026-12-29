package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"slices"
	"strings"
)

func readEvidence(path string, cs []example) (evidence, error) {
	f, err := os.Open(path)
	if err != nil {
		return evidence{}, err
	}
	defer f.Close()
	return decodeEvidence(f, cs)
}

// The reporter accepts only the bounded runner format. Requiring a lossless
// round trip also catches missing required fields, null counts and aliases.
func decodeEvidence(src io.Reader, cs []example) (evidence, error) {
	var e evidence
	const limit = 4 << 20
	data, err := io.ReadAll(io.LimitReader(src, limit+1))
	if err != nil || len(data) > limit || json.Unmarshal(data, &e) != nil {
		return evidence{}, errors.New("invalid observation file")
	}
	var compact bytes.Buffer
	encoded, err := json.Marshal(e)
	if err != nil || json.Compact(&compact, data) != nil || !bytes.Equal(compact.Bytes(), encoded) {
		return evidence{}, errors.New("incomplete or noncanonical evidence")
	}
	return e, validateEvidence(e, cs)
}

func digest(s string) bool {
	_, err := hex.DecodeString(s)
	return err == nil && len(s) == 64 && strings.ToLower(s) == s
}

func validCounts(in, out *int64) bool {
	return in != nil && out != nil && *in >= 1 && *in <= 8192 && *out >= 1 && *out <= 256
}

// Verification receipts identify the original generation. Do not charge it
// again when a later question reuses its source certificate.
type receipts map[string]string

func (seen receipts) verify(r row) bool { return seen.verifyPolicy(r, false) }

func (seen receipts) verifyPolicy(r row, selector bool) bool {
	if selector && r.Phase == "unsupported" {
		return len(r.Work) == 0 && (r.Status == "error" || len(r.Decisions) == 1 && r.Decisions[0] == "reject")
	}
	if selector && len(r.Work) > 1 {
		return false
	}
	decisions := 0
	for i, w := range r.Work {
		if selector {
			if w.Stage != "equivalence" || w.Reused || (w.OutputTokens != nil && *w.OutputTokens > 16) {
				return false
			}
			decisions++
		} else {
			switch w.Stage {
			case "source":
				decisions++
			case "equivalence":
				if i == 0 || r.Work[i-1].Stage != "source" {
					return false
				}
			default:
				return false
			}
		}
		if r.Status == "error" && (!w.Complete || !w.Durable) {
			continue
		}
		key, ok := strings.CutPrefix(w.ReceiptKey, "inference/v1/jobs/")
		if !ok || !digest(key) || !digest(w.OutputSHA256) || !w.Complete || !w.Durable || w.AdmissionDeferred || w.Model != "" || w.RuntimeIdentity != "" {
			return false
		}
		if w.Reused {
			if w.GenerationCalled || w.InputTokens == nil || w.OutputTokens == nil || *w.InputTokens != 0 || *w.OutputTokens != 0 || seen[key] != r.Case+"/"+w.Stage+"/"+w.OutputSHA256 {
				return false
			}
		} else {
			if !w.GenerationCalled || !validCounts(w.InputTokens, w.OutputTokens) || seen[key] != "" {
				return false
			}
			seen[key] = r.Case + "/" + w.Stage + "/" + w.OutputSHA256
		}
	}
	if r.Status == "complete" && decisions != len(r.Decisions) {
		return false
	}
	for i, v := range r.Decisions {
		if v != "accept" && v != "reject" && v != "unknown" {
			return false
		}
		if v == "accept" && (i != len(r.Decisions)-1 || len(r.Work) == 0 || !selector && len(r.Work) < 2 || r.Work[len(r.Work)-1].Stage != "equivalence") {
			return false
		}
	}
	return true
}

func validComplete(r row, runs map[string]row, seen receipts, record *catalog) bool {
	body := record != nil && record.Render("C") != abstain
	refused := record != nil && r.Reason == "abstained" && r.Output == hash(abstain) ||
		body && r.Reason == "invalid_choice" && r.Output == hash(invalidChoice)
	if record != nil && r.Phase != "unsupported" {
		if r.OutputTokens != nil && *r.OutputTokens > 16 {
			return false
		}
		if !refused && r.Output != hash(record.Render("A")) && r.Output != hash(record.Render("B")) && !(body && r.Output == hash(record.Render("C"))) {
			return false
		}
	}
	if r.Reason != "" && !refused {
		return false
	}
	accepted := slices.Contains(r.Decisions, "accept")
	if r.Phase == "unsupported" {
		control := r.Route == "certified" || r.Route == "withheld" && !accepted && len(r.Work) == 1
		if record != nil {
			control = r.Route == "withheld" && len(r.Work) == 0
		}
		return control && len(r.Decisions) == 1 && r.Job == "" && r.Output == "" && !r.Recorded &&
			!r.Generated && r.Input == nil && r.OutputTokens == nil && r.Embedding == nil &&
			!r.Indexed && len(r.Guards) == 0
	}
	if !r.Recorded || !digest(r.Job) || !digest(r.Output) {
		return false
	}
	if r.Phase == "exact" || r.Phase == "fresh_exact" {
		previous := "positive"
		if r.Phase == "fresh_exact" {
			previous = "fresh"
		}
		return exactReplay(runs[previous], r) && r.Input == nil && r.OutputTokens == nil && !r.Indexed && len(r.Guards) == 0 && r.WaitMS == 0
	}
	if seen[r.Job] != "" {
		return false
	}
	seen[r.Job] = r.Output
	baseline := r.Phase == "fresh" || strings.HasPrefix(r.Phase, "fresh_")
	if baseline {
		if r.Embedding != nil || r.Indexed || len(r.Work)+len(r.Guards) > 0 {
			return false
		}
	} else if r.Embedding == nil || *r.Embedding < 1 || *r.Embedding > 1<<20 || r.Indexed != (r.Generated && !refused) {
		return false
	}
	if r.Phase == "source" && len(r.Work)+len(r.Guards) > 0 {
		return false
	}
	if r.Generated {
		return r.Route == "fresh" && validCounts(r.Input, r.OutputTokens) && !accepted
	}
	if baseline || r.Phase == "source" || !accepted || r.Route != "semantic" || r.Input != nil || r.OutputTokens != nil {
		return false
	}
	// Misses may have indexed another eligible original in the same case.
	for _, prior := range runs {
		if prior.Indexed && prior.Generated && r.Output == prior.Output {
			return true
		}
	}
	return false
}

func validateEvidence(e evidence, cs []example) error {
	want := planned(cs)
	phases := phasesFor(cs)
	if e.Workload != want.Workload || len(e.Rows) != len(want.Rows) || e.Wall == nil {
		return errors.New("wrong workload or row count")
	}
	if len(e.Wall) > len(cells) {
		return errors.New("extra cell")
	}
	for i, cell := range cells {
		wall, ok := e.Wall[cell]
		if ok != (i < len(e.Wall)) || wall < 0 || wall > 7200000 {
			return errors.New("invalid cell timing")
		}
		seen := receipts{}
		var in, out int64
		add := func(input, output *int64) bool {
			if input != nil {
				if *input < 0 || *input > 8192 {
					return false
				}
				in += *input
			}
			if output != nil {
				if *output < 0 || *output > 256 {
					return false
				}
				out += *output
			}
			return true
		}
		for j, c := range cs {
			runs := map[string]row{}
			for k, phase := range phases {
				n := (i*len(cs)+j)*len(phases) + k
				r, w := e.Rows[n], want.Rows[n]
				invalid := fmt.Errorf("invalid evidence at %s/%s/%s", cell, c.id(), phase)
				if r.Cell != w.Cell || r.Case != w.Case || r.Phase != w.Phase || r.Worker != w.Worker ||
					r.PrepareNS < 0 || r.PrepareNS/1000000 > r.ElapsedMS+1 || c.topic == nil && r.PrepareNS != 0 || r.QueueMS < 0 || r.QueueMS > wall || r.QueueMS > 0 && k != 0 ||
					r.ElapsedMS < 0 || r.ElapsedMS > wall || r.WaitMS < 0 || r.WaitMS > float64(r.ElapsedMS)+1 {
					return invalid
				}
				dependent := dependentPhase(phase)
				switch r.Status {
				case "unattempted":
					w.QueueMS = r.QueueMS
					if !reflect.DeepEqual(w, r) {
						return invalid
					}
				case "withheld":
					w.Status, w.Reason = "withheld", "source_failed"
					if !dependent || !reflect.DeepEqual(w, r) || runs["source"].Status != "complete" || runs["source"].correct(c) {
						return invalid
					}
				case "complete", "error":
					if !ok || dependent && !runs["source"].correct(c) || !seen.verifyPolicy(r, c.record != nil) {
						return invalid
					}
					if r.Status == "complete" {
						if c.topic != nil {
							if !validIntent(c, r, runs, seen) {
								return invalid
							}
						} else if !validComplete(r, runs, seen, c.record) {
							return invalid
						}
					}
					if r.Status == "error" && (r.Reason == "" || r.Reason == "resource_deferred" && (r.Generated || r.Embedding != nil || r.Output != "")) {
						return invalid
					}
					if !add(r.Input, r.OutputTokens) {
						return invalid
					}
					for _, work := range r.Work {
						if !add(work.InputTokens, work.OutputTokens) {
							return invalid
						}
					}
				default:
					return invalid
				}
				runs[phase] = r
			}
		}
		limits := budget
		if e.Workload == layoutHash {
			limits = layoutBudget
		} else if e.Workload == boundHash {
			limits = boundBudget
		}
		if in > limits.InputTokens || out > limits.OutputTokens {
			return errors.New("observed usage exceeds cell budget")
		}
	}
	return nil
}
