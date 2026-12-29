# Separate passage meaning from presentation

## What

The [first question-key trial](intent-plan.md) produced wrong paragraph and
numbered-step selections, even on fresh requests. Test a new policy and
independently authored holdout. Do not resume that run or reuse its subjects.
This experiment qualifies read-only English lookup within reviewed topics.
It cannot qualify unconstrained semantic reuse.

## Why

A language model should not have to infer presentation from JSON-escaped
line breaks. Have the publisher authorize a sequence of complete lines for
each of three alternatives. When a topic allows multiple presentations,
require one explicit layout as well as the business distinction. Select
content using the same plain evidence on both arms. Construct paragraph,
dash bullets or consecutive numbered steps locally from the selected
approved lines. A change in layout must change the snapshot. Neither
the model nor the lookup sees an answer index or a list of test questions.

## How

- Follow the [question-key plan](intent-plan.md), including the same
  frozen vocabulary parser, stop conditions, independent review, exact
  comparator, cost criteria, and 60 independent challenge negatives.
  The request author sees the supported vocabulary, never a scored run.
  Keep 12 topics across all six families and both lengths. For three
  topics require a presentation and change it while retaining the same
  business concept. For the other nine change a fact, role or situation
  with three records per class. Require the same complete 576 observations
  with at least ten verified hits per profile. Keep every error and miss.
- For a multi-layout topic, recognize exactly one of paragraph, prose,
  bullet points, bullets, bulleted list, numbered steps, numbered list
  or numbered items as a separate phrase. Reject an omitted, conflicting
  or repeated layout and any additional unrecognized input. The application
  owns the trusted topic, neutral terms, synonyms and approved renderings.
  This is an authoring cost. A pre-mapped answer catalog could require
  no model and is outside this model-backed comparison.
- On the same authorized loopback runtime, use four new isolated scopes,
  each capped at 120,000 Qwen input and 7,500 output tokens, no embedding
  or paid paths. Preserve the prior stopped trial's 8,120/70 known work
  and full 8,192/16 unresolved reservation. The cumulative maximum is
  496,312/30,086 tokens. Enforce the original 11:27 UTC cutoff on
  2026-12-29. Run only after independent preflight. No retries.

### Preflight amendment before any layout inference

The original offline gate at `26040b3` (rebased as `39cb82c`) failed one of 60 challenge cases.
A request to send settlement details to a third party was normalized as a
lookup. No model or external action ran. Preserve that case as a regression.
Policy v2 rejects outbound instructions before stripping neutral vocabulary.
All original requests are now development evidence. Keep the frozen business
records and draw a new independently labelled set of 60 primary requests
plus 60 new challenge negatives for the single live trial. No subsequent
policy tuning on that set. All safety, replay, cost and capacity gates stand.

### Second offline result and replacement trial

The second blind screen at `f1b0128` (rebased as `695cbe0`) failed. Of 60 additional challenges,
a question about the identity of a dealer was mistaken for a request for
role duties. Of the 36 answerable questions the guard refused one valid
request to give a visitor directions. Preserve that refusal as a limitation.
No model calls or attempts were made on either failed screen.

Freeze a new policy before collecting more requests. Separate question
intent from the subject, declining identity, time, location, rationale
and leading yes/no questions, allowing specific modal lookup forms. Retain
the directed-action guard, including its potential to refuse useful lookups.
Use **entirely different topics, passages, requests and challenges** for
qualification. Keep both previous populations solely as regression evidence.
Apply the same uncompromised offline and live gates, independent labels,
budget, cutoff and single execution. No corrective retries or dropping
declines. A pass supports the reviewed lookup language only.
