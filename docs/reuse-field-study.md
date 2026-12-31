# Collect human outcomes for a reuse study

## What

`questlock semantic field` joins independent judgments with measured human
effort on the same read-only requests. It runs offline on redacted files.
It cannot enroll users, authenticate people, serve answers or approve a
deployment. The study leaves the existing fresh path and exact replay in
place. The most favorable result is `shadow_only`.

Start with the [independent review exercise](reviewer-onboarding.md)
using fictional cases. For an empty operator queue, check the
[selected outcome receipts](outcomes.md#diagnose-an-empty-review-queue) in the intended scope.

See the [synthetic verifier experiments](../examples/reuse-qualification/shadow/screens.md)
for examples of why both gates matter.

## Why

An answer may satisfy the evidence and still need an expensive edit. A
customer may accept an incorrect answer. Measure correctness, acceptance
and total work separately. A candidate in a private shadow review has no
observed customer acceptance. Describe who actually reviewed each arm.

## How

### Start with an existing broker

An operator can review an actual answer on their own Questlock deployment.
Keep this separate from both the synthetic rehearsal and the paired field
study. For a new, approved task opt into `track_outcome`. Retain the
worker result privately, including the exact text shown to the reviewer,
run ID, task revision and recorded receipt. Keep stopped runs in the cost
cohort. Never repeat an uncertain call to fill missing accounting.

Before asking for a verdict, use [outcome show](outcomes.md#how-to-record-a-review)
on the intended broker and check that the receipt version, last run ID
and output digest match. Record a decision only when explicitly supplied
by the reviewer. Use the reviewed version and a stable event ID. For
unchanged acceptance bind the exact UTF-8 answer bytes to the final
artifact digest. A request for edits is still pending until the actual
edit is recorded. Keep unknown effort missing. Verify the appended event
and version with a second read. Treat conflicts as a stop.

This tests whether real human feedback can be collected. A single verdict
on a fresh answer cannot establish that a different answer was applicable,
that users accept it unchanged or that serving it reduces total work.
Do not backfill the field study from such outcomes. Enroll a new cohort
before collecting the paired evidence below.

### 1. Enroll a deployment before collecting anything

Have the deployment owner document the permitted purpose, participants'
consent, access, retention, deletion deadline, independent review roles,
monitoring and rollback to exact-only. Keep the roster and the link from
random IDs to actual cases in the authorized application. Use a dedicated
private directory outside the repository. Keep both CSVs and hashes private.
Do not export prompts, answers, user IDs, accounts or credentials.

Freeze a policy digest, the time window, inclusion rule, expected count,
source clusters, ordering, cost schedule and cap before looking at results.
Use consecutive new requests. Keep the same exact-repeat policy in both arms.
Hold out entire organizations and evidence lineages from development.
Preserve failures and stops. Stop on revoked permission, incomplete
accounting or drift. Do not replace missing cases, retry uncertain work or
keep checking for a lucky passing sample.

A small pilot can test collection. For the fixed [audit](reuse-audit.md),
14 groups each need at least **561 independent error-free proposals**.
At exactly 20% coverage with independent requests this takes 2,805 first
requests per group, or 39,270 overall. Only the first request per cluster
counts toward the confidence bounds across the entire cohort. Shared
sources and hardware repetitions cannot increase this count. Even that
sample can fail the cost or quality requirements. Document why independent
sampling and a stable distribution are credible. Keep a separate cohort for
each profile. Never pool an easier group into a harder one.

### 2. Record the comparison in the application

Measure the ordinary workflow, including fresh failures, in the authorized
service. On permitted requests only, run the frozen candidate privately,
without serving, indexing its answer as trusted, or changing downstream
state. At collection and review recheck permission, evidence, scope,
instructions and expiry. Retain the exact private packet for review. For a
denied or pending request retain only a stop receipt. Never show it to
reviewers or run a model on it.

Generate the example for a rehearsal. Replace it entirely with the
application's own export for an enrolled study.

```sh
umask 077
questlock semantic field --example > rehearsal.csv
questlock semantic field --input rehearsal.csv --preflight
questlock semantic field --input rehearsal.csv --queue > blind.csv
questlock semantic field --input rehearsal.csv --feedback-template > operator.csv
```

Run `--preflight` on the sealed cohort before allocating human effort. It
counts the potential blind assignments and first-in-cluster proposals by group.
When `review_halted` is true, inspect `accounting` and `drift`. The tool
withholds all review, dispute and operator forms on either stop. A
positive shortfall means that even perfect reviews could not qualify this
sample. Record the shortfall. Never extend or prune the cohort in response
to the result. Zero shortfalls say nothing about quality or cost.

Use the exact header, one unquoted ASCII row per target, LF or CRLF, up to
200,000 rows. IDs are 1–64 lowercase letters, digits, dots, underscores or
hyphens starting with a letter or digit. Use opaque IDs unrelated to the
answer or decision. Durations are integer milliseconds, rounded up, without
leading zeros. Count active human time separately. Predeclare the value of a
machine millisecond relative to a human millisecond and convert operational
costs to the same unit before export. Do not double count waiting time.
Retain latency, queueing, memory, model usage by tokenizer, load, exact
repeats, revisions, expiry, training and indexing records privately. An
aggregate comparison cannot replace those checks.

| Fields | Record |
| --- | --- |
| `study,policy_sha256,population,expected,cap_ms` | Same values on every row. Use an opaque study ID, lowercase 64-hex digest of frozen code, weights, settings and sampling plan, `synthetic` or `observed`, complete row count, and a predeclared positive upper bound per arm including human effort, at most 1,000,000,000. Never clip an overrun. |
| `id,cluster,group` | Unique case ID, stable independent source cluster, family plus `/ordinary` or `/challenge`. Families are `broker_lifecycle`, `incident_handoff`, `onboarding`, `refund_arithmetic`, `release_readiness`, `support_faq` and `museum`. |
| `state,packet_sha256` | Use `current`, `expired`, `revised`, `denied` or `pending`. Unique lowercase SHA-256 of the immutable private record including random nonce, case ID, revision, authorization, current evidence, question, available source questions and answers, and fresh output. For stops hash only a unique content-free stop record. |
| `action` | On current evidence use `A` or `B` for a proposal, `fresh` for fallback after checking or `skip` to bypass verification. Expired or revised records require `skip`. Denied or pending records require `stop`. |
| `fresh_ms,check_ms,extra_ms` | Positive fresh operational cost except zero for stops. Positive measured cost of checking a current request even when skipped, from a private matched measurement. Zero otherwise. Extra policy overhead includes retrieval, indexing, training allocation, failures and operational rework. Do not include the human times entered later. Skips pay fresh plus extra. Checked fallbacks also pay check. Proposals pay check plus extra. Stops pay only extra. |
| `accounting,drift` | Use `complete` or `unresolved`, then `true` or `false` for observed drift. Any unresolved accounting or drift blocks the study. Missing costs cannot be entered as zero. |

#### Grade a generated clarification or refusal

A reply can ask for the wrong detail even when clarification is the right
action. To evaluate the wording, append `,candidate_id` to the cohort
header (version 2). Keep the original header for existing studies. Version
2 accepts two more actions on current requests, `clarify` and `refuse`.

- Generate a second opaque ID for each such action. Use the same random
  format as the original ID, unique across both columns. For every other
  action enter `na`. Never put an arm name or a shared stem in the IDs.
  Keep the combined count of original and additional IDs within 200,000.
  The declared `expected` count still counts requests only.
- Bind both IDs and the exact unedited outputs in the immutable private
  packet before hashing. The original ID selects the fresh reply. The
  second ID selects the proposed clarification or refusal. Serve only
  the assigned response to each reviewer in the private viewer. Include
  the measured generation cost once in the check or extra work.
- The blind queue sorts by receipt and omits the mapping. Use separate
  assignments within each team if recognizing a repeated case would reveal
  a pairing. The software cannot enforce blinding in the private viewer.
  Keep grading independent of business acceptance.

An unresolved hold has no completed response. Preserve it and stop the
study. Never relabel it as fresh, a refusal or a successful resolution.

### 3. Collect independent reviews

Associate each ID and its exported receipt with the private case. Verify the
packet digest before displaying it. The receipt hashes the ordered cohort
digest, a slash and the ID. The cohort digest covers header-free CSV rows
with LF endings. It detects accidental mixing or edits, but provides no
authentication. Keep the two reviewer teams, adjudicators and business operators distinct
across the entire cohort. Verify identities, independence and file custody
separately.

Give two independent human reviewers separate copies of **only** the blind
queue and [offline form](../examples/reuse-qualification/review.html).
Keep decisions, costs, business feedback and other judgments hidden. Each
person opens the HTML locally, supplies an opaque ID, looks up the case in
the approved application, checks its receipt and records three judgments.
Download before closing. A partial download can be reopened by its reviewer.
Use a single assigned reviewer per file or partition by complete rows and
merge under one header in the application.

- `sources_ok` records whether A and B correctly answer their own questions
  in order, using `YY`, `YN`, `NY`, `NN` or `na` for expired or revised records.
- `truth` records which valid answer satisfies **every** requirement unchanged.
  Use `A`, `B`, `either`, `fresh` for another answer, `clarify` for missing
  user facts or `refuse` for unsupported requests.
- `fresh_ok` grades the **one unedited response shown for this ID** as
  `true` or `false`. In version 2 the same column grades each response
  separately. A clarification must ask for the deciding fact. A refusal
  must respect the restriction without disclosing the protected detail.

```sh
questlock semantic field --input rehearsal.csv --first one.csv --second two.csv \
  --disputes > disputed.csv
```

If there are disputed rows, give only that blind queue to a third person.
Collect all their judgments in `tie.csv`. Omit `--tie` when there are none.
If either output is disputed, both IDs require adjudication. The resolved
truth and source judgments must agree across the pair. The two text grades
may differ. Disputes count output rows. Only A and B earn reuse coverage.

### 4. Measure effort and evaluate

Use an independent business operator to assemble `operator.csv`. Present
outputs privately in randomized order without identifying the proposed arm.
Preserve the mapping, receipt and action outside the blind review. Charge
all review and correction time, including rejected attempts. Record
`operator`, `fresh_result` and positive `fresh_human_ms`. For A, B,
`clarify` or `refuse` also
record `candidate_result` and positive `candidate_human_ms`. Leave both
candidate fields empty on fallback because the fresh work is shared.
Use `accepted` for unchanged acceptance, `corrected` for a correction
followed by explicit acceptance, and `rejected` for rejection. An open edit
is incomplete. A corrected or rejected proposal blocks the result.

#### Randomized business review

The [offline example](../examples/reuse-qualification/feedback/main.go)
helps keep the action out of view during a small, single-operator pilot.
Build the command in the repository. Use **separate private workspaces**
for custody and review. Use the synthetic example to rehearse the entire
process before enrolling anyone.

```sh
go build -o ./bin/feedback ./examples/reuse-qualification/feedback
```

The custodian runs the following with the built command on PATH. Replace
`rehearsal.csv` only with an authorized, sealed export. Use a new directory.

```sh
umask 077
feedback prepare rehearsal.csv allocation
```

Keep `allocation/private.key` and `allocation/private.csv` with the
custodian. The latter maps random tickets to a case receipt and an output.
Tie each ticket to the authorized application's exact private revision.
Check permission, drift and the packet digest again before display. Denied
and pending cases have no tickets. A shared fallback has one. A proposal
has two, for the fresh answer and the proposed answer separately.
For a clarification or refusal the private mapping uses the original
ID and action. Resolve that action to the second output in the sealed
packet. Keep the second review ID out of the stopwatch file.

Give the business operator only a copy of `allocation/queue.txt` and
access to an approved viewer that displays one ticket at a time without
the action or arm name. Use an opaque operator alias distinct from all
graders. In the operator's workspace run the following.

```sh
umask 077
feedback review queue.txt operator1 timed.csv
```

For each ticket enter `start` before looking at the work. Enter `pause`
and `resume` around breaks. Finish with `accepted`, `corrected` or
`rejected` under the rules above. Press Return after each command. Count
time spent fixing and accepting edits. Active intervals are summed and
rounded up once per output. A partial session or invalid command stops
collection. Preserve the incomplete file and reconcile missing effort
privately. Never restart to discard an attempt.

The custodian receives the completed file and joins the results in the
original workspace. Use a new filename distinct from the blank template.

```sh
feedback join rehearsal.csv allocation timed.csv measured.csv
```

Pass `measured.csv` as `--feedback` to the final evaluation below.
The join rechecks the cohort, private mapping, order, single operator alias and completeness.
It cannot verify identities, honest timing or what the viewer actually
displayed. A single operator may recognize repeated cases even in random
order. Retain that limitation with the results. A study review does not
establish customer acceptance. Apply the deployment deletion policy to
the key, mapping, queues, tickets, local files and all copies.

#### Existing recorded outcomes

For integrations already using [outcomes](outcomes.md), use one dedicated
task revision per arm and preserve the reviewed version and output digest.
A Go caller can read the human fields without publishing anything.

```go
review, err := store.ReviewedOutcome(ctx, task, version, runID, outputSHA256)
if err != nil {
    return err
}
// Copy review.Result and review.HumanMS to the corresponding arm.
```

The method reads the last run, verifies its output, requires a terminal
human event and sums incremental minutes across the revision. A changed
digest or rewrite prevents unchanged acceptance. Check the version again at
closeout. Reopened work, unknown effort and stale versions require
reconciliation. Keep synthetic practice and private shadow work out of
actual customer acceptance records.

```sh
questlock semantic field --input rehearsal.csv --first one.csv --second two.csv \
  --feedback operator.csv > report.json
```

Read top-level `status` and `reasons`, then `audit.pooled` and `audit.groups`.
A successful command means the report was generated. Null cost per accepted
item means no accepted outcomes. The cost numerator includes failures.
The audit tests per-request savings and safety by group. A lower observed
cost per accepted item is an additional requirement, not a confidence bound
on that ratio. Blind research adjudication is study overhead. Include any
review required for ongoing operation in the deployment cost schedule.
Keep the result private until disclosure is approved. No status enables
production routing.
