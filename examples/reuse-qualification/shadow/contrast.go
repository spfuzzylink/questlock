package shadow

import (
	"encoding/json"
	"fmt"
)

// ContrastCases loads just the unseen questions, without assessments or decisions.
func ContrastCases() ([]Case, error) {
	return period("proof", "b5c5d8d5d524cd491d20726f3a405ec9366dc1b3e90c1312bfbe85d77e67ec12")
}

func RidgeCases() ([]Case, error) {
	return period("ridge", "9da91b17974061a642de01219b55042ae11e42ddd433de994394f48fe49a1196")
}

func GuardCases() ([]Case, error) {
	return period("guard", "efc43c27f3dc185362773ee7862fc7d4108a77fba51756f3202d53001c1cfc56")
}

func period(name, pin string) ([]Case, error) {
	data, err := fixtures.ReadFile("testdata/" + name + ".json")
	if err != nil {
		return nil, err
	}
	var cases []Case
	if digest(data) != pin {
		return nil, fmt.Errorf("changed prospective workload")
	}
	if err = json.Unmarshal(data, &cases); err != nil {
		return nil, err
	}
	dev, err := ContrastDevelopment()
	if err != nil {
		return nil, err
	}
	parts := map[string][]Case{"train": dev[:14], "calibrate": dev[14:28], "select": dev[28:42], "audit": dev[42:56], name: cases}
	if name != "proof" {
		prior, err := ContrastCases()
		if err != nil {
			return nil, err
		}
		parts["proof"] = prior
	}
	if name == "guard" {
		prior, err := RidgeCases()
		if err != nil {
			return nil, err
		}
		parts["ridge"] = prior
	}
	if err := validateSplits(parts); err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, c := range dev[56:] {
		seen[normalize(c.Evidence)] = true
		for _, s := range c.Sources {
			seen[normalize(s.Q)] = true
		}
		for _, t := range c.Targets {
			seen[normalize(t.Q)] = true
		}
	}
	for _, c := range cases {
		if seen[normalize(c.Evidence)] {
			return nil, fmt.Errorf("repeated evidence %s", c.ID)
		}
		for _, s := range c.Sources {
			if seen[normalize(s.Q)] {
				return nil, fmt.Errorf("repeated source question %s", c.ID)
			}
		}
		ordinary := 0
		for _, t := range c.Targets {
			if seen[normalize(t.Q)] {
				return nil, fmt.Errorf("repeated target %s", c.ID)
			}
			if t.Traffic == "ordinary" {
				ordinary++
			}
		}
		if ordinary != 2 {
			return nil, fmt.Errorf("traffic imbalance %s", c.ID)
		}
	}
	return cases, nil
}

// ContrastDevelopment returns prior, already-consumed examples without labels.
func ContrastDevelopment() ([]Case, error) {
	var cases []Case
	for _, name := range []string{"train", "calibrate", "select", "audit"} {
		path := "testdata/" + name + ".json"
		data, err := fixtures.ReadFile(path)
		var part []Case
		if err != nil || digest(data) != pins[path] || json.Unmarshal(data, &part) != nil || len(part) != 14 {
			return nil, fmt.Errorf("invalid prior cases %s", name)
		}
		cases = append(cases, part...)
	}
	for _, name := range []string{"novel", "hold", "final"} {
		data, err := fixtures.ReadFile("testdata/" + name + ".json")
		if err != nil {
			return nil, err
		}
		var rows []struct {
			ID, Evidence string
			Sources      []Source
			Targets      []string
		}
		if err = json.Unmarshal(data, &rows); err != nil {
			return nil, err
		}
		for _, v := range rows {
			c := Case{ID: v.ID, Evidence: v.Evidence, Sources: v.Sources}
			for _, q := range v.Targets {
				c.Targets = append(c.Targets, Target{Q: q, State: "current"})
			}
			cases = append(cases, c)
		}
	}
	if len(cases) != 102 {
		return nil, fmt.Errorf("invalid development plan")
	}
	return cases, nil
}
