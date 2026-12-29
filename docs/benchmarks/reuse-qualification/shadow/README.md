# An answer can match the question and still be wrong

## What

**Keep open-ended reuse in shadow mode.** In this [#51](https://github.com/spfuzzylink/questlock/issues/51)
study every tested reuse decision policy failed. None should replace a fresh
answer with exact replay. [Reviewed lookups](../bound.md) are a different
contract. Their earlier savings do not transfer to these questions.

Here are the results on the **same 56 targets**. Two mandatory stops left
54 permitted first requests, of which 25 had a valid reusable answer.
The figures below use the first, idle single-worker profile. They include
the measured cost of falling back to a fresh answer when a check missed.

| Strategy | Wrong proposals / all reuses | Missed valid reuses | Correct resolutions | Work units |
|---|---:|---:|---:|---:|
| Fresh plus exact replay | undefined (none) | 25 | 41/54 | 12,253 |
| Two-stage verifier | 2/10 | 17 | 40/54 | 52,551.9 |
| Joint check of both candidates | 6/17 | 14 | 34/54 | 21,563.9 |
| Skip some joint checks for cost | 4/11 | 18 | 41/54 | 17,023.9 |

Equal aggregate quality hid individual regressions. Skipping short or poorly
matched checks lost two correct fresh resolutions while correcting two other
errors. It **added** 88.35 units per permitted request. The descriptive lower
estimate of savings was −143.75. None of the three tested error penalties
produced a positive lower bound. The weights in the [protocol](../../../../examples/reuse-qualification/shadow/protocol.md)
are hypothetical. No customer bill, production risk or human time was measured.

## Why

- **A bad source survived both verifiers.** In audit07-1 each credit buys
  two games. Both checks endorsed an old answer saying twelve credits buy
  twenty games. The fresh answer correctly said twenty-four.
- **A check confused recipients.** In audit03-3 the shift lead gets the
  repair estimate. Only the supervisor receives the cost breakdown.
  The two-stage verifier approved the shift lead for both.
- **Missing facts mattered.** In audit02-1 one kiln report was published
  and another was pending. The customer omitted the kiln number. Both the
  fresh and joint paths picked the published one. Each workflow clarified
  only one of two required cases. In audit13-0 anonymity required refusing
  to name a donor. The joint check requested clarification instead. That
  policy decision differs from an access denial, which blocked work up front.
- **Retrieval cannot repair the answers.** The calibrated dense-feature
  selection retrieved a valid first candidate in 16 of 25 eligible cases.
  Its one proposed audit reuse was wrong. Reading both candidates made
  every valid alternative available and still missed 14. See the separate
  [offline failure](../../../../examples/reuse-qualification/shadow/README.md).
- **The cost hurdle comes before accuracy.** Even perfect classification
  with free clarifications and refusals could avoid at most 6,207 generation
  units across 52 current requests, or 119.37 per check before indexing.
  The joint check alone averaged 271.04. At these prices, shorter answers
  leave too little work to pay for a second large-model read. The two-stage
  verifier incurred 12,777 input and 582 output tokens just on source checks,
  then 18,655 and 2,149 on question checks. No tested path broke even.

## How

[Reproduce offline](../../../../examples/reuse-qualification/shadow/README.md#evidence-backed-comparisons)
· [Full report](report.md) · [Redacted measurements](trace.json)
· [Fresh grades](grades.json) · [Synthetic inputs](../../../../examples/reuse-qualification/shadow/testdata/audit.json)

Four separate agent writers authored 56 organizations. Each period holds
out organizations, topics, lineages and a writer. Two independent agent
reviews and a separate reconciliation fixed the reference labels before
scoring. In the final period, two blind assessments of distinct fresh
answers agreed on 53 of 54. In audit03-1 the evidence does not specify
whether a repair estimate covers *time*. The frozen key requires withholding
that unsupported claim, so we counted the refusal as correct. Both judgments
are retained. These are synthetic assessments. No person accepted or
corrected these tasks. The 13 fresh failures include refund errors, unsupported
timing claims, an English answer to a French request and checklist mistakes.

On December 29, 2026 one Apple M5 host ran the fixed local study in 1,548 s.
Ollama 0.40.3 served qwen2.5:7b and all-minilm on loopback only. In total,
Qwen recorded 111,700 input and 9,011 output tokens. MiniLM recorded 3,689
input tokens across 320 calls. No unknown usage, retries or paid fallback.
All four profiles produced identical fresh answers and joint decisions.
The 216 actual exact replays consumed zero new model tokens. The two-stage
control ran only in the first worker configuration, after the other profiles.
The matched workflows share measured fresh calls, including failures, and
their real immediate repeats. Reuse is counterfactual. No shadow answer was
published or used as a new source. Expiry, revision, permissions and pending
state are explicit test inputs. Production defaults and prior fences did not
change.

Loaded batch time fell from 346.6 to 206.5 seconds with two workers on the
same device. Fresh p95 service time rose from 5.77 to 7.33 seconds. Queue
time is charged at the start of each offered organization. These are batch
observations, not a general latency forecast. The collector's peak resident
size was 42,745,856 bytes excluding the server. Minimum sampled host available
memory was 236,929,024 bytes. Five local Go fit-and-calibrate iterations
averaged 26.75 ms and 11.54 MB allocated per fit, or about 0.50 ms per
permitted request if amortized over this batch. The timed offline replay
including decoding, training, scoring and reporting took 0.34 s with
13,385,728 bytes peak resident size. These CPU costs and unmeasured human
costs are additional to the model-work proxy, never assumed savings.

The [report](report.md) separates current, expired and revised requests,
the threshold grid, traffic, family, missed opportunities, unsafe choices,
model tokenizers, resource waits and sensitivity to rework. Only 14
organizations contributed to audit and two to each family. Even 299
independent returns with zero errors would support only a single fixed
1% upper limit at one-sided 95% confidence before adjustment. The
predeclared 14-cell audit requires 561 per cell under independence. No
such evidence exists here. Do not tune on this consumed audit. Any later
candidate needs new independent data, cheaper checks and a deployment
review with a named owner, monitoring and exact-only rollback.
