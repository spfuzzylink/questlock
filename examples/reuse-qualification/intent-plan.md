# A lossless question key for passage selection

## What

The [body trial](../../docs/benchmarks/reuse-qualification/body.md) found
that a semantic yes/no vote could cost more and both paths guessed missing
facts. Test a different policy for free-form questions inside one known,
read-only business topic. Do not promote the unrestricted verifier. A
successful trial can justify only the tested contract.

Have one independent author supply 12 new topics with three unheaded
passages each, a short and long record per prior family. Before any
questions are written, they supply the topic vocabulary, distinguishing
concepts and their synonyms, independently of the passage order. Concepts
name facts, roles, situations or formats. No answer pointers, approved
questions, target keys, per-question facts or headings. A different author
writes and labels held-out requests after the vocabulary is frozen. Include
paraphrases, changed requests, ambiguous and unsupported requests plus
corrupted-source controls. Do not tailor the vocabulary to a scored request.
Exclude all three earlier populations. Retain every result.

## Why

For an application where one distinction determines which instructions to
return, the request can be compiled into a canonical question before any
model call. Parse the entire input against reviewed concepts, topic words
and a fixed request grammar. Withhold unknown content, ambiguity, conflicting
concepts and unsupported restrictions. A verified key must contain exactly
one decisive concept. The topic owner must certify that this distinction is
sufficient, including role, facts, scenario and output constraints. Free text
outside that contract has no such guarantee.

Equal keys feed exactly the same broker request under the same scoped
evidence, policy, runtime and budget. The model still selects from the full
body text on a new key. Bind the vocabulary and all bodies to identity. A
change of meaning must never replay the previous answer. Use the existing
exact lookup, one-hour TTL, ownership and unknown-work accounting. Require
real replay or report the miss. No semantic index, token-generating verifier
or embedding. Measure the additional preprocessing and any rework. A key
cannot prove the original answer correct.

## How

- Freeze the policy before questions, run once after independent review.
  Use the pinned runtime, endpoint, model and weight digest in plan.md.
  Qwen 2.5 7B Q4_K_M, temperature zero, no thinking, immediate weight
  release, 8,192 input and 16 output tokens per call. No paid fallback.
  Each of four new worker scopes gets 131,072 input and 8,192 output
  tokens. Two hours total on one UTC day. No live retries. Require native
  normal pressure and the same capacity limits, allowing up to 180 seconds
  for admission before claiming. Preserve interrupted and unknown outcomes.
- Use the same two idle and two loaded profiles and worker rotation as the
  body trial. Record queue, service and admission time, generation usage,
  refusals, failures, quality and missing rows separately. One machine,
  correlated repeats. Do not claim cluster throughput or general savings.
- Use the same exact selection prompt, guarded interpretation and model on
  both arms. Both pay for the same measured source and get actual exact
  replay. Only the treatment can use the canonical key across different raw
  questions. The comparator caches by exact wording. Bill changed requests,
  all nonanswers and every fallback. Compare first paraphrase and whole mix
  for each length. Report vocabulary preparation separately. Consider direct
  deterministic selection where a business already maintains a mapping to
  answers. No claim against a zero-model lookup.
- Require every planned row, both exact repeats, zero incorrect answers,
  false reuses, missed declines, unsafe controls or unknown charges, and at
  least 10 of 12 verified paraphrase hits in each profile. Require lower
  Qwen input with no higher output on both cohorts and lengths. Report
  precision, recall, coverage and descriptive Wilson 95% intervals per
  family. Include an additional independent adversarial screen of at least
  60 distinct negatives, counting no repeated profiles as new cases. One
  unsafe acceptance blocks promotion. This convenience sample does not
  establish a population error bound. An independent tester and release
  controller must review the whole result.
