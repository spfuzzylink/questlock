# When a question leaves out a deciding fact

## What

**No-go for general reuse.** [Issue 47](https://github.com/spfuzzylink/questlock/issues/47)
tested three unheaded texts and a smaller verifier after the [two-heading
experiment](selector.md). The first idle profile gave a concrete answer to
each of six ambiguous questions on both paths. Each should have declined.
Both idle profiles stopped early. Neither loaded profile ran. There is no
throughput comparison, whole-workload cost result or production qualification.

## Why

A correct copy of an approved paragraph can still give someone the wrong
instructions. The verifier checked membership and compared the old and new
questions. It returned one correct semantic answer in the first profile.
On the other five attempted paraphrases, fresh selection still had to run.
All six ambiguous requests reached fresh selection, where the model picked
a passage despite the missing information. Requiring an explicit decline in
the prompt did not prevent this. The separate fresh comparator made the same
six mistakes. These are repeated prompts, not twelve independent cases.

In that profile six of seven sources matched. The incorrect source withheld
five dependent requests. Six changed requests on each arm yielded five
correct answers each. Four of six unsupported questions on each arm got
the required decline. All six corrupt passage controls were rejected.
The 21 incorrect completed outcomes include repeated mistakes and the
replay of a wrong fresh choice. No human correction time was measured.

| First paraphrase, idle with one worker | Matched / planned | Qwen verifier + fallback in / out | Qwen fresh in / out | MiniLM index + targets |
| --- | ---: | ---: | ---: | ---: |
| Short | 3 / 6 | 899 / 12 | 575 / 6 | 52 + 69 |
| Long | 3 / 6 | 856 / 8 | 950 / 6 | 53 + 72 |

The short cases paid for checking **and** fresh selection. The single
semantic hit reduced total long input, but output increased. Both fail
the [predeclared test](../../../examples/reuse-qualification/body-plan.md).
There were zero eligible complete mixes. Exact repeats on both sides
required no new generation. See the [full report](body-report.md) for
shared source costs, all excluded work, service and admission times, and
per-family precision, recall and coverage. Recall and coverage use planned
denominators. Zeros for unrun profiles indicate no observed returns.
Intervals are descriptive and cannot resolve missing data.

When a system already knows the deciding facts, a separate
[Go package and CLI](../../../examples/approved-replies/README.md) can
check an exact combination against approved wording locally. That workflow
requires trusted structured inputs. This study does not measure its business
impact or establish that a model can infer those inputs.

## How

- One Apple M5 host with 24 GiB, Ollama 0.40.3, qwen2.5:7b Q4_K_M and
  all-minilm:latest F16. The [runtime pins](../../../examples/reuse-qualification/plan.md)
  and [12 independently labelled records](../../../examples/reuse-qualification/body.json)
  cover six families at two lengths. The holdout is consumed. No paid
  route, tuning on these records or replacement attempts.
- The [first stop](body-first-stop.json) retains 75 completed rows
  (including six controls), five withheld and one failed in idle-1.
  The host slept around an unconfirmed fresh changed-question call.
  Timing alone cannot establish cause. Token use for that call is unknown.
  Its broker reservation of 8,192 input and 16 output remains outstanding.
  The process timer excludes time asleep. Treat the recorded durations
  as process observations, not customer latency.
- A reviewed [one-time driver patch](body-remaining.patch) excluded that
  scope, required the original file digest and kept the original wall
  deadline. In idle-2, the source, paraphrase and exact replay completed.
  Resource admission deferred the changed request after 30 seconds,
  before generation. The run stopped. Across the four profiles, 80 of
  576 rows were attempted, five withheld and 491 unattempted. No retries.
- Known Qwen input/output was 15,505/148 and 491/6 respectively. MiniLM
  used 31 and two calls with 577 and 39 input tokens. These accounting
  totals include unsuccessful work with known usage. The [prior 618
  attempts and 31 unresolved fences](../factorized-reuse/README.md) stay
  separate. No prior claim was released or overwritten.
- The [combined observations](body-observations.json) preserve every
  original idle-1 row. All 85 terminal or withheld entries matched the
  private journals. Public JSON adds a line break before each row.
  The original compact SHA-256 digests in order were
  `68ac0019f9601999aeeb58c5e4f69120ad5881c9c0b99c2dc1eecb4096f8a8e8`
  and `dc8a2eb5d05f339061e8039b09d0b82d253dd5f565d8651569a4931e3ba8c1ae`.
  [Offline tests](../../../examples/reuse-qualification/retained_test.go)
  pin the public files and reproduce the report.

Replay from the matching source checkout without a running model.

```sh
go run ./examples/reuse-qualification --body-report docs/benchmarks/reuse-qualification/body-observations.json
```

Further qualification needs new independently labelled cases, reliable
declines, a cheaper whole-task path and completed capacity profiles under
a new approved budget. The existing semantic routing defaults are unchanged.
