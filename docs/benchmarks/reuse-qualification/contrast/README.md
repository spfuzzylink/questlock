# Sequential checks on sports operations

## What

A small reader looked up the answer to each question in the evidence.
The original and new questions had to point to the same passage. A second
reader checked entailment when a candidate remained plausible. The [frozen
policy](../../../../examples/reuse-qualification/shadow/contrast/plan.md)
proposed **one correct reuse out of 56 new questions**. It missed 27 other
valid reuses. One of 13 eligible ordinary requests and none of 15 eligible challenge requests
produced proposals. Both workflows got 40 of 54 permitted requests right and
missed both required clarifications. Denied and pending requests stopped.

**Blocked for serving.** One successful proposal provides little evidence
about risk. The prespecified first target of each organization yielded
zero proposals. Only ordinary incident handoff met the coverage floor.
The lower estimate for savings was negative across all four profiles.
See the separate [fitted reader](../ridge/README.md) for a different
rule and a different held-out population.

## Why

In a timing incident, both questions asked who gives the
announcer the remaining time. The same reply worked. But a question about
a clock fault preceded by an aside about the crowd produced a null reading.
A short reply about the club armourer failed another model check after the
request was rephrased. Pair-level vetoes discarded 72 of the 104 current
comparisons for a possible constraint change. Extra words can add useful
context or change the required response. This heuristic could not reliably
tell the difference.

## How

The [original screen](../shadow/README.md) used a generative verifier.
This study uses a different population and local service time. The
token prices and savings are not directly comparable across studies.

For each candidate, compare the best ordered evidence interval with the
no-answer position. If the difference of the two joint logits is d, their
two-way softmax probability difference is tanh(d/2). Take the smaller
margin for the two questions and the directional question score, then
apply the additional vetoes. This score does not bound error. Score equality
at the cutoff abstains. A second passing candidate also forces abstention.
Source reads are scoped to one case. The example never publishes text.

During development, collecting all possible reads took 38.989 s plus
10.533 s startup, with 1,584 QA reads (48,511 tokens) and 988 NLI reads
(25,472 tokens). Replaying only the necessary checks required **548 of
2,572** reads and gave identical decisions. That is a call-count reduction,
not a measurement of elapsed time saved. All seven earlier sets informed
development. The new period was collected once after freezing the rule.

| Minimum score, strict | 0 | .001 | .01 | .05 | .07 | .1 | .25 | .5 | .8 | .9 |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Correct development proposals | 53 | 44 | 40 | 36 | 35 | 35 | 32 | 31 | 29 | 24 |
| Wrong development proposals | 5 | 2 | 1 | 0 | 0 | 0 | 0 | 0 | 0 | 0 |

### Matched costs

Each profile used 7,405 input and 1,584 output Qwen tokens, 37 QA reads
(2,192 tokens), five NLI reads (159 tokens) and 54 actual zero-generation
exact repeats. The verifier ran separately on CPU. Cold start was 2,451 ms
across the four profiles. Table values use milliseconds, including admission
and a quarter of startup in each profile's total check cost.

| Profile | Total fresh service | Avoided | Checks | Mean saved/request | One-sided lower estimate |
| --- | ---: | ---: | ---: | ---: | ---: |
| Idle, one | 88,603 | 829 | 1,509 | −12.59 | −37.83 |
| Idle, two | 76,840 | 830 | 1,480 | −12.05 | −38.22 |
| Loaded, one | 76,748 | 813 | 1,458 | −11.94 | −37.46 |
| Loaded, two | 124,240 | 1,603 | 1,438 | 3.05 | −48.02 |

The idle single-worker cost per correct resolution increased from 2,215 ms
to 2,232 ms. Fresh p50/p95 were 1,273/3,977 ms and exact repeat p50/p95
were 0.5/0.7 ms. Peak reader process RSS was 1,002,110,976 bytes.
All profiles returned the same judgments, so adding 500 or 5,000 ms per
failure changes neither the paired difference nor its lower estimate.
Only loaded/two has positive recurring savings on this mix, with an
estimated break-even at 43 permitted first requests. Summed service on two
workers can exceed wall time. No customer acceptance, human rework, billing
or reduction in queueing was measured. This shadow run actually paid for
both paths. Exact replay credit cancels in the comparison.

