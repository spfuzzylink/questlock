<div align="center">

![Questlock — lower cost per accepted task, including human rework](assets/questlock-brand.svg)

[![CI](https://github.com/spfuzzylink/questlock/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/spfuzzylink/questlock/actions/workflows/ci.yml)

[Plugins](docs/plugins.md) · [Get started](docs/onboarding.md) · [Downloads](https://github.com/spfuzzylink/questlock/releases) · [Architecture](docs/architecture.md)

</div>

# Coordinate inference across agents

**Two agents can spend twice the tokens answering the same question. A
single changed fact can also make yesterday’s answer wrong.**

Questlock is an open-source Go library and CLI that lets agents check what
they can reuse before starting a model. They share results and claims through
one SQLite broker. Teams can use local models or explicit hosted routes,
with optional SGLang and Langfuse integration. A worker can use an approved answer, wait for a peer or
start fresh work within an explicit budget.

[Try an approved reply](#start-the-quest) · [Connect agents](docs/local-agent-teams.md) ·
[Use Go](#use-it-from-your-go-app) · [Audit reuse costs](docs/reuse-audit.md)

**Our goal is a lower cost per accepted task, including human rework.**

[Contribute](CONTRIBUTING.md) · [Roadmap](ROADMAP.md) ·
[Maintainers](MAINTAINERS.md) · [Governance](GOVERNANCE.md) ·
[Code of Conduct](CODE_OF_CONDUCT.md) · [Adopters](ADOPTERS.md)

## Start the quest

**What should an agent reuse?** Suppose a workspace member reports a
problem with an invitation. Try the offline demo with a
[native download](https://github.com/spfuzzylink/questlock/releases/tag/v0.20.0).

```sh
./questlock question quest
```

Or use the published container.

```sh
docker run --rm --network=none ghcr.io/spfuzzylink/questlock:v0.20.0 question quest
```

| What the member says | What the support agent gets |
| --- | --- |
| “My invitation never arrived.” | Approved instructions for finding a missing invite. |
| “Please show me the guidance for a missing invite.” | The same reply, with no model call. |
| “My link expired.” | Replacement instructions. |
| “What should I do about my invitation?” | A `clarify` decision, with no answer text. |

In v0.18, a local model could choose between two approved headings.
In v0.19, the application can review a topic once, then recognize a range
of phrasings without listing every possible sentence. When the text uniquely
identifies each subject, the [reviewed catalog](examples/approved-replies/questions.md)
can answer directly. When current role and ticket facts decide the answer,
use [approved replies](examples/approved-replies/README.md) to select or
verify a draft. The application controls authorization and sending.

### Would checking an old answer save work?

Run `questlock semantic audit --demo` offline. In the example, the cheaper
workflow gives the wrong answer to a customer who needed clarification.
The [v0.20 audit](docs/reuse-audit.md) counts those mistakes and tests whether
even perfect selection could cover the cost of verification. You can supply
redacted measurements without sending prompts or answers to a provider.
[Collect independent human reviews](docs/reuse-field-study.md) to include
corrections, rejections and the cost per accepted resolution.
If you review support replies or apply written policies, try the
[four practice cases](docs/reviewer-onboarding.md) and
[volunteer for independent review](https://github.com/spfuzzylink/questlock/issues/51#independent-reviewers-wanted).

On [56 synthetic questions](docs/benchmarks/reuse-qualification/shadow/README.md),
one joint verifier proposed 17 reuses, six wrong. Perfect selection could have saved
at most 160 weighted token units before indexing with no coverage minimum.
At the study's illustrative 20% pooled coverage, even perfect selection
would have cost at least 279 extra units.

A [smaller learned verifier](docs/benchmarks/reuse-qualification/ridge/README.md)
lowered mean local service time on a separate workload, but extended an
assistance-dog exception to a pet. A [qualifier check](docs/benchmarks/reuse-qualification/guard/README.md)
caught that mistake on replay. On 56 new questions it proposed six correct
reuses and missed 21 valid opportunities. Open-ended reuse remains in shadow
mode. Neither experiment established deployment safety or whole-task savings.

### How a team shares model work

1. **Check for an answer.** Use the current catalog where it applies.
   For a model-backed task, check the exact snapshot in the shared scope.
2. **Check who is working.** If another agent owns the claim, wait within
   the agreed limit or stop. An uncertain call stays with its owner.
3. **Run a new task once claimed.** Keep the approved model and checks.
   When a worker is busy, [wait or dispatch](docs/capacity-routing.md)
   to an eligible worker before generation starts.
4. **Check the result.** Record usage and outcomes. Count corrections and
   human rework when deciding whether reuse helped.

The standalone catalog needs no broker. Sharing model results across
agents requires the same authorized scope and compatible snapshot.
[Walk through a support handoff](docs/use-cases.md#two-agents-one-support-queue).

## Get going

Already use Codex or Claude Code? Install **Questlock** as a plugin:

Codex / ChatGPT desktop local workflows:

```sh
codex plugin marketplace add spfuzzylink/questlock
codex plugin add questlock@questlock
```

Claude Code:

```sh
claude plugin install questlock --marketplace spfuzzylink/questlock
```

Pick your client, start a fresh chat, and ask it to run the first checked task
and repeat it. No provider key or model download is needed. Git installs fetch
a pinned, checksum-verified runtime on first use; the offline plugin ZIP already
contains it. [Setup, offline bundles and recovery](docs/plugins.md).

Prefer the guided setup, including Claude Desktop? Download the matching
[native archive](https://github.com/spfuzzylink/questlock/releases), then:

```sh
./questlock setup
```

Pick Codex, Claude Code, or Claude Desktop. Setup runs a first task with **zero
model calls**. Codex and Claude Code get guarded configuration and a workflow
skill. Desktop gets a native extension bundle to install in its settings.
No provider key or model download is needed for that first task.

From a fork or checkout:

```sh
./scripts/install.sh
./bin/questlock setup
```

Already have the binary? `questlock try` runs just the first task;
`questlock doctor --client codex` checks local configuration. The broker stays
running for your next request; `questlock local stop` stops it and keeps your data.

[Setup, recovery and all three clients](docs/onboarding.md) ·
[Source builds and requirements](docs/installation.md)

To run the **main coding loop locally**, after installing Codex CLI, Ollama and
local weights:

```sh
./questlock local-agent --model qwen3.5:4b --workspace "$PWD" \
  --prompt 'Read the README and list the setup commands.'
```

Read-only by default, with no imported provider credentials or paid fallback.
[Local-agent details and quality limits](docs/onboarding.md#run-the-main-codex-agent-locally).

## What it actually does

| When you need… | Questlock does… |
| --- | --- |
| The same completed answer | Reuses an exact, explicitly approved task snapshot. |
| A known text or JSON change | Pins the source hash, applies counted edits, checks and publishes the result. No model call. |
| A small new task | Runs a bounded request through local Ollama or a configured provider, with declared checks. |
| Multiple agents on one task | Coordinates claims and rejects stale writes; exact publish retries recover their original receipt. |
| Evidence of a win | Records usage and timing, plus explicit acceptance or later human rework. |
| Repeated writing with changing facts | Combines an approved reference with today's evidence, checks length and keeps a reviewed answer index. |
| Evidence about related questions | Observes possible semantic matches after fresh checked generation, without serving a candidate or avoiding generation. |
| A related question whose answer is still valid | Opt-in controlled reuse checks source provenance, current constraints and a local verifier before serving the saved text. |
| One lookup phrased different ways | [Reviewed lookups](examples/approved-replies/questions.md) recognize one deciding concept. When approved text uniquely identifies each subject, return it locally. Try `questlock question quest`. |
| A support ticket with known facts | [Approved replies](examples/approved-replies/README.md) select or check exact wording against the current role and situation. Missing facts withhold the reply. Try `questlock reply quest` offline. |
| An approved support reply or handoff | The [Go example](examples/reuse-qualification/README.md#select-an-approved-passage) selects between two trusted headings and copies the approved wording unchanged. |
| Different wording your app already treats as the same request | An explicit, versioned list maps approved questions to one exact task. No embedding or verifier call. |

[Put a local agent team to work on your own machines](docs/use-cases.md#a-local-agent-team-using-the-machines-you-already-have).

Busy machine? [Wait for capacity or let a ready worker pick up the work](docs/capacity-routing.md).
Read the exact result first. Wait or use a ready worker when new inference is
needed. A smaller model is an explicit profile choice; memory pressure doesn't
quietly weaken reuse checks.

**OpenRouter routes the model. Questlock coordinates the work.** We build alongside
OpenRouter: shared task admission, checked revisions, reusable results and human
feedback around your chosen route. An independent companion, with credit to the
[OpenRouter ecosystem](https://openrouter.ai/). [How they fit](docs/positioning.md).

Local generation has no provider token bill; your machine still does the work.
Hosted OpenAI, Claude and OpenRouter calls use their own billing. Only tasks
routed through Questlock get these controls. This does **not** make the surrounding
Codex/Claude chat free or remove subscription limits. Measure savings against a
matched task baseline, with failed attempts and human rework included.

## Different words. Still the same answer?

If your app already knows that “How do I reset my password?” and “Show me the
password reset steps” ask for the same thing, it shouldn't need another model
to work that out every time.

Give **Questlock** a small, reviewed list of equivalent questions. The Go helper
maps an exact listed wording to one canonical question and a versioned request.
The first request runs normally. Later approved forms use the existing exact
result while its facts, runtime and expiry still match. No embedding or verifier
call is needed for that repeat.

The list is your application's contract. **Questlock** doesn't guess which new
sentences belong in it. A question about losing email access, a different account
or a changed policy needs its own facts and request. Unknown wording stays
unchanged; your normal configured workflow decides what happens next.

For open-ended paraphrases, [controlled reuse](docs/controlled-reuse.md) remains
experimental. A [two-stage verifier candidate](docs/factorized-reuse.md) needs no
question list, but it failed qualification: known false acceptances and missed
paraphrases remain. It is not ready for production reuse. Verification can also
cost more than a fresh answer. The [open-ended shadow study](docs/benchmarks/reuse-qualification/shadow/README.md)
tests unseen questions against competing answers and current evidence.
The [matched local screen](docs/benchmarks/reuse-qualification/README.md)
shows source failures, unsupported controls, verifier costs and exact repeats
on one host. For exact copies from two approved passages, the
[heading selector example](examples/reuse-qualification/README.md#select-an-approved-passage)
uses one local choice per new question and exact replay. Its
[separate evaluation](docs/benchmarks/reuse-qualification/selector.md)
does not qualify free-form verification. In the [body-dependent follow-up](docs/benchmarks/reuse-qualification/body.md),
both paths still answered ambiguous questions. When the application knows
the decisive facts, use [approved replies](examples/approved-replies/README.md)
to select text without model calls. For a read-only topic with one
deciding concept, [the separate evaluation](docs/benchmarks/reuse-qualification/bound.md)
compares a direct catalog with two model-backed paths. Review the limits
on vocabulary and authorization before using it.

[Go example, configuration and limits](docs/approved-questions.md).

## Use it with what you already run

Keep your model. Stop repeating work around it. These integrations are opt-in;
each one has a different job.

| You use… | What Questlock adds | Sample / setup |
| --- | --- | --- |
| Your Go app | One coordinator for reuse, local admission, shared token quotas and optional telemetry. | [Go integration](docs/go-integration.md) · [Configuration examples](examples/execution/README.md) |
| OpenRouter | Shared task/result reuse around one explicit model/provider route, with adapter fallbacks disabled. | [Spec](examples/inference/openrouter-summary.json) · [Route limits](docs/runtime-cache.md#openrouter-boundary) |
| OpenAI or Claude API | Bounded text tasks, token-count preflight and optional shared token-price budgets. | [OpenAI](examples/model-workflows/openai-handoff.json) · [Claude](examples/model-workflows/claude-handoff.json) |
| Ollama | Bounded local generation using installed weights, plus exact result reuse. | [Spec](examples/model-workflows/local-handoff.json) · [Local setup](docs/local-models.md) |
| SGLang | Deployment identity, cache namespaces and reported KV counters for standalone dense/HiCache tasks. | [Spec](deploy/sglang/task.json) · [GPU setup and limits](docs/runtime-cache.md#where-hardware-awareness-fits) |
| Langfuse | Opt-in usage/timing traces without prompts or answers. You can see new generation versus reuse. | [Export example](docs/inference-observability.md#opt-in-to-langfuse) |
| TypeSafe System One adapter + Ollama | A local label recommendation or abstention; your code keeps control. Uses ordinary Ollama weights, not Jev weights. | [Request](optional/system-one/reuse.json) · [Setup](docs/system-one.md#prepare-explicitly-then-choose) |
| Codex / ChatGPT desktop, Claude Code or Claude Desktop | Explicit checked-edit and bounded-task MCP tools inside your client. | [Plugins](docs/plugins.md) · [Guided setup / Desktop MCPB](docs/onboarding.md) |
| Workers on your own machines | Scoped HTTPS claims and results through one broker, with durable edge sync. | [Go example](examples/edge/main.go) · [Deployment](docs/local-agent-teams.md) |

<details>
<summary>Show integration code samples</summary>

From a checkout, with `questlock` on your `PATH`. Start with offline plans:

```sh
questlock model plan --spec examples/inference/openrouter-summary.json
questlock model plan --spec examples/model-workflows/openai-handoff.json
questlock model plan --spec examples/model-workflows/claude-handoff.json
questlock model plan --spec examples/model-workflows/local-handoff.json
questlock model plan --spec deploy/sglang/task.json

# Preview setup for an installed client; choose the client you use.
questlock setup --client codex --plan
questlock setup --client claude-code --plan
questlock setup --client claude-desktop --plan
```

After the linked setup steps, these commands contact your configured services.
SGLang inspection generates no answer; the other two commands may run local inference:

```sh
questlock model runtime-inspect --spec deploy/sglang/task.json \
  --api-base-url http://127.0.0.1:30000
questlock system-one choose --request optional/system-one/reuse.json \
  --python /absolute/private/system-one-venv/bin/python
questlock model run --spec examples/model-workflows/local-handoff.json \
  --broker http://127.0.0.1:8080 --langfuse --langfuse-timeout 2s
```

Keep keys in your environment or secret manager. The Langfuse example also needs
a broker token and installed Ollama weights. Review the sample facts before a real
task; paid runs need current explicit prices and caps. Sample model IDs are examples,
not recommendations.

</details>

## Try before connecting anything

```sh
./questlock quest                 # crashes, stale writes and safe retries
./questlock revise quest          # three simple + three complex checked edits
./questlock model quest           # shared work and exact result reuse
./questlock outcome quest         # acceptance, rejection and human rework
./questlock model runtime-quest   # runtime contracts, using HTTP fixtures
./questlock edge quest           # durable edge intent and accepted-state sync
./questlock resources quest      # bounded queues and pressure-aware admission
./questlock team quest           # three scoped HTTPS workers; scripted providers
./questlock semantic quest       # shadow observations; simulated embeddings
./questlock semantic reuse-quest # controlled reuse; scripted providers
```

These demos use temporary state and no model account. Local inference needs
installed Ollama weights. Paid generation requires explicit credentials and
policy; guided setup enables no paid escalation.

Semantic observation is opt-in and shadow-only. Exact reuse stays first and needs
no embedding model. [Boundaries and examples](docs/semantic-shadow.md).

[Controlled answer reuse](docs/controlled-reuse.md) is a separate opt-in path for
read-only questions. Related wording retrieves a candidate; current evidence,
source provenance, deterministic guards and a local verifier decide whether the
saved answer can serve. Measure correctness and validation overhead on your task.
An optional bounded wait can find a peer's finishing answer without interrupting
it. The guide includes the Go wiring and explicit local quality-evaluation command.

## Keep older work without keeping every payload hot

**Questlock** can move eligible old content into private, compressed local files
while keeping versions, retry receipts, audit history and coordination state.
Reads and exact reuse resolve the original bytes without generating them again.
Choose a hot-history window such as 30, 90 or 180 days; the default is 90.

Retention is opt-in. Preview with `questlock storage archive`; `--apply` moves
content. A configured broker also runs bounded maintenance batches. It deletes
no archive files, and metadata still grows within the configured database page
limit. [Policy, limits and operator walkthrough](docs/storage-retention.md).

## Use it from your Go app

Already have a Go app calling a model? Put the work through one
`execution.Coordinator` for shared result reuse, bounded local admission and
optional Langfuse traces. Keep the provider and model explicit.

```go
coordinator, err := execution.New(ctx, execution.Config{
    Runner: inference.Runner{Broker: broker, Provider: provider},
    Exporter: langfuse, // optional
})
// Handle err and initial admission readiness; see the complete example below.
result, err := coordinator.Run(ctx, approvedSpec)
```

A shared scope/day token quota reserves input, output and total tokens before
fresh generation. Known usage settles the reservation; uncertain calls keep it.
Per-task token limits, call/day dollar caps and local resource settings come from
explicit configuration. CPU-only runtimes use the same coordination API.

[Go package documentation](https://pkg.go.dev/github.com/spfuzzylink/questlock) ·
[Complete Go example and configuration](docs/go-integration.md) ·
[Runnable example](examples/execution/README.md) ·
[Measured overhead and reuse](docs/execution-validation-v0.10.0.md)

Live local check: one generation used **57 input + 20 output tokens**; the exact
repeat returned the same answer with **0 new tokens and no second generation**.
The shared quota settled to actual usage; paid fallback stayed disabled.

## Local quality evidence

Local teams use explicit JSON types and field roles, bounded reasoning, model
release and better macOS memory admission. Wrong answers still stop at the
original checks; paid fallback stays disabled.

In the published six-task check, local masters and both reviewers completed
the original task contracts. The same saved Codex baseline reports **65,800 hosted tokens**;
the selected local workflows use **0 hosted tokens and $0 provider API spend**.
That observation includes five exact case reuses and one fresh three-role run,
with extra operator guidance on that case. Whole-chat credit savings and general
coding quality remain unmeasured.

[Results, failures and limits](docs/local-team-validation-v0.9.1.md) ·
[Run a local team](docs/local-agent-teams.md) ·
[Inspect the saved comparison without a model](examples/teams/README.md)

A real writing check produced **141 words in two paragraphs**. Its exact repeat
used **0 new model tokens** and returned the same answer in **72 ms**. The first
call took **30.9 seconds**, including model loading.
[Inputs, receipts and what this one observation proves](docs/writing-reuse-success-report.md).

## Go deeper

- [Release notes](https://github.com/spfuzzylink/questlock/releases) · [Measured build report](docs/success-report-v0.7.0.md)
- [Checked revisions](docs/checked-revisions.md) · [Bounded delegation](docs/delegation.md)
- [Model workflows](docs/model-workflows.md) · [Acceptance and human rework](docs/outcomes.md)
- [Carry a writing workflow into another chat](docs/writing-workflows.md) · [Synthetic example](examples/writing/README.md)
- [Langfuse and timings](docs/inference-observability.md) · [SGLang/KV cache integration](docs/runtime-cache.md)
- [Containers](docs/containers.md) · [API](docs/api.md) · [Validation](docs/validation.md)
- [SecondGate: durable edge push and pull](docs/second-gate.md)
- [Contribute](CONTRIBUTING.md) · [Security](SECURITY.md) · [MIT license](LICENSE) · [Credits](ATTRIBUTION.md)

Experimental. One authoritative broker on one host; no automatic multi-writer
replication or demonstrated multi-host scale. The broker controls artifact
publication; it does not execute or sandbox agents. See the
[engineering boundaries](docs/architecture.md).
