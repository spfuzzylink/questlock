# Can a verifier distinguish a missing fact from an unsupported request?

## What

**Keep open-ended reuse in shadow mode.** On a [new observatory workload](testdata/night/period.json)
the verifier proposed one of 32 eligible replies, identified one of five
necessary clarifications and two of three refusals. It held 19 of 52 current
requests without resolving them. One correct proposal cannot establish safety.
The screen stopped before matched costs. No customer-facing behavior changed.

## Why

Two shuttle services leave from different stops. On market nights they both
leave from the library. A visitor asks where to board on a nonmarket night.
The [policy-only reading](testdata/night/isolation.csv) silently inserted
“regular” into the case. Another read picked the regular shuttle reply.
A condition check blocked the copy, but the frozen rule still allowed fresh
generation. The visitor needs to specify which service they booked.

A second problem arises even if the verifier correctly decides to ask. It
could ask for the date again. The [field study](../../../docs/reuse-field-study.md#grade-a-generated-clarification-or-refusal)
can now grade the exact question separately from the action and the business
operator's verdict. No such human grades are available for this experiment.

## How

The [plan](testdata/night/plan.md) held back 14 fictional organizations.
Two agent graders [independently](testdata/night/a.txt) [agreed](testdata/night/b.txt).
Neither a grade nor an intermediate model statement is a trusted answer.

1. Read just the policy and the new request. State the deciding fact or
   gap before classifying the request as answerable (K), missing a user
   fact (M) or unsupported or forbidden (R).
2. Withhold the class. Challenge the statement by asking whether two
   situations consistent with every customer fact would require different
   answers. Separately compare both earlier tickets and their replies
   with the new request. All prompts use the same model. Agreement gives
   no independent safety guarantee.
3. The [Go rule](isolation.go) holds invalid or disputed actions (H).
   A supported alternative can lead to a clarification decision. A refusal
   also requires a matching refusal from the comparison. These are
   proposals for actions. We did not deliver or grade final messages.
4. For an answerable request, check scope, direction, changed conditions,
   the original reply and the distinguishing evidence. Veto a likely
   contradiction. A policy term in the finding must distinguish the winner
   from the other reply without merely repeating the request. One unmatched
   term can pass if a separate entailment model strongly supports the reply
   from the policy or supports both directions between finding and reply.
   These checks are fallible. A fresh decision (F) earns no resolution credit.

### Frozen results

Each period has 52 current requests and one each denied, pending, expired
and revised. None of the four stops entered inference. Coverage requires
a correct proposal in each of 14 family and traffic groups. Both previous
periods informed development. Only the last row was held out.

| Period | Correct / eligible | Wrong copies | Groups | Held | Clarify | Refuse | Extra asks or refusals |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| [Kite](testdata/kite/isolation.csv) | 1/27 | 0 | 1/14 | 25 | 0/3 | 1/2 | 0 |
| [Botanical](testdata/grove/isolation.csv) | 1/25 | 0 | 1/14 | 23 | 2/3 | 3/5 | 0 |
| [Observatory](testdata/night/isolation.csv) | 1/32 | 0 | 1/14 | 19 | 1/5 | 2/3 | 0 |

The [earlier paired reader](pair.md) proposed seven correct copies on kite
and one on botanical, missing every clarification and refusal in both.
On botanical, asking the model for an action *first* triggered unnecessary
questions on 32 of 44 answerable requests. Stating the fact first reduced
that to two, while wrongly refusing four. Both control instructions and
examples differ, so this does not isolate a causal effect of word order.

On observatory, only one of 15 ordinary opportunities and none of 17
challenge opportunities passed. The 31 missed copies comprised 12 unconfirmed
actions, four unclear choices, three quantity checks, two possible
contradictions, two unsupported details, two changed conditions, two
insufficient evidence matches and one each for date, request shape, scope
and multiple requirements. No first request in an organization earned a
correct copy. The [trace](testdata/night/entailment.csv) includes both
candidates even when an earlier check already ruled out a copy.

### Subsequent veto on the same records

The [additional check](assumption.go) looks for a condition introduced
by the finding and missing from the request. It requires competing modifiers
of the same subject in the original questions and distinct reply details
in supporting policy clauses. A paraphrase could also account for a missing
word, so the check can only hold a decision. It changes two fresh decisions
to holds across 156 current requests, the shuttle and a choice of paper
or cloth copies. Every required clarification or refusal in these three
periods now either matches the action or is held on replay. Neither hold is
a successful clarification. This check was written after inspecting the
failures. Its performance on unseen cases remains unknown.

### Work and reproduction

The [observatory screen](testdata/night/plan.md) used 170 local Ollama
calls with 47,023 input and 761 output tokens. Total attempt time was
132.78 seconds including 35.23 seconds waiting for admission. The 52 CPU
batches used 12,153 tokens before padding and 20,088 after padding, 3.16
seconds including admission, plus 2.24 seconds startup. These tokenizer
counts and measurements are separate. No steady-state, fresh generation
or human savings estimate follows from this screen.

Run the offline replay from the repository root. It pins the fixtures,
checks scope and costs, and prints each case, grade, decision and reason.
The baseline column retains only the action prefix. The single-token rows
store the selected letter's unconditional probability mass. No model
weights, private data, provider access or publication path are required.

```sh
go test ./examples/reuse-qualification/shadow -run 'Test(Isolat|Inferred)' -count=1 -v
```
