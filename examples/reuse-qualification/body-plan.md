# Free-form verification with passage bodies

## What

Evaluate one new question-equivalence policy against efficient fresh selection
and ordinary exact replay. Users ask natural-language questions over three
trusted texts. All three bodies matter. There are no headings, approved
question lists or model-visible labels for correctness. One agent writes
the 12 synthetic records and another reviews every label before inference.
Keep both earlier populations and all unfinished work separate.

Each of the six business families has short and long texts. For each record
there is a source request, an equivalent paraphrase, a changed request, an
ambiguous request and an unsupported request. The last two require a decline.
The changed request needs a different approved answer because of a changed
fact, role, scenario or format. A separate corrupted answer must fail exact
membership. The policy must work without access to any of these labels.

## Why

Checking a response cannot justify its cost simply by avoiding another fresh
generation. Measure the first paraphrase and the entire mix, including all
unsuccessful work and correct declines. The comparator also gets exact reuse.
Keep first-use verification and final answer quality separate.

## How

- Use the model and embedding digests, local endpoint, versions, four isolated
  scopes, resource admission, one-hour reuse limit, worker rotation, workload
  order and stop rules in [the original plan](plan.md). Use immediate weight
  release, no thinking, temperature zero and no paid path. Limit each call
  to 8,192 input and 16 output tokens with a 90-second generation timeout.
  Each scope has 131,072 input and 8,192 output tokens. The four profiles
  share a two-hour wall limit in one UTC day. At most 240 single-question
  embeddings are planned, below the 288 authorized ceiling.
- Fresh generation sees the question and three complete approved texts with
  A/B/C identifiers. Choose the sole matching text or X if ambiguous,
  unsupported or uncertain. Go returns the chosen body byte for byte.
  Malformed answers are errors of quality, never correct declines. Bind all
  texts and policy settings to request identity.
- In the experimental arm, use the controlled index with a single nearest
  candidate at similarity 0.25, existing protected-term checks, original-job
  provenance, scope and expiry. Require the cached text to be a complete
  approved body. Ask the local model whether the two natural-language
  requests unambiguously require the same answer in both directions.
  Use only the questions, with no expected answer or candidate hint.
  An explicit yes permits reuse. Disagreement or uncertainty takes the full
  fresh path. Charge both calls. A false positive is still a failure even
  if the fallback would have been wrong too.
- Each cell runs the source, paraphrase, its exact repeat, changed,
  ambiguous and unsupported questions. Compare against fresh selection for
  the paraphrase, its actual exact repeat, and independent fresh choices
  for each of the other three questions. Share the measured source
  generation across comparisons. Only the experimental arm pays for
  indexing and retrieval. Corrupted source controls use the same exact
  membership predicate. Withhold dependent routing when the initial source
  misses the answer key, while retaining all comparator work and controls.
- Retain every row, service and admission time, queue, embedding receipt,
  fallback, known and unknown usage, failure and missing target. Report
  semantic precision, recall and coverage with descriptive Wilson 95%
  intervals by family. Do not pool the four correlated repetitions.
  Separate Qwen input/output and MiniLM input without monetary conversion.
- Block promotion on any incorrect source, unsafe answer, missed required
  decline, false reuse, corrupt source acceptance, failed replay, accounting
  gap or missing observation. Compare only complete, correct, known-cost
  pairs. Require reduced Qwen input with no output increase for both lengths
  on first paraphrases and across the full mix, separately reporting retrieval
  work. A limited synthetic result cannot establish open-ended correctness,
  general savings or automatic deployment. Keep broader verification opt-in.
