# A faster batch still missed half the source answers

See the [failure analysis and fresh replication](selector.md) for the
two-heading application. The [body study](body.md),
[question-key study](layout.md) and [bound-subject study](bound.md)
evaluate three unheaded alternatives.
The results below retain the original policy and workload.

## What

**The experimental policy failed this screen.** On December 28, 2026 we tested
12 new records in each of four capacity profiles. In each profile only six
source generations reproduced the required passage. Those six paraphrases
reused correctly, all six changed requests got a fresh answer, and all six
exact repeats did zero new model work. The other six records contributed no
semantic verdicts. A separate control rejected all 12 unsupported sources.

The profiles repeated the **same** questions. They agreed on every route,
answer hash and verifier verdict. They do not give us 48 independent examples.
The [report](report.md) gives per-family denominators, Wilson intervals and
phase costs. The [336 rows](observations.json) retain every planned request.
The [earlier capacity stop](first-stop.json) remains separate.

## Why the screen failed

| Measure in each profile | Observation | Descriptive 95% Wilson interval |
| --- | ---: | ---: |
| Correct positive returns / semantic returns | 6/6 | 61.0–100% |
| Correct positive returns / planned positives | 6/12 | 25.4–74.6% |
| Semantic returns / all planned targets | 6/24 | 12.0–44.9% |

Six source mismatches withheld 18 requests in each profile. These included
both incident handoffs, both refunds, the long support case and long onboarding
case. Counting them as successful refusals would overstate safety. Among the
six evaluated changes the verifier rejected two changed facts, two role
changes, one scenario change and one format change. No evaluated target
abstained. No unsupported source was certified. The supplied snippets make
wording errors observable, but tell us little about less constrained writing.

Each profile recorded 66 completed requests, including the 12 verifier-only
controls. Of the 54 answer paths, 40 met the exact wording key and 14 needed
rework. Six of the 12 sources and eight of 24 independent fresh comparisons
missed the key. The rework count measures failed deliverables. No person timed
a correction or approved the outputs. This workload is now consumed.

### Matched costs

Only five of 12 records per profile had five complete, correct, recorded
paths with known work. The table gives **totals over those records** in each
profile. Qwen input and output are shown separately. Each arm includes the
same source generation once. Reuse also pays for indexing, source verification
and question verification. Both fresh comparisons were actually executed.

| Length | Eligible | Qwen reuse input / output | Qwen fresh input / output | MiniLM reuse input |
| --- | ---: | ---: | ---: | ---: |
| Short | 4/6 | 4,796 / 366 | 1,191 / 129 | 114 |
| Long | 1/6 | 1,626 / 164 | 618 / 189 | 28 |

Checking the first paraphrase more than offset the exact repeat's zero new
work on these pairs. Input grew even on the one long pair where output fell.
The remaining rows and their costs stay in the phase tables. Across all four
profiles, 168 answer generations, 72 source checks and 48 question checks used
97,580 Qwen input and 11,300 output tokens. Another 24 source checks used
cached receipts. The 96 embedding calls used 1,288 MiniLM input tokens.
The carried source is counted once. No unconfirmed model usage was observed
in this study. There is no conversion to money or hosted assistant credits.

### Paired capacity

| Offered load | Workers | Batch seconds | Sum of case queue seconds | Sum of admission seconds |
| --- | ---: | ---: | ---: | ---: |
| Idle | 1 | 341.450 | 0 | 0.964 |
| Idle | 2 | 337.426 | 0 | 0.747 |
| Loaded | 1 | 371.094 | 181.866 | 1.830 |
| Loaded | 2 | 231.671 | 0 | 21.062 |

Two workers finished the loaded batch sooner even as admission wait rose.
Queue time starts when each pair is offered. Zero means below the per-case
millisecond resolution. Service clocks can overlap. Each worker had a
separate broker client, token, runner and native admission gate on one Apple
M5 with 24 GiB, sharing Ollama 0.40.3 and the same GPU. Idle offered one
case at a time. Loaded offered two. These fixed-order observations cannot
isolate hardware effects or predict results on another machine or cluster.

## How to audit the evidence

1. Review the [predeclared plan](../../../examples/reuse-qualification/plan.md)
   and [independently labelled workload](../../../examples/reuse-qualification/workload.json)
   frozen in `0a55f6b`. A separate agent wrote labels without consulting
   previous cases or the implementation. Another reviewed them before model
   calls. This is synthetic evaluation, with no human acceptance labels.
2. Inspect the original stop at `1318f74`. One correct indexed source cost
   93 input and 10 output tokens plus 12 embedding tokens. The next request
   waited 30.001 seconds and deferred before claim. All 334 later rows were
   unattempted. The model remained resident under high memory pressure.
3. Review the [residency change](../../../examples/reuse-qualification/continuation.md)
   declared at `5b82000` and the archived [one-time driver delta](continuation.patch)
   against that revision. The release controller checked both executions
   before inference. Only the proven pre-claim deferral was rescheduled.
   An exact lookup carried the original source in its original scope with
   the original expiry and budget. The first serial case retained its original
   settings and explicitly unloaded the model after generation. All untouched
   cases requested immediate release. No pressure threshold was relaxed.
   The first cell's wall time includes the carried source's original service
   time and excludes the separate failed wait and downtime. It is not an
   uninterrupted measurement. The archived delta is evidence, not a retry tool.
4. [Replay offline](../../../examples/reuse-qualification/README.md).
   The published continuation adds line breaks between rows. Its compact
   runner output with final newline had SHA-256
   `7ab306d31d53839d2b92d69a75f786b07b5b2239213a3d9ed2a07ac52d2586ad`.
   Tests pin both public files and regenerate the full report. The
   [previous 618 attempts](../factorized-reuse/README.md) and all 31
   unfinished fences remain separate and unchanged.

Keep the policy experimental. [Issue 44](https://github.com/spfuzzylink/questlock/issues/44)
closed with a no-go. The [issue 47 follow-up](body.md) also failed. A future decision needs better
source fidelity, another independent population and enough evaluated
negatives in each family. Do not tune and rescore this holdout as fresh.
