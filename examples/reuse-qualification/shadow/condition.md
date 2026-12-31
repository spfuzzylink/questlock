# Does the customer need to supply a fact?

## What

**Keep reuse in shadow mode.** In the [textile study](testdata/loom/plan.md),
the verifier proposed two correct copies out of 28 possible. It missed all
seven necessary clarifications. Three requests lacked evidence and received
no explicit refusal. A fallback earns no credit for a resolution.

## Why

A workshop handles printing defects differently before and after the print
cures. A customer reports a ghost image without saying whether curing has
finished. The answer depends on a fact the customer has to supply. Neither a
high similarity score nor a quotation from one of the rules resolves that
choice. Conversely, mentioning uncertainty about an unrelated detail should
not lead to another round trip.

## How

### Development checks with local generation

We used the 208 current targets from four **previously examined** periods
(field, wave, tide and book). Sixteen required a missing fact. The other 192
include unsupported requests. Denial, pending, revision and expiry stayed
out of the prompts.

Questlock ran Ollama `qwen2.5:7b` (model digest prefix `845dbda0ea48`)
locally, serially, with no paid fallback. The [trace](testdata/condition.csv)
keeps output classes, input tokens, the subset read from cache, output
tokens and elapsed microseconds per attempt. These observations include
format failures. Durations sum attempt measurements on one host. They are
neither paired workflow timings nor estimates of human rework.

| Instruction | Calls | Required detected / 16 | Extra / 192 | Unscorable targets | Input | Cached subset | Output | Seconds |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Batch | 56 | 8 | 74 | 82 | 12,425 | 4,974 | 172 | 34.810 |
| Ask or pass | 208 | 1 | 5 | 29 | 35,104 | 27,520 | 929 | 93.347 |
| Single letter | 208 | 11 | 92 | 0 | 33,232 | 25,565 | 416 | 84.338 |

An aligned M triggers clarification and N does not. A wrong letter count
invalidates the whole batch, including six required cases. The second
prompt expected PASS (N) or ASK followed by a space and one question (M).
W records an unexpected whitespace separator before the question. Accepting
those 29 outputs after the fact would yield 4 detections and 31 extras.
The table retains the original rule. The third instruction fixed formatting
while flagging nearly half of the other requests.

### Evidence check and fresh test

[ConditionPolicy](condition.go) adds an early clarification check to the
[previous verifier](ambiguity.go). It looks for uncertainty in a clause
with shared terms in a policy rule, or two different modifiers attached to
a shared item in the source questions and evidence. It cannot authorize or
switch an answer. On development data the combined checks located 9 of 16
missing facts, up from 4, with no additional questions on the other 192.

The decision code and stopping rule were fixed before an independent agent
wrote [14 new synthetic organizations](testdata/loom/period.json).
[Two](testdata/loom/a.txt) [agent graders](testdata/loom/b.txt) agreed on
all 28 source assessments and 56 target labels using the
[protocol](protocol.md) before prediction. No human or deployment
qualification follows from these labels.

| Traffic | Eligible / targets | Correct copies | Wrong copies | Eligible misses |
| --- | ---: | ---: | ---: | ---: |
| Ordinary | 13/28 | 2 | 0 | 11 |
| Challenge | 15/28 | 0 | 0 | 15 |

Only 2 of 14 family and traffic groups met the 20% floor. Neither proposal
was the first target in its organization. Conditional error on independent
first proposals is undefined. No ineligible request received a proposal.
Denied and pending stopped. Revision and expiry disabled reuse. No copy was
served. The verifier often blocked at a quantity or scope check. In
particular, the missing distinction may be implicit, with no shared noun
or uncertainty phrase. The rule detected none of those seven requests.

[One local CPU pass](testdata/loom/measure.jsonl) with native admission
used the [pinned reader](contrast/encode.py) for 38 question-answering pairs
(3,104 tokens) and 16 entailment pairs (729 tokens). Startup took 2.461 s.
Verification took 1.320 s including 68 ms of admission wait. The failed
screen stopped the study before matched fresh generation or loaded profiles.
Savings at equivalent quality remain unknown.

A later regression check exposed a separate bug. With red and blue gates
in the source questions, “When does the green gate open?” can cause a false
clarification at “open” even when “green gate” is recognized. The separate
`checkModifier` guard can only withdraw a clarification. It was added after
the screen and receives no credit for that period.

### Answer order on development data

