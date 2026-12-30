# Audit an experimental reuse decision

See the [open-ended shadow study](shadow/README.md) for the frozen splits,
offline scorer and held-out failures on unseen questions. Three additional
prospective screens examine [early exits](../../docs/benchmarks/reuse-qualification/contrast/README.md),
[a fitted decision rule](../../docs/benchmarks/reuse-qualification/ridge/README.md)
and [conflicting qualifiers](../../docs/benchmarks/reuse-qualification/guard/README.md).
The reports replay offline in Go. No study enables answer serving.

This example measures the [factorized verifier](../../docs/factorized-reuse.md), a
[heading selection policy](selector-plan.md), a [body-dependent policy](body-plan.md),
[question keys](intent-plan.md), [explicit layouts](layout-plan.md) and [bound subjects](bound-plan.md) with a scoped
broker and a local Ollama server. It makes no change to production
routing. Read the [frozen plan](plan.md), [capacity amendment](continuation.md)
and [retained results](../../docs/benchmarks/reuse-qualification/README.md)
before interpreting the measurements.

## Replay without a model

Run these commands from a full source checkout at the matching tag. The
native archives include the example and evidence for inspection. Building
the runner also needs the rest of the Go module. No credentials, weights or
running services are required.

```sh
go run ./examples/reuse-qualification
go test -race ./examples/reuse-qualification/...
go run ./examples/reuse-qualification --report docs/benchmarks/reuse-qualification/first-stop.json
go run ./examples/reuse-qualification --report docs/benchmarks/reuse-qualification/observations.json
go run ./examples/reuse-qualification --selector-report docs/benchmarks/reuse-qualification/selector-observations.json
go run ./examples/reuse-qualification --body-report docs/benchmarks/reuse-qualification/body-observations.json
go run ./examples/reuse-qualification --layout-report docs/benchmarks/reuse-qualification/layout-observations.json
go run ./examples/reuse-qualification --bound-report docs/benchmarks/reuse-qualification/bound-observations.json
go run ./examples/reuse-qualification/shadow/contrast --report docs/benchmarks/reuse-qualification/contrast
go run ./examples/reuse-qualification/shadow/contrast --ridge-report docs/benchmarks/reuse-qualification/ridge
go run ./examples/reuse-qualification/shadow/contrast --guard-report docs/benchmarks/reuse-qualification/guard
```

The first command checks all six embedded workloads and their request configurations.
The reporter accepts the runner's canonical JSON with optional whitespace.
It checks population order, worker assignment, routes, recorded outcomes, exact
identity, receipt reuse, usage bounds and matched arms. A valid file can describe
a failed screen. Report generation alone never certifies a policy. The tests
compare the published evidence and metrics offline. Scripted loopback responses
exercise the protocol without making claims about model behavior.

## Questions over unheaded passages

The [lookup guide](../approved-replies/questions.md) explains the new
contract for three trusted bodies. The original question-key experiment
was interrupted. Its [partial outcomes](../../docs/benchmarks/reuse-qualification/intent-interrupted.json)
are preserved separately. The layout screen uses [new topics](lookup-topics.json)
and [independent labels](lookup.json). The earlier offline screens remain
in the regression tests. See [results and limitations](../../docs/benchmarks/reuse-qualification/layout.md).

The [bound-subject study](../../docs/benchmarks/reuse-qualification/bound.md)
runs the direct compiler and a separate closed-set model comparison on
[another corpus](bound-topics.json) and [independent requests](bound.json).
Use `go test -v -count=1 ./examples/reuse-qualification -run TestBoundDirect`
to check all direct decisions and inspect local timings without inference.

## Select an approved passage

Use the [passage package](passage/local.go) only when a question selects one
of two trusted, clearly distinguishable headings. The application must first
authorize access to **both** passages. Each heading takes the form
`[topic | option]` on its own line. Separate the blocks by one empty line.
The body may contain single newlines. The choice depends only on the headings
and question. This cannot verify the truth of the record, authorize an action,
answer from the bodies, or reliably detect a malicious or ambiguous question.

Import `github.com/spfuzzylink/questlock/examples/reuse-qualification/passage`
from the [Go module](../../docs/go-integration.md). This example API is experimental.
Supply a scoped broker client, an approved local Ollama provider, its model
name, a daily token budget and a resource admission callback in `passage.Local`.
The caller owns the provider and must close it after use. With that setup,
an application can use the following helper.

```go
func selectPassage(ctx context.Context, local passage.Local, question string) (delegation.Result, error) {
    record, err := passage.Parse("[Desk | Opening]\nCollect the keys.\n\n[Desk | Closing]\nReturn the keys.")
    if err != nil {
        return delegation.Result{}, err
    }
    return record.Answer(ctx, local, "desk-guide", question)
}
```

Use `result.Response.Text` only on success. If registration failed, keep
`result.OutcomeTracking` for reconciliation without another generation.
Only A and B produce text. X and malformed choices fail the quality check.
A wrong but valid choice is still possible. Record changes invalidate the
snapshot even if the headings remain the same. Exact repeats within one hour
use ordinary broker lookup before admission. A new wording gets one local
selection with no embeddings, semantic verifier or paid escalation. Preserve
any outstanding claim on failure and reconcile it before further work.

The [replication](../../docs/benchmarks/reuse-qualification/selector.md)
also measures an experimental semantic arm to see whether a verifier adds
value. It checks exact body membership before selecting for the new request.
Every fresh comparison uses the same compact selector. The exact-only cost
in the report is derived from observed work.

## What happens to one factorized case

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

The separate heading and body experiments use `--live-selector` and
`--live-body` respectively in place of `--live`. Each needs its own approval
and a new private directory. The [question key experiment](intent-plan.md)
uses `--live-intent` under the same approval requirements. The
`--live-layout` and `--live-bound` trials share their time and budget limit with the interrupted
question-key trial. The historical cutoff is enforced. All six populations
have been consumed.
The [body screen](../../docs/benchmarks/reuse-qualification/body.md) stopped
early and failed. None of the live commands run as part of the tests.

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
