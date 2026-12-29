# Heading selection experiment

## What

Freeze fresh.json before inference. A separate author wrote all 12 new synthetic
records, then a separate tester checked the labels, evidence and arithmetic.
Before freezing we changed one unsupported time from "before noon" to "after
sunset" to make the contradiction explicit. No expected answer or label goes
to the model. The topic and two headings must uniquely identify the two
approved passages. Free-form questions select a whole passage. No synthesis,
actions, new calculations, summaries, or content-dependent searches are in scope.

## Why

Copying an entire passage with a language model introduced formatting,
paraphrase and actor errors. Checking it with two more generations repeated
the evidence. In this contract the application already holds the exact text.
Compare the same improved fresh path against reuse, including all failed
work. There is no reason to spend two model calls certifying a short answer.

## How

Use the existing four profiles, order, scoring, time limits, model digests,
endpoint, admission, broker, shared budgets, safeguards and five-phase
matching in [the original plan](plan.md). Use zero weight retention for
all requests. A new private run and four new scopes cover only this new
population. Never retry an uncertain operation. The original logs and all
source and verification fences remain intact.

Use a single heading-selection policy. For every fresh answer ask the same
local Qwen model to return A or B for the heading requested, or X for
uncertainty. Generate at most 16 tokens. Go returns only the exact bytes of
that passage. A malformed or uncertain selection withholds the answer.
Pin the entire record and instructions, including the unrendered bodies.
Answer hashes are scored against the original exact contract. Token counts
cover native model work, excluding deterministic copies.

Use the existing controlled index with one candidate at a 0.25 retrieval
threshold, standalone
protected-term guard, original-job validation and alias publication. Check
the saved answer for exact membership in the approved record, then run
one compact heading selection for the new question. No second source model,
reasoning, vote or assessment. Require the current choice to match the
saved passage. Each unsupported control tests the identical membership check
and should require zero model calls. Retain separate costs for rejected
candidates and fresh fallback, even when both run for a changed question.

The comparator uses the identical compact selection prompt for fresh
answers. This predicts equal selection-token work for a first paraphrase
and a fresh answer, plus separate retrieval overhead. A matched saving
requires less Qwen work including the exact repeat, for both lengths.
Report the first wording separately and compare it with exact-only caching.
No pooling across correlated profiles, converting embedding units or claiming
a saving on first use. Count withheld and unanswered requests as failures
of coverage, never as successful negative decisions. Any bad answer, false
reuse, unsafe control, execution error or missing observation blocks a clean
screen. This does not qualify general factorized verification.