## Reproduce the screen

From the repository root, run the following offline. The first command
verifies the frozen inputs, rejected alternatives, development counts,
decision equivalence, fail-closed stops and accounting. The second reads
the complete redacted record and emits the per-case decisions, reasons,
counts, latency and uncertainty in JSON.

```sh
go test ./examples/reuse-qualification/... -run Contrast -v
go run ./examples/reuse-qualification/shadow/contrast --report \
  docs/benchmarks/reuse-qualification/contrast
```

The [new synthetic period](../../../../examples/reuse-qualification/shadow/testdata/proof.json)
covers sports operations. [First](../../../../examples/reuse-qualification/shadow/testdata/proof-first.txt)
and [second](../../../../examples/reuse-qualification/shadow/testdata/proof-second.txt)
reviewers agreed on all 28 source judgments and all 56 target labels.
[Resolved labels](../../../../examples/reuse-qualification/shadow/testdata/proof-resolved.txt)
judge applicability before expiry, revision or source correctness vetoes.
[Grades](grades.json) bind each independently assessed fresh answer to
its question and output digest. [Trace](trace.json) includes all generation,
stop and exact-repeat observations. [Encoder records](encoder.jsonl) pair
each case marker with scalar measurements in execution order. Readout
coordinates refer to the columns defined in the [Go model](../../../../examples/reuse-qualification/shadow/contrast_model.go).
The two readers use different tokenizers. Intervals are zero-based half-open
Unicode code point offsets in the corresponding evidence or source answer.
An unrequested read does no work. Missing requested reads fail replay.

### Optional collection

Live collection is separate from reproduction. Only run with a declared
local budget on synthetic data. Keep raw output, private journals and broker
databases outside the checkout. Use new absolute paths in a private parent.
A stopped or uncertain attempt must stay intact. Never retry to replace
a failed result. The public cases are now development data.

The CPU adapter uses Python 3.12, PyTorch 2.8.0, Transformers 4.57.3,
tokenizers 0.22.2, safetensors 0.8.0 and NumPy 2.3.5 on Apple silicon.
Provide a trusted local Python environment, three intra-op threads and one
inter-op thread. The Go collector admits one case at a time. No weights
ship with Questlock. The [adapter](../../../../examples/reuse-qualification/shadow/contrast/encode.py)
lists the required filenames and hashes under the following two directories.

- `qa/` uses deepset's [RoBERTa SQuAD 2.0 reader](https://huggingface.co/deepset/roberta-base-squad2/tree/adc3b06f79f797d1c575d5479d6f5efe54a9e3b4) (CC BY 4.0).
- `nli/` uses the [cross-encoder DeBERTa v3 small NLI model](https://huggingface.co/cross-encoder/nli-deberta-v3-small/tree/fa2804872c3b4bd748f38c0185cc85775361e735) (Apache 2.0).
  Its directional entailment score on questions is a heuristic.

Use the pinned [local runtime](../../../../examples/reuse-qualification/plan.md)
for Qwen. The existing preflight checks both installed Ollama digests.
This experiment does no MiniLM inference. The four local scopes cap generation
at 100,000 input and 6,400 output tokens each. The encoder plan allows
2,572 development reads and at most 1,376 audit reads, each at most 512
tokens, with no truncation. Collect separately to avoid resource contention.
No automatic downloads, hosted endpoints, paid fallback or retries.

```sh
go run ./examples/reuse-qualification/shadow/contrast development \
  "$PYTHON" "$WEIGHTS" "$PRIVATE/dev.jsonl"
go run ./examples/reuse-qualification --contrast-live "$PRIVATE/fresh"
go run ./examples/reuse-qualification/shadow/contrast audit \
  "$PYTHON" "$WEIGHTS" "$PRIVATE/encoder.jsonl"
```

Retain per-target blind grades before comparing proposals. Exact repeats
and repeated profiles never increase the independent sample count.
