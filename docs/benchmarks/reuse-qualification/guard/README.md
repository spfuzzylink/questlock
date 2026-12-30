# Conflicting qualifiers and an interrupted cost comparison

## What

**Keep open-ended reuse in shadow mode.** On 56 new questions the
qualifier-aware verifier proposed six correct reuses with no observed
wrong return. It missed 21 of the 27 valid opportunities. Coverage was
10.7% overall. Three of 14 eligible ordinary requests and three of 13
eligible challenge requests produced proposals. Only six of 14 family
and traffic groups reached the 20% minimum. These synthetic results
cannot bound deployment risk or establish savings.

The CPU verification run completed after memory pressure returned to normal.
Its [scalar evidence](encoder.jsonl) covers every comparison in all four
repetitions, including vetoes where no read was needed. Each repetition
used 76 QA calls (3,674 tokens) and 61 NLI calls (1,827 tokens).
Across all four, measured reader service took 8.813 seconds plus 2.274
seconds for startup including fitting. This includes the first profile's
reader work even though fresh generation stopped. Hardware repetitions do
not increase the number of independent reuse decisions.

## Why

In the [railway study](../ridge/README.md), evidence named two groups
with different access rights. Sharing a head noun did not make a pet dog
an assistance dog. The [guard](../../../../examples/reuse-qualification/shadow/contrast_guard.go)
looks for explicit competing modifiers of a common noun in the evidence.
It can veto a proposed transfer before neural inference. It cannot prove
the identity of a subject or capture every exception. In a retrospective
test on the available railway readings it suppressed the wrong permission
and retained five correct proposals. That replay is a regression test.
The railway cases informed the change and cannot qualify it.

## How

The [new plan](../../../../examples/reuse-qualification/shadow/contrast/guard.md)
retains the prior reader weights, fitted classifier and numeric thresholds.
The guard can only remove candidates. The case budget limits each organization
to 13 distinct reads in arrival order. An unfinished second comparison
vetoes the entire proposal. The same generation instruction in both arms
now asks for a specific missing fact when the user's status changes the
answer. The new period and instruction differ from the previous comparisons.
Do not interpret differences between workloads as causal improvements.

The [cases](../../../../examples/reuse-qualification/shadow/testdata/guard.json)
were written after freezing the rule. [Two](../../../../examples/reuse-qualification/shadow/testdata/guard-first.txt)
[reviewers](../../../../examples/reuse-qualification/shadow/testdata/guard-second.txt)
disagreed on two records. A separate [adjudicator](../../../../examples/reuse-qualification/shadow/testdata/guard-resolved.txt)
rejected an unsupported description of a mould in guard06. In guard09 the
absence of a passing result did not establish that the weight check had been
performed and failed. The reviewers were separate agent sessions. These
synthetic organizations are not representative independent deployment data.

### The generation stop

On the first idle worker Qwen produced 14 fresh answers and 14 broker-backed
exact repeats. The generations consumed 2,276 input and 307 output tokens.
Both [blind graders](grades.json) marked 12 of 14 correct. One answer
misidentified a call recipient. Another missed two instructions. The next
request, guard04-3, waited 180 seconds for resource admission under elevated
memory pressure. No generation usage was recorded for it. The [trace](trace.json)
preserves the error, all 201 unattempted rows and eight planned stops across
the four profiles. No retries or cleared reservations. The observed minimum
available memory was 350,175,232 bytes. Native pressure can block admission
even above the free-memory floor.

No complete paired comparison exists. The report withholds cost per
resolution, break-even, task-quality comparisons on the full population and
all savings estimates. Excluding the interrupted request, pricing missing
work at zero or copying timings from the earlier periods would bias the result.

### Separate diagnostic stop

The [post-stop protocol](../../../../examples/reuse-qualification/shadow/contrast/remaining.md)
excluded idle/one completely. After memory pressure returned to normal the
next unused profile, idle/two, completed 25 generations and exact repeats.
Qwen reached the 192-token output limit on guard07-3. Its incomplete output
is not eligible for reuse. The [second trace](remaining.json) includes
the failed call's 173 input and 192 output tokens in the totals of 4,298
input and 1,116 output tokens. Both loaded generation profiles remained
unattempted. Never retry the incomplete work or treat the two partial
profiles as one sample.

The [second set of grades](remaining-grades.json) records 23 correct out
of 25 completed responses. Fourteen matched the earlier target and digest
and kept the original reviews. Two independent graders assessed the other
11. Including the incomplete generation gives 23 correct out of 26
attempts. Neither stop is omitted from the decision.

### Offline replay

Run the following from a full source checkout. No external service,
token, Python environment or model is required for these checks.

```sh
go test ./examples/reuse-qualification/... -run 'Contrast|Guarded|PostStop|Ridge' -v
go run ./examples/reuse-qualification/shadow/contrast --guard-report \
  docs/benchmarks/reuse-qualification/guard
```

The report keeps `Stopped` and `PostStop` separate, with no complete
`Profiles` estimate. `Groups` counts the first verifier repetition only.
`Quality` includes only completed, independently graded fresh work.
`Decisions` records every choice and veto. The risk target needs 561
independent, error-free served decisions per group under the original
simultaneous rule. Three first-of-organization proposals in total cannot
satisfy it. No prospective period measures human acceptance or remediation.

The [model setup](../contrast/README.md#optional-collection) and [fitted
scorer](../ridge/README.md) apply. The live flags for this experiment are
`--guard-live` for the fresh arm and `guard` for the separate local CPU
reader. The historical `--guard-remaining` mode excludes idle/one entirely.
Do not run it after a completed four-profile collection. All live work
requires its own operator limits and new private paths. Never retry an
uncertain request. These published cases are consumed.
