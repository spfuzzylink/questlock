# Open-ended reuse in shadow mode

## What

An offline [#51](https://github.com/spfuzzylink/questlock/issues/51) experiment
tests how often a plausible candidate is actually suitable. **Do not serve
these predictions.** The scorer has no production adapter, no model endpoint
and no way to publish a candidate.

## Why

The first locked offline probe failed. Only one proposed return was correct
on threshold selection with no observed mistakes. On the different audit
population its top candidate covered 13 of 25 eligible questions, but **five
of six proposed returns were wrong**. Four of those five had no valid answer
in the pool. One chose the wrong answer despite a valid alternative. That
leaves 24 missed opportunities. A threshold with no observed errors on one
small sample cannot establish safety on a new organization.

## How

From the repository root, using Go and no model service, run

```sh
go test -race ./examples/reuse-qualification/shadow/...
go run ./examples/reuse-qualification/shadow/cmd
go run ./examples/reuse-qualification/shadow/cmd --json > /tmp/shadow-probes.json
```

[Protocol and sample sizes](protocol.md) · [Cases and reviews](testdata/)
· [Original qualification harness](../README.md)

The frozen 56 synthetic organizations contribute 112 sources and 224 targets.
Separate blind reviews agreed on 112 source labels and 221 target decisions.
The [adjudication](testdata/resolved.txt) explains the three differences.
These are agent judgments, with no human acceptance observations. Synthetic
periods, writers and stratified challenge traffic cannot substitute for a
deployment sample. This audit is now consumed. Replaying the locked pipeline
does not create new evidence.

The command uses token-set cosine retrieval. Two learned pair models compare
unigrams and adjacent pairs, with a linear score or six hidden units. A small
joint encoder learns attention over token positions and alignments among the
question, original question, answer and evidence. Training uses both candidates
including wrong alternatives. Calibrate a monotone logistic curve **after**
each one- or two-candidate choice. The JSON contains the raw and calibrated
selection grid, ranks, picks, all abstentions and per-organization, period,
family and traffic denominators. For example, join audit IDs such as audit01-0
to the zero-based target in audit.json. No label, change type, family, split or
traffic flag is a learned feature. State blocks precede scoring.

The 64 offline selection points are diagnostic. A single predeclared audit
policy per study would still need 561 independent, error-free returns **per
family and traffic cell** after adjustment. This study has only two source
organizations per family on audit. Repeated hardware measurements cannot
increase that number. The live comparison, cost analysis and deployment
qualification are separate from these offline results.
