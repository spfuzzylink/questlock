# Questlock roadmap

Questlock's goal is lower cost per accepted task, including human rework.
Priorities below are directions for contribution and evaluation, not delivery
dates or promises of accuracy, savings or foundation acceptance. Public
[issues](https://github.com/spfuzzylink/questlock/issues) track concrete work.

## Qualify reuse before expanding its claims

Exact task snapshots and explicitly approved question forms are the established
reuse paths. Free-form related-question reuse remains experimental. The
[matched local screen](docs/benchmarks/reuse-qualification/README.md) found
fresh source errors and substantial verifier overhead. The
[follow-up](docs/benchmarks/reuse-qualification/selector.md) isolates a narrower
task where approved text can be copied directly after heading selection.
[Issue 44](https://github.com/spfuzzylink/questlock/issues/44) concluded
with a no-go for general verification. The [issue 47 follow-up](docs/benchmarks/reuse-qualification/body.md)
found unsafe answers to ambiguous questions and stopped before the loaded
profiles. A [subsequent trial](docs/benchmarks/reuse-qualification/layout.md)
completed all four profiles but wrongly declined an answerable change.
The [bound-subject evaluation](docs/benchmarks/reuse-qualification/bound.md)
separates direct catalog lookup from model-backed reuse. Both require
publisher review. Continue measuring refusals and human rework on new
domains before broadening the contract.
For trusted structured inputs, [approved replies](examples/approved-replies/README.md)
offer a separate, deterministic path. Preserve failed cases and unfinished work.

## Validate capacity coordination on representative deployments

Extend the existing bounded waiting and eligible-worker dispatch evidence to
real multi-machine workloads. Keep model/runtime identity, task contracts,
scope isolation and quality checks fixed during comparisons. Measure queueing,
latency, capacity and review effort separately. Current scripted coordination
on one physical host does not establish physical-cluster throughput or a
general accuracy improvement.

## Improve adoption and operational clarity

- Exercise installation, upgrades and recovery through supported native clients.
- Add reproducible Go examples for recurring developer and platform workflows.
- Keep provider usage, result reuse, runtime caching and human acceptance distinct.
- Test backup, archive restoration and damaged-state recovery with synthetic data.
- Improve contributor guidance and record production adopters only with permission.

## Current boundaries

One authoritative broker on one host remains the storage authority. Remote
cooperating workers do not make it a replicated consensus service or an agent
sandbox. Cloud-platform integration proposals should identify a concrete user
need, deployment assumptions and an acceptance test before introducing a new
dependency. See [architecture](docs/architecture.md),
[security](SECURITY.md) and [validation](docs/validation.md).
