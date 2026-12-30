# Sequential verification • prospective screen for #51

## What

Can two small local readers and a sequence of vetoes beat fresh generation on
previously unseen questions? This is an isolated, read-only shadow experiment.
No new trusted sources, routing changes, retries or production qualification.

## Why

A generative judge previously cost more than fresh generation. Related
questions can reverse roles. A compact reader can also point both questions
to the same wrong person. Require multiple signals and pay for later checks
only while a candidate remains possible.

## How

Freeze [the decision](../contrast_model.go) before asking a separate writer
for a new synthetic period, with SHA-256
`a277c4b5e288882273d85b1f4d298a0f9c9607830e5371d8e24233b92b3ab868`.
The four earlier partitions plus novel, hold and final are all development
data now. No fresh text or grades for selecting an operating point. Test all
prior examples at 0, .001, .01, .05, .07, .1, .25, .5, .8, .9. Freeze .05,
the first development floor with no wrong proposals, for one fresh test.
These exploratory screens are not confidence guarantees. No optional stopping.

Use the original [design and gates](../protocol.md), including all seven
families, short and long answers, all changes and two traffic classes. Hold
out all 14 new organizations, topics, questions and evidence. Two independent
agent sessions label both sources and all four targets. A third adjudicates
disagreements before scoring. Separately grade distinct fresh answers blind
to predictions. Preserve blocked and failed observations. Agent labels and
synthetic organizations cannot establish independent deployment support.

Compute a joint maximum over ordered start/end logits on the complete context,
against the no-answer logit. Original and target must both prefer the same
non-null evidence interval. Take the minimum of the two binary softmax margins
and the directional question entailment score. Reject changed constraints,
insufficient support and competing passes. For nonliteral support also demand
strong evidence entailment and stable non-null extraction from the answer.
These neural checks can err. The heuristic constraint veto is incomplete.
Defer to fresh generation on misses, including requests needing clarification.
Never pass denied, pending, revised or expired records to the target reader.

Use the original pinned Qwen fresh arm and actual exact replay in each of
idle/one, idle/two, paired-load/one and paired-load/two. The CPU verifier
runs separately, sequentially, once per case per profile with a private
process, per-case admission and no persistent cache across cases. Charge wall
time from admission through the last decision, including skips, tokenization,
source checks, model execution, misses and local IPC. Split one cold start
across 56 case runs. No training or retrieval index. Retain the development
cost separately. Compare always fresh, eager development reads and sequential
verification. Use service milliseconds as a local proxy because the prior
Qwen/MiniLM price has no price for these readers. Keep model tokens separate.
Use identical measured misses and exact repeats, no queue savings. Add 0,
500 and 5000 ms per failure in sensitivity analysis. Report the 14-cluster
one-sided descriptive t lower estimate per profile. Positive at all penalties,
no regressions, no unsafe return, no missed clarification, at least 20% in
each family/traffic cell and a 1% simultaneous conditional risk ceiling still
apply. No claim about deployment costs, independence, human acceptance or
production savings without evidence from the intended population.
