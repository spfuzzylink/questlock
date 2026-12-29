# Select the heading, then copy the approved text

## What

For a question that can be answered by choosing one of two trusted headings,
use [one local selection and exact replay](../../../examples/reuse-qualification/README.md#select-an-approved-passage).
A separate semantic check buys no first-use advantage here. It has to make
the same choice as an efficient fresh answer, then pay for retrieval.

This narrower experiment keeps the original exact wording criterion. It uses
a [new population](../../../examples/reuse-qualification/fresh.json) and a
different application policy. It does not change the production router,
qualify the general factorized verifier or supersede the [failed screen](README.md).

## Why the original screen failed

The original task asked Qwen to choose a heading **and regenerate every word**
of its passage. The router checked only that an answer was nonempty. An
independent exact check then withheld targets whose source missed the key.
The [regression test](../../../examples/reuse-qualification/selector_test.go)
reconstructs the following mismatches from public synthetic text and matches
their SHA-256 digests to every profile in the [original log](observations.json).

| Source | Observed difference from the approved answer |
| --- | --- |
| Short incident handoff | Included the bracketed search delay heading. |
| Long incident handoff | Selected the outgoing lead's entire passage for the incoming lead. |
| Long support FAQ | Included the bracketed missing invitation heading. |
| Long onboarding | Appended the prompt delimiter `End reference record.` |
| Short refund | Inserted “at $14 each” before “qualify”. |
| Long refund | Rephrased the discount and shipping sentences. The $60 result was correct. |

Five were copying errors. One was a wrong choice. Both independent fresh
comparisons also failed on the long handoff, long onboarding and short refund.
Their fourth failure was the long release log, which included its heading.
That accounts for all 14 answers requiring rework per profile. Relaxing the
scorer would have concealed the wording failures.

The old verifier first read the source evidence and candidate for support,
then evaluated applicability with the evidence, questions, answer and a
structured assessment. On the five fully matched cases per profile, those
checks alone used 5,831 input and 424 output tokens. The first independent
fresh answers used 609 and 106. Even a free exact repeat could not repay the
input overhead. This comparison excludes the common source generation.

## How the application changes the work

1. Parse two authorized blocks. Bind the entire record, instructions and
   policy version to identity, even when only the body changes. Send the
   question and headings to Qwen. No answer text, keys or candidate labels
   are included in the choice prompt.
2. Accept only a complete A or B. Go copies the corresponding bytes. X or
   malformed output fails the output check. A wrong valid choice is still
   possible. The application must trust both passages, authorize both for
   this reader and know that the headings suffice.
3. In the **experimental semantic arm**, first check exact membership of
   the cached text. After normal provenance, scope, expiry and protected-term
   checks, select for the current question without showing the cached answer.
   Reuse only on agreement. Charge the selector and any fresh fallback.
4. In the **exact-only example**, skip retrieval and verification. One
   previously unseen request gets one selection. An identical request can
   reuse the checked snapshot before resource admission. Keep the broker's
   normal accounting, pending ownership and one-hour reuse limit.

## What happened on the fresh workload

Each profile finished all 84 requests. The 12 source answers, 12 paraphrase
answers, 12 exact replays, 12 changed answers and 24 independent fresh answers
all matched the key. The other 12 were deliberately corrupted passages.
Membership checks rejected all 12 without a model call. These controls test
altered text, not whether a different approved passage fits a question.

| Result per profile | Count | Descriptive 95% Wilson interval |
| --- | ---: | ---: |
| Precision among semantic returns | 10/10 | 72.2–100% |
| Recall over planned positives | 10/12 | 55.2–95.3% |
| Semantic coverage over both target classes | 10/24 | 24.5–61.2% |

Both broker lifecycle paraphrases went fresh. One tripped number and unit
guards and the other tripped the negation guard. The same guards remained
active for changed requests. One change was blocked before verification and
11 were rejected by the selector. All three changes in each category
(fact, role, scenario, format) received the right new answer. There were
no false reuses, abstentions, skipped targets, deferrals, errors, unknown
charges or unattempted rows. See the [report](selector-report.md) for
per-family intervals, phase timings, controls and every denominator.

### Which work pays off?

All 12 matched here, compared with five on the prior population. Compare
arms **within** a population. The two populations differ, so their score
difference alone cannot establish a causal effect.

| Per profile, beyond the common source | First paraphrase including fallback | First fresh | Paraphrase + exact | Two fresh |
| --- | ---: | ---: | ---: | ---: |
| Six short, Qwen input / output | 476 / 12 | 476 / 12 | 476 / 12 | 952 / 24 |
| Six long, Qwen input / output | 483 / 12 | 483 / 12 | 483 / 12 | 966 / 24 |

Of the first paraphrase's 959 input and 24 output tokens, ten selector
checks used 800 and 20, and two fresh answers used 159 and 4. The common
source generation used 907 and 24. Semantic retrieval also needed 163 MiniLM
input tokens for source indexing and 219 for the paraphrases. Every exact
replay added zero model work. The reduction against two fresh generations
comes entirely from avoiding the repeat.

The changed requests expose an extra cost. Eleven checks used 829 input and
22 output tokens **in addition to** 908 and 24 for twelve fresh answers,
plus 168 MiniLM tokens. Including source, paraphrase, exact and changed
requests, the semantic arm used 3,603 / 94 Qwen and 550 MiniLM input tokens.
An exact-only workflow would use 2,774 / 72 Qwen and no MiniLM, assuming
the same fresh choices and a zero-work repeat. This is a derived comparator,
not another live arm. The exact-only API is tested against a loopback model
and a real temporary broker. No elapsed time is inferred for that comparator.

### Capacity and accounting

| Offered load | Workers | Batch seconds | Sum of queue seconds | Sum of admission seconds |
| --- | ---: | ---: | ---: | ---: |
| Idle | 1 | 187.497 | 0 | 0.742 |
| Idle | 2 | 183.822 | 0 | 0.737 |
| Loaded | 1 | 184.065 | 92.595 | 0.766 |
| Loaded | 2 | 79.996 | 0 | 0.726 |

One Apple M5 with 24 GiB ran Ollama 0.40.3, Qwen2.5 7B Q4_K_M at temperature
zero with thinking off, and all-minilm F16. Each worker had its own broker
client, provider and admission gate. Idle offered cases serially, loaded in
pairs. Queues below millisecond resolution read as zero. The two-worker
loaded batch finished sooner on this shared runtime. These four runs in
fixed order repeat the same 12 records. They cannot establish a hardware
speedup, 48 independent quality samples or a cluster forecast.

Across all four profiles, including both fresh baselines, 284 settled calls
used 22,084 Qwen input and 568 output tokens. The 144 embeddings used 2,200
MiniLM input tokens. The per-call usage counts reconcile with the four
private daily ledgers. No paid fallback ran. These are distinct tokenizers
with no conversion to dollars, hosted allowance or human review time.

## How to audit the run

- See the [frozen plan](../../../examples/reuse-qualification/selector-plan.md)
  and synthetic labels in `b27a3c0`. One agent authored the records and a
  separate tester reviewed them before inference. A release controller
  reviewed the live runner at `41542d5` before the December 28, 2026 run.
- All [336 rows](selector-observations.json) matched the private journal.
  Only line breaks were added between rows. The compact original file had
  SHA-256 `de27cd1e02b1728302c1e2e24ad4c03cc0fbee2ad474af234aa774ccd8803012`.
  The [offline tests](../../../examples/reuse-qualification/retained_test.go)
  pin the public file, check the choice hashes and regenerate the report.
  A separate test pins all 84 request templates from the measured executable
  after extracting the application helper.
- [Replay without inference](../../../examples/reuse-qualification/README.md#replay-without-a-model).
  This population is now consumed. [Issue 44](https://github.com/spfuzzylink/questlock/issues/44)
  remains open for broader verification. It needs fresh evidence on questions
  where headings alone cannot decide the answer, including ambiguity and
  out-of-scope requests. The [earlier 618 attempts](../factorized-reuse/README.md)
  and 31 unresolved fences remain intact.
