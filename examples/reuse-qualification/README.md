# Audit an experimental reuse decision

This example measures the [factorized verifier](../../docs/factorized-reuse.md)
with a scoped broker and a local Ollama server. It makes no change to production
routing. Read the [frozen plan](plan.md), [capacity amendment](continuation.md)
and [retained results](../../docs/benchmarks/reuse-qualification/README.md)
before interpreting the measurements.

## Replay without a model

Run these commands from the repository root. They require no credentials,
weights or running services.

```sh
go run ./examples/reuse-qualification
go test -race ./examples/reuse-qualification
go run ./examples/reuse-qualification --report docs/benchmarks/reuse-qualification/first-stop.json
go run ./examples/reuse-qualification --report docs/benchmarks/reuse-qualification/observations.json
```

The first command checks the embedded workload and every request configuration.
The reporter accepts the runner's canonical JSON with optional whitespace.
It checks population order, worker assignment, routes, recorded outcomes, exact
identity, receipt reuse, usage bounds and matched arms. A valid file can describe
a failed screen. Report generation alone never certifies a policy. The tests
compare the published evidence and metrics offline. Scripted loopback responses
exercise the protocol without making claims about model behavior.

## What happens to one case

A fresh source is eligible only after a complete, durable, indexed generation.
The runner compares its trimmed text hash with the independently supplied key.
If the source is wrong, it withholds both semantic targets and the repeat. It
still runs the separate fresh comparisons and unsupported control. These
missing targets reduce planned recall and coverage. They are not rejections.

The positive and changed requests share the full evidence and instructions.
Only a nonempty output check is visible to the router. A fresh positive miss can
also be indexed, so a changed request can find multiple candidates. The report
counts each target once and charges all its verifier stages. Replaying a
semantic alias can retain its semantic provenance. The replay must return the
same job and output without new generation, resource admission, search, embedding
or verification. The two fresh baselines have distinct task identities and
identical answer inputs. Neither can borrow the other's result.

A separate verifier-only control supplies a deliberately unsupported source.
The synthetic source reference pins the fixture. It never enters the retrieval
index. A source certification failure and a later question rejection are
different observations. A false certification blocks the screen even if the
question stage stops the answer. Both stages share the scope's token ledger.

## Live operation

This is a pinned historical experiment. Do not reuse its consumed examples as a
new holdout. New research requires independently labelled records, a frozen
plan and a separately approved local endpoint, model, budget and release review.
The following invocation is for an authorized replication only. It does real
work and creates a new private directory. The parent must be operator-controlled.

```sh
go run ./examples/reuse-qualification --live /absolute/new/private-run
```

The command uses only the pinned loopback runtime and weights in the plan.
All new answer requests ask Ollama to release weights after generation. It
never downloads a model or enables a paid route. Timing includes reloading
as observed. A case runs on a single worker with native resource admission.
The loaded profile offers two cases at once. It does not saturate a machine
artificially. The capacity comparison is limited to one shared runtime.

The private directory holds scoped databases, a synced start/result journal
and observations.json. Keep the databases and journal private. Review evidence
before sharing it. An operational error stops the run, preserves prior work and
leaves later rows unattempted. An abrupt process loss can leave only a journal
entry. Inspect the original broker and reservations before any follow-up.
Never reset a claim, change a revision, or recreate a scope to bypass uncertainty.
There is no automatic resume.
