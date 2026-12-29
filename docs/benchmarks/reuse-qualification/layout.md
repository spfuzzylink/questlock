# A correct replay can still leave a changed question unanswered

## What

**This screen failed.** A florist's policy provided a $4 refund plus a $2
lettering charge when a greeting card was missing. Both model paths
declined the request “Which credit amount applies to an omitted greeting
card?” even though the exact $6 credit was present. The guard recognized
the request. The selector returned a decline. The observations establish
where the failure occurred, not the model's internal reason.

All four profiles had the same results. Each returned 12 correct paraphrases
by exact identity, replayed both sets of 12 exact repeats, correctly
declined all 24 ambiguous or unsupported requests on each arm and rejected
all 12 corrupted sources. Each arm answered 11 of 12 changes correctly.
One distinct miss produced two rework rows per profile. Repeats do not
create additional independent examples.

The first paraphrase including source cost 2,844/24 Qwen input/output
tokens with question keys versus 5,688/48 with exact wording. Across the
whole mix, measured totals were 5,689/48 and 8,533/72 respectively in
each profile. **No whole-task win is claimed.** The short comparison
was incomplete on quality. No human rework time was measured. Physical
usage across all profiles was 45,512/384. The [report](layout-report.md)
gives per-family intervals, timing, and every failed comparison. All
[576 observations](layout-observations.json) matched terminal journal rows.
See the [separate bound-subject study](bound.md) for the subsequent work.

## Why the design changed

In [#44](https://github.com/spfuzzylink/questlock/issues/44), asking the
model to copy approved text introduced wording errors. Verifying a new
question could cost more than fresh selection. The [two-heading study](selector.md)
fixed the copy step for a narrow case. The first [body study](body.md)
still guessed missing facts and needed fresh selection after paying for
verification. We kept the failed results, including both partial idle
profiles, the pending work and the unattempted loaded profiles.

We therefore moved **the decision to reuse ahead of generation**. A topic
owner reviews which words can vary without changing the question and which
one distinction determines the answer. All words have to be recognized.
A changed role, fact or scenario changes the request. Missing or conflicting
information withholds the request. The local model still has to choose the
right full text for a new key. Once the choice is recorded, ordinary exact
lookup can serve it across different phrasings. There is no token-generating
verifier and no separate retrieval model.

### Earlier attempts that informed the design

1. The [initial question-key trial](../../../examples/reuse-qualification/intent-plan.md)
   stopped during the first idle profile. Of 10 source choices, two confused
   a paragraph with numbered steps. On each, the fresh alternative and its
   exact repeat carried the same error. Six completed outcomes were wrong.
   The [retained observations](intent-interrupted.json) include 101 completed
   rows (nine controls), ten withheld rows and one started change without
   a terminal receipt. The remaining 464 were unattempted. We counted
   35 calls with 8,120 Qwen input and 70 output tokens and kept an additional
   8,192/16 reservation for the unresolved call. The run was never resumed.
2. We separated presentation from meaning. The publisher approves a sequence
   of complete lines and its renderings. Go applies the chosen layout and
   binds it to the exact snapshot. In the [first offline screen](../../../examples/reuse-qualification/layout.json)
   one of 60 challenges passed incorrectly. A request to send details to a
   trader looked like a lookup. No message or model request was issued.
3. An outbound-action guard stopped that mistake. In the
   [next blind screen](../../../examples/reuse-qualification/layout-fresh.json)
   one of 60 challenges still passed incorrectly. Asking who the dealer
   was looked like a request for duties. A valid request to give a visitor
   directions was also refused. That refusal remains a known limitation.
   The next policy checks question form separately. Both failed screens
   remain regression tests, excluded from the final holdout.

## How to read the comparison

- The [frozen plan](../../../examples/reuse-qualification/layout-plan.md)
  uses new [topics and bodies](../../../examples/reuse-qualification/lookup-topics.json).
  A separate agent wrote the [questions and labels](../../../examples/reuse-qualification/lookup.json)
  after the records and parser were frozen. The record author cross-checked
  24 positions, three layout changes and the required declines before live
  inference. No human acceptance study was performed.
- There are 12 synthetic topics across six families. Each family contributes
  one short record (18–21 words per choice) and one long record (51–57).
  Three changes each affect a fact, a role, a scenario or a presentation.
  A separate offline screen declined 60 distinct challenge requests.
  These are purpose-written examples within a known vocabulary. One refusal
  outside the measured set is the postal alias “mail delivery” because
  “mail” can be an action. Test new vocabulary in context.
- Each profile runs the same 12 topics on a single Apple M5 with 24 GiB,
  Ollama 0.40.3 and Qwen 2.5 7B Q4_K_M. One or two eligible workers share
  that runtime. Idle offers one case at a time, loaded offers pairs.
  Temperature is zero, thinking disabled and weights released after each
  generation. No paid fallback, verifier, embedding calls or automatic
  retries. The [original plan](../../../examples/reuse-qualification/plan.md)
  pins model digests. The [runner](../../../examples/reuse-qualification/live.go)
  enforces the cumulative cutoff and separate scoped ledgers.
- Both arms have the same grammar, prompt, model, admission policy and
  one-hour exact replay. Only the cache identity differs. The comparator
  includes the original wording in task identity. We observed one common
  first selection, charged once in each comparison. Each arm then gets
  a paraphrase, exact repeat, change, ambiguous question and unsupported
  question. One separate corrupted-source check per topic tests membership.
  Each profile therefore has 144 observations. This short run does not
  measure expiry frequency. An expired or changed snapshot can require
  another selection.
- Queue time precedes service. Service includes admission and preparation,
  excludes runtime metadata checks and can overlap between workers. Wall
  time covers the combined trial in each profile. It is not a latency
  comparison between independent deployments.
- Authoring is real work. The 12 topics use 36 concept names, 72 aliases,
  149 topic-term entries and 36 reviewed bodies. Preparation timing excludes
  creating, reviewing and compiling this vocabulary. A team that already
  maps authoritative facts to text can use [approved replies](../../../examples/approved-replies/README.md)
  with zero model calls. No advantage over such a map was tested.
- The grammar cannot establish arbitrary meaning, identity, permissions or
  the truth of a user assertion. A bad initial choice can be reused. Use
  only inside a trusted read-only topic with authorized alternatives and
  one sufficient distinction. Ask for clarification or hand off on refusal.
  The [integration guide](../../../examples/approved-replies/questions.md)
  describes scope, revisions and presentation. General semantic verification
  remains experimental.

### Reproduce the audit offline

Run from a full source checkout. The live sample is consumed. Keep earlier
unresolved work fenced. Never use a new identity to retry an unknown claim.

```sh
go test -race ./questions ./examples/reuse-qualification/...
go run ./examples/reuse-qualification --layout-report docs/benchmarks/reuse-qualification/layout-observations.json
```

The live executable was built from `ae6df2e6164195ba5e083a1c61c9a69a7f740773`.
The tests pin the evidence, check assignments, costs, declines and exact
job identities, and reconstruct the report. The retained data excludes
private databases and raw journals.
