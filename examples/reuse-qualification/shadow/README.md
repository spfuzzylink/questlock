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

## Evidence-backed comparisons

Replay the [separate local observations](../../../docs/benchmarks/reuse-qualification/shadow/README.md)
without a provider. Append `--json` for complete retrieval decisions. The
second pass adds MiniLM features. Both analyses use the same consumed audit.
They are descriptive, with no new risk certification.

```sh
go run ./examples/reuse-qualification/shadow/cmd --trace docs/benchmarks/reuse-qualification/shadow
```

The trace stores two index measurements followed by four query measurements
per organization. Cosines are scalar similarities between synthetic inputs.
Trials follow profile, case, then zero-based target order. Grades are keyed by
target **and** fresh output hash. Each worker runs the real fresh and exact
requests through the same isolated broker. Identity, admission, claims,
reservations, settlement, expiry and exact lookup remain with the existing
runner. Synthetic source records and target state are experimental inputs,
never installed as trusted answers. This evaluates read-only decisions under
supplied authorization and freshness. It cannot validate a production identity
provider, a live evidence change or an external action.

The compact joint prompt returns one code. A and B propose the corresponding
source unchanged. M calls for a clarification and R withholds the answer.
F and malformed responses (shown as ?) defer to the measured fresh path.
Separate factorized observations call the real verifier on pinned synthetic
source references in a fifth isolated scope. Only the current inputs go
through a check. The fresh comparison receives the same evidence and no
candidate answer. Agent review is applied offline.

### Optional local collection

The following command incurs real local work. Use **only** after authorizing
the entire [protocol](protocol.md) for a new, independent run on a supported
host with both pinned models. Do not rerun pending or uncertain work. Do
not run this as part of tests. The example requires an unused absolute
directory in a private parent. It refuses an existing path.

```sh
go run ./examples/reuse-qualification --shadow-live "$HOME/questlock-shadow-study"
```

Native pressure admission precedes generation and embedding. There is no
hosted provider. Each of four separate scopes caps Qwen input/output at
100,000/6,400. The last control scope reserves at most 124,288/7,168.
The index plan permits exactly 320 individual MiniLM calls with truncation
off. Qwen temperature is zero with thinking off, up to 8,192 input and
192 fresh or 16 verdict output tokens. Factorized checks share 16,384/512.
Collection stops on failure and never clears outstanding work. Check the
exit code and inspect any errors before interpreting the redacted trace.

Keep the raw private journal, fresh text and databases private. Preserve
them even on a stop. Independently review distinct outputs before analyzing
decisions. For each target and output hash, record two blind grades and a
final judgment in grades.json, with reasons for failures and disagreements.
An unchanged hash for a different target still needs separate review.
Only publish redacted evidence after review. An ungraded trace cannot
establish quality or savings.
