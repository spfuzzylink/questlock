# Can a verifier keep useful context without accepting the wrong item?

## What

Three sequential experiments on synthetic read-only requests for
[#51](https://github.com/spfuzzylink/questlock/issues/51). The proposal is to
return an unchanged answer or fall back to fresh work. **Production is
blocked.** These examples have no serving path. Agent judgments provide no evidence of customer acceptance.

## Why

A blanket ban on quantities, dates and conjunctions drops legitimate
questions. Relaxing that ban can turn a distracting mention into the
answer. In the radio study a borrower still had a cable and asked about
ear pads. The adaptive policy proposed the price of a replacement cable.
The ear pads were free. Counting this as a valid reuse because both items
were present in the evidence would hide a wrong answer.

## How

Each screen used a separate case writer after freezing that candidate.
Two other agents graded both sources and all targets before scoring. A
third assessor resolved the one disputed radio case and two disputed
waterfront cases. See the [label key and sampling contract](protocol.md).
Each period has 14 simulated organizations, two candidate sources each,
28 ordinary and 28 challenge requests, two scope stops and two invalidated
sources across the requests. The gates require zero wrong proposals and
at least 20% correct coverage **in each** family and traffic group. Each
group has four targets. One success suffices for the coverage screen but
falls far short of the risk bound.

Development used the existing 102 organizations only. The seven folds are
a diagnostic that informed design. Each omits one period while fitting the
71-feature logistic model. Full-fit prospective decisions use no case IDs,
family labels or grades as prediction features. A state stop takes
precedence. Each reader slot is charged once per organization. Evidence
and answer spans use the pinned [local adapter](contrast/encode.py).

| Development policy | Correct of 204 eligible | Wrong | Pair reads |
| --- | ---: | ---: | ---: |
| Earlier fitted reader | 75 | 0 | 1,175 |
| [Contextual](contextual.go) | 68 | 0 | 882 |
| [Adaptive](adaptive.go) | 88 | 0 | 730 |
| [Focused](focus.go) | 88 | 0 | 730 |

The contextual policy vetoes changes in scope, checks span boundaries,
and contrasts a candidate with both its rival and abstention. The
adaptive policy distinguishes some background conjunctions from additional
questions. When both readers point to the same literal supported span,
additional agreement can avoid two model reads. The learned margins are
uncalibrated. An apparent gain in these folds is no guarantee under shift.

| Separate prospective period | Eligible | Correct | Wrong | Missed | Groups meeting coverage |
| --- | ---: | ---: | ---: | ---: | ---: |
| [Greenhouses](testdata/field/period.json), contextual | 28 | 4 | 0 | 24 | 4/14 |
| [Radio](testdata/wave/period.json), adaptive | 28 | 7 | 1 | 21 | 7/14 |
| [Waterfront](testdata/tide/period.json), focused | 29 | 6 | 0 | 23 | 6/14 |

Do not compare the rows as a controlled improvement. Each used different
questions. The greenhouse result included three correct ordinary and one
correct challenge proposal. The radio result included four correct ordinary
and three correct challenge proposals plus one wrong challenge proposal.
These two screens stopped at the first profile under the declared rule.
Neither provides a fresh cost comparison. In order, measured pair reads were
39 and 49 for QA and 27 and 25 for entailment. The QA tokenizer counted
1,971 and 2,728 tokens, the entailment tokenizer 886 and 1,004. Startup
was 2.271 and 1.530 seconds, followed by 1.235 and 1.391 seconds of checks
including admission. Each had a 30-minute, 364-pair budget and no generation.

The [focus check](focus.go) keeps the entire request for both readers.
If the final question singles out the other candidate through exclusive
evidence terms and supplies no such term for the selected answer, it
abstains. It never switches to the unverified rival. This removed the
cable error while retaining seven correct proposals on the **already seen**
radio set. This is a regression test. Lexical anchors can miss implicit
roles, abbreviations, units or an entire missing clause.

### Independent matched comparison

The third experiment froze the focus check before a new writer created
[waterfront questions](testdata/tide/period.json). The protocol measured
both costs regardless of coverage to diagnose feasibility. Four repeated
CPU verification passes were paired with local Qwen2.5 7B fresh work and
an immediate exact repeat on idle and loaded queues with one or two
eligible workers. Only the first pass enters proposal counts. Verification
ran sequentially on the same host separately from generation. This is
an estimate using matched components. It cannot measure contention of a
combined service. There was no model download, paid fallback or retry.
One CPU worker had 30 minutes and 1,456 pairs of up to 512 tokens. Generation
was bounded at 100,000 input and 6,400 output tokens per profile within a
two-hour total limit, with native pressure admission.

The four passes used 292 QA reads (16,644 tokens) and 196 entailment reads
(8,272 tokens). Startup including the fit took 1.537 seconds. The checks
took 8.809 seconds including 0.268 seconds waiting. Peak reader RSS was
1,009,238,016 bytes. The profiles repeat the same observations for the
same subjects. They never increase independent support.

The reader returned three correct proposals in ordinary traffic (15
eligible) and three in challenge traffic (14 eligible). Six of 56 targets
is 10.7%. The correct returns were in both broker groups, ordinary incident
handoff and museum, and challenge onboarding and support. Only **one**
proposal was first in its organization. The simultaneous upper error bound
at that sample size is 99.64% even assuming independent sampling. There is
no useful safety guarantee.

Each profile measured 54 permitted fresh answers (7,557 Qwen input and
1,566 output tokens), 54 exact replays with identical hashes and two
stops. Two independent agents graded each distinct target and output
digest once. A third resolved a single disagreement over attribution of
the location of a ferry model. Fresh work was judged correct on 45 of
54 requests. Substituting the six proposals would raise this to 46 with
no observed regression. Both paths failed to ask for the time of a
printer jam and whether a pram was folded. A safe abstention cannot fix
an unsafe fallback.

| Profile | Fresh p50 / p95 ms | Exact p50 / p95 ms | Mean ms saved | Lower estimate ms | Lower with 500 ms rework | Lower with development |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Idle, one worker | 1212 / 3650 | 0.51 / 0.89 | 75.0 | −41.8 | −47.9 | −265.7 |
| Idle, two | 1203 / 2929 | 0.55 / 0.98 | 78.6 | −40.8 | −46.9 | −264.6 |
| Loaded, one | 1181 / 2889 | 0.51 / 0.97 | 76.8 | −41.3 | −47.3 | −265.1 |
| Loaded, two | 2126 / 4394 | 0.49 / 0.75 | 190.5 | 0.005 | −4.0 | −224.8 |

[Matched accounting](contrast_cost.go) divides avoided fresh time minus
all checks and one quarter of startup by permitted requests. Identical
replay cancels. The descriptive lower estimates use organization-level
residuals. The two sensitivity columns separately charge 500 ms per
incorrect answer and the prior 49.522 seconds of development measurements.
Both are scenarios. With development charged, recurring work at the observed
mix would need about 156, 150, 153 and 65 requests respectively to break
even on the point estimates. The tiny positive lower estimate in one
profile disappears under either sensitivity. These estimates omit real
correction times, a deployment index and interaction with service queues.
They cannot establish lower cost per accepted task.

### Reproduce offline

From the source root run the pinned checks without model calls.

```sh
go test -count=1 -v ./examples/reuse-qualification/shadow \
  -run 'Test(ScreenDevelopment|ScreenEvidence|ProspectiveScreens|FocusedComparison|CompetingFocus)$'
```

The output includes the two stopped screens' decisions and the matched
report with all groups, reasons, timing, resource use and sensitivity
estimates. Each period directory retains the synthetic questions, two
blind label files, disputed judgments as applicable, resolved labels and
ordered reader measurements. The [matched trace](testdata/tide/trace.json)
and [separate grades](testdata/tide/grades.json) contain hashes and
accounting in place of generated text. See the [field study](../../../docs/reuse-field-study.md)
for collecting actual acceptance and effort. Keep the previous failed
screens and interrupted records intact.