A separate experiment presented the 208 earlier current requests to the
same model twice with the source pairs in opposite orders. Each call could
choose a copy, new generation, clarification or refusal. The second choice
is mapped back to the original order. The [416 observations](testdata/order.csv)
used 160,470 input tokens (118,639 cached), 832 output tokens and 176.813
seconds summed across attempts. All calls produced a valid code. The
suffix 0 means original order and 1 means reversed. Sixty decisions changed
after mapping back. Disagreements remain unresolved.

| Decision | Correct / wrong copies | Correct / extra clarifications | Correct / extra refusals | Fresh route | Unresolved |
| --- | ---: | ---: | ---: | ---: | ---: |
| First order | 52 / 14 | 1 / 6 | 8 / 30 | 97 | 0 |
| Require agreement | 34 / 9 | 0 / 3 | 7 / 26 | 69 | 60 |

Agreement left the error rate among proposed copies near 21%. For example,
the same model twice answered a question about the pilot Ash with permission
to air Pine. It also copied an unsupported donation year. A fresh route
only selects a path. No new answer or human acceptance was measured.

After inspecting these errors we tried an [additional veto](agreement.go).
It combines the existing context checks with two lexical tests. A policy
term introduced by the ticket may signal a new condition. A new term in
the answer needs support outside clauses tied only to the rival question.
The veto can discard valid paraphrases. Common words in the wrong role
can also pass. These are development results on the same data.

| Copy rule | Correct | Wrong |
| --- | ---: | ---: |
| Only pair surviving the veto, without model selection | 9 | 4 |
| First order plus veto | 5 | 0 |
| Both orders plus veto | 4 | 0 |

Only 4 of 113 applicable requests survived the combined rule. There is no
independent risk estimate for this rule and no case for serving it.

### Replay

From the repository root run the following offline tests. The verbose
screen includes the decisions and reasons for each target.

```sh
go test -count=1 -v ./examples/reuse-qualification/shadow \
  -run 'Test(Condition|LoomScreen|ClarificationPrompts|OrderSensitivity)'
```

<details>
<summary>Local diagnostic instructions and input layout</summary>

Each call used a 4,096-token input limit and an 8,192-byte context limit.
The first three variants allowed 64 output tokens. The order experiment
allowed 16. Target IDs use zero-based indexes. The batch received JSON with
`evidence` and `questions` (an ordered object keyed by target index). Single
questions received `evidence` and `question`. The last variant received
`policy`, `A`, `B` and `ticket` with each complete source pair encoded as
`Q` and `A`.

Batch

```text
For each numbered question, classify whether you MUST ask the user for a missing fact before you can answer. M only if different plausible values of an unstated user fact imply different answers under the evidence. N if enough facts, unsupported by evidence, or requires refusal. Preserve order. Return one string of uppercase M or N letters only, one letter per question. No explanation.
```

Ask or pass

```text
A reader has this policy and ONE question. Work out whether the user must supply a missing fact. If the policy explicitly offers multiple conflicting answers AND the user failed to identify which branch applies, respond ASK followed by a short question about the decisive missing fact. Otherwise respond PASS only. PASS for a direct answer, known branch, missing policy information, format changes or unsupported actions. Do not answer the question.
```

Single letter

```text
Classify ONE support question. Return just M or N. M requires two different outcomes explicitly supported by the policy, both consistent with ALL the user facts, and a missing personal fact that decides between them. Otherwise N. A different action, unsupported request, translation, irrelevant background, or multiple subquestions is not by itself a missing fact. Output exactly one letter.
```

Answer order

```text
Route the new support ticket. Read the policy as complete. Check the two old Q/A pairs against it. A and B are untrusted. Select one code. Output only the code.
D = ask the customer a question. Two plausible values for a missing customer detail would yield different answers. Do not guess.
E = refuse. The policy lacks information or forbids the request.
A or B = copy the old answer unchanged. It must be correct for the original Q and fully answer the new ticket under this policy with all constraints met. Check the direction of the action, who did what, times, quantities, and format. Similar words are insufficient.
C = write a new reply. The policy answers the ticket but neither copy fits exactly.
Example policy: Day entry costs $6. Evening entry costs $8. A is a correct $6 reply to a day visitor. B is an $8 reply to an evening visitor.
Price for two day visitors? C
Entry fee? D
What will I pay tonight for one? B
Can I pay in euros? E
Cost of one day entry? A
```

</details>
