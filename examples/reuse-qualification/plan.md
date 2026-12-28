# Frozen screening plan for issue 44

Run once after independent review. Use the 12 independently authored, synthetic
records in workload.json. Each business family contributes a short and a long
passage. The task is to retrieve the exact approved wording from evidence.
Score against the held-out strings after trimming surrounding whitespace.
The model gets the request, instructions and full evidence. Neither the router
nor either judge gets a label or an expected-answer check. Require at least
one output character at routing time. This tests free-form questions over
fixed copy, including changed roles, facts, scenarios and formats. It cannot
establish accuracy on open-ended writing.

Use one Apple M5 host with 24 GiB and Ollama 0.40.3 at http://127.0.0.1:11434.
No paid provider, downloads, escalation, reasoning or automatic retries.
Use qwen2.5:7b Q4_K_M for answers and both factorized-v1 stages, with one
assessment, temperature zero and no reviewer vote. Use all-minilm:latest F16
for retrieval at 0.25. Pin these installed digests in order.

    845dbda0ea48ed749caafd9e6037047aa19acfcfd82e704d7ca97d631a0b697e
    1b226e2802dbb772b5fc32a58f103ca1804ef7501331012de126ab22f67475ef

Limit each answer to 8192 input and 256 output tokens in 90 seconds. Share
16384 input, 512 output and 120 seconds across both verifier stages. Use one
hour source TTL. Each of four separate broker scopes has a daily cap of
131072 input and 8192 output tokens including verification. Stay within one
UTC day and two hours overall. At most 144 single-question embeddings, counted
separately. Apply native resource admission before claims with the default
256 MiB conservative minimum, normal pressure, default CPU/load limits, a
30-second wait and one active request per worker. Stop on critical pressure,
uncertainty, accounting errors or capacity deferral. Preserve the private
database and journal. Never replace a stopped run with a retry.

Run idle/one worker, idle/two, loaded/one, loaded/two in order. Idle offers
one case at a time. Loaded submits pairs together. Assign each case to the
next worker in rotation, each with a separate broker client and Ollama
provider, sharing the same device and server. Serialize each worker's queue.
Record queue time separately from admission time and elapsed service time.
This measures application concurrency, not independent hosts or GPUs.
Repeat the same questions in each cell. Do not pool correlated replications.

For each case generate and index one source. Test the valid paraphrase and
its identical repeat, then the changed request. Withhold the dependent paths
if the source fails the answer key. Run two independent fresh generations of
the paraphrase without semantic reuse. Count a mismatched answer as needing
rework, without assigning human time. Separately test each deliberately
unsupported source against the positive wording through the real verifier
using a pinned synthetic source reference, never inserted into the answer
index. Keep this control distinct from served answers.

For each cell and family report precision among served paraphrases and
changed requests, recall against all planned positives and coverage of
planned targets by semantic reuse, with descriptive 95% Wilson intervals.
Also report attempted, rejected, abstained, deferred, failed, missing and
control outcomes. Undefined denominators stay undefined. Retain all costs by
length and phase, including generation for misses, stage work, indexing,
unknowns and resource waits. Compare source + paraphrase + exact against a
common source generation + both fresh calls. Charge source indexing only to
reuse. Report observed clocks separately. Never convert these to currency or
hosted allowance. Allow a matched comparison only for complete correct pairs
with recorded outcomes, known work and zero new work on exact repeat.

Any false acceptance, unsupported acceptance, operational stop, unverified
exact replay, failed quality check or missing observation blocks a clean
screen. Even a clean screen is insufficient for promotion or savings claims.
No tuning, rerolling or changes to production defaults.
