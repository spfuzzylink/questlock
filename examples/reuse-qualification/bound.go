package main

import (
	_ "embed"
	"github.com/spfuzzylink/questlock/inference"
)

//go:embed bound-topics.json
var boundTopics []byte

//go:embed bound.json
var boundLabels []byte

const boundTopicsPin = "e8b51c71264ffaca47645bd3f78a6de9e4738101a6984de978e5d697ec57c008"
const boundQueriesPin = "988e9c65f092556af1d9454ca3827f6977c3dafcb7c5515c05c62558ad76fcae"

var boundHash = hash(boundTopicsPin + "\x00" + boundQueriesPin)
var boundBudget = inference.TokenBudget{InputTokens: 100000, OutputTokens: 6000, TotalTokens: 106000}

func boundCases() ([]example, error) {
	return labelledCases(boundTopics, boundTopicsPin, boundLabels, boundQueriesPin)
}
