# Capacity follow-through, declared before rescheduling

The first run at `1318f74` stopped after one correct indexed source and one
recorded pre-claim capacity deferral. The deferred request did no model or
embedding work. No semantic decision or new label informed this amendment.
Keep that failed screen, its journal, scope and database. Its evidence digest
is `4100998fa0de04cf2de7905050ccd8e0339bf47db6da6e2632734589c53c232d`.
The [original plan](plan.md) remains frozen.

Ollama kept the 5 GB answer model resident after the first generation. Memory
pressure rose to high during the 30-second wait. For untouched cases request
immediate release after every generation using keep_alive zero, as the verifier
already does. Do this equally for both answer arms. No change to model,
prompts, scoring, admission thresholds, capacity waits or reviewer settings.
The application still has to pass native admission. Do not force capacity.

For the already indexed case only, leave its request identities intact.
Use the original broker and scope, carry its completed source forward once
and reschedule **only** the proven pre-claim deferral. After a completed fresh
generation on this first serial case, release the benchmark's own local model
before proceeding, using Ollama's empty unload request. Do not unload any
other weights. Never repeat completed generation or retry an unknown outcome.
Stop again on any deferral or uncertainty. Preserve the first deferral and
its latency separately. Continue within the original UTC day, absolute
two-hour deadline and four original scope budgets, with at most 143 further
embeddings. No new quota. Verify the retained source is still an exact hit,
with its original fingerprint, response and expiry, before continuing.

Record the completion series separately from the stopped screen. Its first
cell includes the carried source, excludes downtime and the earlier deferral,
and is not a clean uninterrupted timing comparison. Report all 336 planned
observations, including anything still unattempted. An operational stop
remains a blocker even if a later series finishes. Do not promote reuse.
