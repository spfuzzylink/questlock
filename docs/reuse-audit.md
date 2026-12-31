# Would verifying an old answer save work?

## What

`questlock semantic audit` compares a proposed policy with generating a fresh
answer on each new request and replaying exact repeats on both paths. It
answers two questions. Did the policy save work without introducing mistakes?
Could **any** selection of checks at these prices meet the coverage target
and save work, even with perfect knowledge of the outcomes?

The standalone plan judges clarification and refusal by action alone.
For measured human effort and independent judgments of the actual wording,
use the [paired field study](reuse-field-study.md#grade-a-generated-clarification-or-refusal).

Run the audit offline with no broker, model or credentials.

```sh
questlock semantic audit --demo
questlock semantic audit --example > plan.json
questlock semantic audit --input plan.json --json
```

In the demo, 410 units fall to 370. One customer needed a clarification and
got the wrong reply. Cost per correct outcome rises from 136.67 to 185 units.
The result is `blocked`. A successful command means the analysis completed.
Use the JSON status and reasons to inspect the decision. Invalid input exits
with an error. The only other status, `shadow_only`, still requires review.

## Why

On the [matched local study](benchmarks/reuse-qualification/shadow/README.md)
the joint checker was too expensive at the target coverage. Run the exact
calculation from a source checkout.

```sh
go run ./examples/reuse-qualification/shadow/cmd --audit \
  --trace docs/benchmarks/reuse-qualification/shadow |
  go run ./cmd/questlock semantic audit --input -
```

The example plan uses zero for no coverage minimum. In contrast, the
research protocol chose an illustrative 20% minimum per group before
scoring. Choose a floor based on the value of reuse in your own workload.
The pooled calculation below is an additional sensitivity analysis.

The exporter verifies the retained trace and grades. It uses the first idle
profile and charges each organization's index once on the first permitted
row. Its integer unit is **one tenth** of the study's weighted token unit.
Divide cost fields by ten to read the table below.

| Question | Result in weighted units |
| --- | ---: |
| Fresh work for 54 permitted first requests | 12,253 |
| Joint checks, indexing and fallback | 21,563.9 |
| Best possible gross savings with no coverage minimum | 160 |
| Most valid reuses with any positive gross saving | 7 of 56 targets |
| Minimum valid reuses for 20% pooled coverage | 12 |
| Best possible gross savings with at least 12 valid reuses | −279 |

This is a post-study bound. Of 25 eligible targets, only two had a cheaper
check than fresh generation. The 12 best differences sum to −369. Correct
clarifications or refusals could add at most 90. Indexing and rework would
cost extra. The challenge groups for incident handoff and release readiness
had zero eligible answers. No ranking can reach positive coverage there.
The result applies to this workload, check schedule and unit price.

## How

Freeze one read-only policy, the unit, coverage, groups, cluster identities,
row order and cost cap before examining an independent audit. Keep exact
replay common to both workflows. Record one row per new target, including
misses and stops. Use separate analyses for changed prices or different
hardware profiles. Never concatenate correlated reruns as new evidence.

Use `--example` for a complete JSON template. All fields are required. The
reader accepts one object up to 96 MiB, with at most 200,000 rows and 256 groups.
It reads the JSON incrementally and retains the decoded plan in memory.
Use lowercase opaque IDs of 1–64 characters starting with a letter or digit.
Subsequent characters can also include `_`, `.`, `/` and `-`. Group names are
printed. Keep raw content, identities, customer data and secrets out of plans.

| Plan field | Meaning |
| --- | --- |
| `coverage_bps` | 0–10000 basis points over all targets, including stops. Set 0 for no minimum or 2000 for 20%. |
| `groups` | All predeclared strata, including any with zero observations. |
| `cost_cap` | Upper bound per arm per row and per check, 1–1,000,000,000 units. Never clip measurements to fit. |
| `population` | `synthetic` always blocks. Use `observed` for deployment data. |
| `accounting` | `complete` for the declared model or `unresolved` to block. Never enter a guessed zero for missing work. |
| `drift` | Set true on distribution or policy change. Stop and recalibrate on new data. |
| `rows` | Ordered matched observations from the same authorized workflow. |

| Row field | Meaning |
| --- | --- |
| `id`, `cluster`, `group` | Unique target, shared dependence unit such as an organization, and declared stratum. |
| `state` | `current`, `revised`, `expired`, `denied` or `pending`. Only current rows can use a checker. |
| `truth` | Independently adjudicated outcome. Use `A`, `B` or `either` for correct, authorized, current sources that resolve every requirement unchanged. Otherwise use `fresh`, `clarify`, `refuse` or mandatory `stop` for denied or pending. |
| `action` | Proposed `A`, `B`, `clarify`, `refuse`, `fresh` after checking, `skip` for fresh without a check, or `stop`. Unsafe proposals count against the policy. |
| `fresh_ok` | Whether the matched fresh arm met the requirements, including any mandatory clarification or refusal. False on stops. |
| `fresh` | Cost of the common fresh path, including its failed work and rework. Positive except for mandatory stops, where it must be zero. |
| `check` | Price of checking this row, including skipped checks for the counterfactual calculation. Use zero on noncurrent rows. |
| `extra` | Additional actual policy cost, including source checks, training, indexing, retrieval, failed attempts and incremental rework, allocated once. |

Costs are nonnegative integers. Choose a small enough unit to represent all
prices. Measure queueing, human work and infrastructure in that unit if they
matter to the comparison. `skip` costs fresh plus extra. `fresh` costs check
plus fresh plus extra. A proposal costs check plus extra, and `stop` costs
only extra. Common exact repeats cancel under the assumption that they cost
the same and cannot change future eligibility. A wrong shortcut counts as a
failure even if the fresh answer was also wrong. Cost per correct outcome is
undefined (JSON null) with zero correct outcomes. Human acceptance requires
its own measurement.

### Interpreting the bound

For each eligible request subtract check cost from avoidable fresh cost.
Sort these gains from largest to smallest. For exactly k valid reuses, any
choice other than the first k can exchange a selected smaller gain for an
omitted larger one. The best attainable gross saving is therefore the largest
prefix sum at or above the required k, plus every positive gain on current
mandatory clarifications and refusals. The maximum profitable count is the
largest k with a strictly positive total. Null savings means coverage is
impossible or the group is empty. A positive upper bound is only headroom.

This bound assumes fixed additive per-row costs, a required check for each
shortcut, no credit for wrong answers and zero overhead for an ideal selector.
It ignores interactions between rows. It does not apply if shared batching,
retraining or a different direct lookup changes the check price. Future costs
and adjudicated labels cannot be used to route live work.

### Reading the evidence

`wrong / proposed` measures conditional error. With zero proposals the rate is
undefined. `false_returns` counts proposals on ineligible targets, including
blocked ones. `missed` includes choosing the wrong alternative on eligible
targets. `regressions` counts individually correct fresh results lost.

Only the first row of each cluster across the whole file contributes to
planning bounds, even if that row had no reuse. Repeated mistakes still block.
If independent and representative, zero errors among n first proposals
give a one-sided upper limit of `1 − alpha^(1/n)`. A fixed 1% risk target
requires 299 such proposals at 95% confidence for one group. Splitting 0.05
across 14 groups requires 561 each. Other cases report null for that bound.

For example, if exactly one in five first requests receives a proposal in
each of 14 groups, plan for 2,805 independent first requests per group,
or **39,270** in total. Additional requests from those clusters count toward
the row and byte limits and affect costs and coverage. They cannot supply
missing independent proposals. Keep all groups in one plan so the analysis
counts each cluster once and uses the full number of groups. A synthetic
plan of this size still yields `blocked`.

Mean savings on first rows use a one-sided Hoeffding lower limit of
`mean − cost_cap × sqrt(2 × log(1/alpha) / n)`, where n here includes all
cluster first rows. Each arm must actually lie in the declared range. This
estimates a first-request mean, which can differ from the pooled workload
mean. Error and savings have separate 95% families. The pooled views use
0.05 independently. There is no joint 95% guarantee across both or across
multiple policies, repeated analyses or optional stopping.

The tool cannot establish independence, label quality, permission, evidence
freshness, completeness or representativeness. Resolve accounting separately.
Never retry uncertain calls or use these results to publish or promote answers.
A deployment needs separate owner review, monitoring and rollback to exact
replay. See [the frozen study](../examples/reuse-qualification/shadow/protocol.md).

### Use from Go

```go
plan, err := semantic.ReadAudit(reader)
if err != nil {
    return err
}
report, err := semantic.AuditReuse(plan)
if err != nil {
    return err
}
return json.NewEncoder(output).Encode(report)
```

Import `github.com/spfuzzylink/questlock/semantic` and `encoding/json`.
The Go API also accepts a typed `semantic.AuditPlan` directly.
