# Which answers survive the verifier?

## What

[Questlock #51](https://github.com/spfuzzylink/questlock/issues/51) asks
when a previous answer can resolve a new question unchanged. This
experiment only records proposals. It cannot send an answer or mark one
trusted. All cases are fictional. Agent grades do not measure human acceptance.

## Why

A customer matched with a printing frame asks whether they can cancel.
They can withdraw a hold, but only a steward can cancel a booking.
The verifier gave the steward reply a score of 0.865 without establishing
whether the customer had accepted the hold. Another customer who wanted
to examine original sail studies received a score of 0.790 for a valid reply.

In the [kite period](testdata/kite/period.json), the original screen
found 3 of 27 valid opportunities in 52 current questions. Below is the
first problem for each of the 24 misses. Both replies were available at
ranking time. The [trace](testdata/kite/baseline.csv) records the selected
reply, its calibrated score and the independently computed checks. It
contains measured outputs of the earlier ranker. The replay starts from
these outputs.

| First problem | Valid replies missed |
| --- | ---: |
| The ranker preferred the wrong reply | 2 |
| A correct winner scored below 0.90 | 18 |
| The evidence span for the original question did not appear in order in the reply | 3 |
| The verifier treated a supplied qualification as absent | 1 |

Of the 18 below threshold, 17 also failed a later check. Lowering the
threshold to 0.75 recovered one valid reply and allowed the incorrect
cancellation answer. The two screens held the original action and word
checks fixed. Changing a cutoff cannot distinguish these requests.

## How

### Control without the original questions

A separate single-token test read only the policy, two replies and the
new question. It removed the temptation to match a previous customer's
wording. It also lost context. The unguarded model chose 22 valid replies
and 14 wrong ones on kite. Across seven previously inspected periods it
proposed 151 correct copies out of 188 possible, and 114 incorrect copies.

The [control log](testdata/kite/direct.csv) includes the separate original
source audits as costs, without using them to filter this raw comparison.
The 462 calls used 95,321 input and 462 generated tokens on local
`qwen3.5:9b` with thinking disabled and temperature zero. They took
452.3 seconds, including 257.8 seconds waiting for admission under host
pressure. No request was retried. Scores and timings are specific to
that workload and host.

### Joint training

The new reader processes one original question, its reply, the policy and
the new question together. The same weights read each candidate separately.
A shared six-layer DeBERTa encoder estimates four quantities for each pair.

- Does the reply fully resolve this new request unchanged?
- Does the customer need to supply another fact?
- Is the answer outside what the policy establishes?
- Did this reply correctly answer the original question?

The model uses independent sigmoid outputs. They need not sum to one.
The [Go decision](pair.go) compares the two applicability scores and
requires support for the winner. A winning reply that fails a check
cannot promote the runner-up. A warning about a missing fact or a refusal
in either reading blocks copying. Agreement on such a warning can select
an action. A conflicting warning leaves the request unresolved. The
checks for changed constraints, competing focus and direction remain.
There is no requirement to reproduce the words of one extracted span.

Training used the older train, calibrate, select, proof, ridge, guard,
field and wave periods. Only the current requests were used. Each of 416
requests was paired with two replies. This is a new development fit.
The original audit remained excluded. The encoder updated its top three
blocks, pooler and four new outputs over four epochs of shuffled batches
of eight. Scores below are decision signals, not calibrated probabilities
of correctness.

### Post-selection checks

We tried nine applicability cutoffs between 0.50 and 0.99 with a 0.25
gap on previously observed data. At 0.90, the pair reader proposed four
correct replies and two wrong replies on kite. One answered a question
about picking up a mat with instructions for returning it. The other
credited the wrong museum donor. Even a high score can reflect a common
subject or a bad archived claim.

For the next test, a separate verification prompt must support the original
reply and a direct prompt must independently choose the same reply. No
second choice is tried on disagreement. See the [frozen thresholds and
stop rules](testdata/grove/plan.md). We explored the score gap and
confirmation thresholds using the earlier examples. The resulting
figures are retrospective. All direct reads are charged, even on a miss.

| Previously inspected period | Valid copies proposed | Wrong copies | Required clarifications found | Required refusals found |
| --- | ---: | ---: | ---: | ---: |
| Tide | 2/29 | 0 | 1/2 | 0/2 |
| Book | 5/28 | 0 | 3/8 | 0/1 |
| Loom | 2/28 | 0 | 0/7 | 0/3 |
| Trail | 1/20 | 0 | 1/3 | 0/2 |
| Kite | 7/27 | 0 | 0/3 | 0/2 |

On kite, five earlier misses became correct proposals and one previous
success was lost. All seven were on ordinary requests. No challenge
request received a proposal. The test therefore fails the coverage and
action requirements even before considering deployment risk.

### New period

The frozen combination failed the [grove screen](testdata/grove/plan.md).
Of 56 requests, four stopped or invalidated their sources before any
read. Among the other 52 there were 25 opportunities. The verifier
proposed one correct copy and zero incorrect copies. It missed 24 valid
reuses, all three required clarifications and all five required refusals.
Only one of 14 family-by-traffic groups met coverage. The sole proposal
was on an ordinary request and was not the first request for that
organization. There were no independent first proposals for the risk
calculation.

Of those 24 misses, the gap between replies blocked 11, applicability
blocked seven, changed quantities blocked two, a changed condition
blocked one, action uncertainty blocked one and the direct vote blocked
two. Removing a check does not establish that the next choice is correct.

The [104 CPU reads](testdata/grove/pairs.csv) used 11,149 unpadded tokens
and 11,602 padded positions. Median time per two-reply batch was 46.0 ms
and p95 was 50.3 ms including admission. Startup was another 1.57 seconds.
Training took 107.2 seconds over 264,600 unpadded tokens, excluding startup.
The [66 Ollama reads](testdata/grove/direct.csv) used 14,209 input and
66 generated tokens and took 66.95 seconds, including 32.94 seconds
waiting for admission. Do not sum different tokenizers. These are reader
measurements on one host. The safety and usefulness screen stopped the
experiment before matched fresh generation, exact replay or any claim of
savings. Production routing remains unchanged.

### Reproduce the decision replay

From the repository root, run the following without a model server.

```sh
go test -count=1 -v -run '^Test(Pair|DirectControl)' ./examples/reuse-qualification/shadow
```

The replay checks case separation, the two blind agent assessments and
the full score tables. The [historical pairs](testdata/kite/pairs.csv)
and [historical control](testdata/kite/direct.csv) cover multiple periods.
Scores refer to each named candidate in source order. In the direct files
an organization row is the archive audit, and a target row is the direct
vote. The columns a, b, y and r retain unconditional probability mass for
the codes used by the confirmation rule. Wait time is part of wall time.
The replay consumes recorded scores, without retraining, inferring new
grades or contacting a provider. No weights ship with Questlock.
