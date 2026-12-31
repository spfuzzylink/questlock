# Open-ended reuse in shadow mode

## What

An offline [#51](https://github.com/spfuzzylink/questlock/issues/51) experiment
tests how often a plausible candidate is actually suitable. **Do not serve
these predictions.** The scorer has no production adapter, no model endpoint
and no way to publish a candidate.

See the [context, selection and cost experiments](screens.md) for three
additional periods and the [field study](../../../docs/reuse-field-study.md)
for the separate human evaluation workflow.

The [policy-only reading](isolation.md) identified some missing facts and
unsupported requests on a new observatory workload. It held 19 current
requests and found only one of 32 valid reuses. Both gates remain open.

The [paired reader study](pair.md) traces 24 missed opportunities.
A new model recovered five earlier misses and lost one previous success.
It proposed only one correct copy in the next period.

The [missing facts study](condition.md) compares local model instructions
and tests an evidence check on a fresh textile workshop workload. It missed
all seven required clarifications.

The [library study](clarify.md) missed every required clarification and
reversed one shipment. [Simultaneous risk tests](risk.md) and a
[stage-by-stage cost report](stages.md) show why neither a small sample
nor a single fast profile can qualify this feature.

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

## What if the checker used no model?

Three subsequent offline probes each used a new agent writer and a separate
synthetic population. Each implementation was fixed before inspecting its
own test set. Later designs could learn from earlier failures. Two separate
agent sessions labeled each set before scoring. The text keys contain the
case ID, each reviewer's source and target labels, then the resolved pair
using [the protocol alphabet](protocol.md). A third reviewer adjudicated
the only disagreement, new04's first question. Wholesale orders were the
only orders in evidence, so the resolved key allows the opening time.
The tests reject normalized question repeats across the three sets and
the original study. These new cases cover short English factual requests
with two competing sources. They do not reproduce the full frozen design.

| Probe | Cases × targets | Eligible | Proposed | Wrong | Missed |
| --- | ---: | ---: | ---: | ---: | ---: |
| [Same slot](span.go) on [novel](testdata/novel.json) | 12 × 4 | 23 | 0 | undefined | 23 |
| [Target binding](binding.go) on [hold](testdata/hold.json) | 16 × 4 | 32 | 0 | undefined | 32 |
| [Ordered terms](witness.go) on [final](testdata/final.json) | 18 × 4 | 34 | 4 | 0 | 30 |

The first approach needed both questions to identify the same literal slot
in one sentence. The second tried to reconstruct the sentence from the
target alone. Both abstained throughout. For example, a leading location
before a person's name defeated a complete subject match in hold01.
The third let intervening words appear in a unique sentence. It proposed
A on final06, B on final08, A on final10 and A on final18, for 5.6% coverage.
None met 20%. These sets differ, so differences do not estimate treatment
effects. No fresh arm, model cost, representative traffic or human acceptance
was measured in this follow-up.

A separate [role reversal](span_test.go) falsifies the third heuristic.
Given “Mira approves the refund for Sam”, the recipient Sam is proposed
as approver. This counterexample is outside the 72 targets. All three
probes stay isolated from serving. Run the following from the repository
root for every decision in target order and a local microbenchmark.

```sh
go test ./examples/reuse-qualification/shadow -v \
  -run 'Test(Novel|HeldBinding|FinalWitness|WitnessKnown)' \
  -bench 'Probe$' -benchtime=200000x
```

The [offline audit](../../../docs/reuse-audit.md) separately reproduces
the coverage-constrained ceiling on the original measured joint path.

## Can a smaller reader avoid most of the work?

The [sequential study](../../../docs/benchmarks/reuse-qualification/contrast/README.md)
compares two local readers and a series of early exits on new sports questions.
The [fitted study](../../../docs/benchmarks/reuse-qualification/ridge/README.md)
combines the same readers with a regularized classifier on an independently
written railway workload. The [qualifier study](../../../docs/benchmarks/reuse-qualification/guard/README.md)
adds a check for conflicting subgroups. The three periods use different cases.
Compare each policy against its own matched fresh arm. All keep the
[original gates](protocol.md), preserve the earlier failures and remain
separate from serving.
