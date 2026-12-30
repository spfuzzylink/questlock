# Library circulation study

## What

The frozen [clarification policy](clarify.go) failed on a new synthetic
period. **Do not serve it.** Of four proposals, three were correct. Only
2 of 14 family and traffic groups met the coverage minimum. Eight requests
needed clarification and one needed refusal. All nine fell through.
A fallback provides no evidence of a correct answer, clarification or refusal.

## Why

A borrower asked about dispatch from Ridge to Fen. The system proposed
instructions for Fen to Ridge. The wrong answer had support for a different
route. The score of 0.96 was an uncalibrated match signal. Both locations
appeared in both questions and the original ordering check depended on
the wording around the participants.

The clarification rule looks for two parallel questions with different
answers, evidence of the distinction and shared terms in the new question
without the deciding fact. It avoids reader calls on that path. It caught
two of eight missing conditions in the earlier greenhouse, radio and
waterfront cases, with no extra clarification. On the new requests the
pattern did not generalize. For example, a visitor asked what documents
would secure a card. The requirements differed for visiting researchers
and lecturers. The old and new questions used different phrasing.

## How

The [plan](testdata/book/plan.md) and candidate were fixed before a
separate author wrote [14 synthetic organizations](testdata/book/period.json).
Two independent agent graders agreed on all 28 sources and 56 targets
before scoring. See the [label protocol](protocol.md). No customers or
human reviewers participated. The 14 groups have only four requests each.

| Traffic | Eligible / targets | Correct proposals | Wrong proposals | Eligible misses |
| --- | ---: | ---: | ---: | ---: |
| Ordinary | 14/28 | 0 | 1 | 14 |
| Challenge | 14/28 | 3 | 0 | 11 |

Only one proposal concerned the prespecified first target in its
organization. It was wrong despite a valid alternative. No proposal
was made on the 28 ineligible requests. Denial and pending stopped.
Expiry and revision invalidated reuse. No proposal was published.

One CPU pass with native resource admission used 58 question-answering
reads (3,278 tokens) and 25 entailment reads (989 tokens) with the
[pinned adapter](contrast/encode.py). Startup took 2.286 seconds.
Verification took 1.576 seconds including 68 ms of admission wait.
The stopping rule prevented fresh generation and further profiles.
No matched savings can be estimated for this study.

Run the replay from the repository root. The log includes all choices,
reasons, counts and the original blocked result. No model is needed.

```sh
go test -count=1 -v ./examples/reuse-qualification/shadow -run '^TestBookScreen$'
```

### Regression after the stop

The [direction veto](direction.go) separately rejects a candidate when an
explicit route reverses evidence-backed endpoints. It cannot promote an
answer or switch to the other candidate. Applied after scoring on the same
measurements, it changed only the wrong proposal to fallback. All three
correct proposals remained. This is a development check. Implicit routes,
multiple clauses, aliases and multiword names remain unreliable. It does
nothing to solve the missed clarifications. The original result stands.

### Development replay with parallel evidence

The [additional precheck](ambiguity.go) looks for the same requested
term beside different modifiers in two source questions and distinct
evidence clauses. Each clause must also contain a distinguishing term
from its own answer. An omitted modifier may warrant clarification.
A relative clause can state a condition indirectly, so the precheck
defers to the reader there. For example, an early version asked about
a pram described as still open, even though that identifies the unfolded
case. This rule was developed on the same examples it replays.

Across the four consumed periods the combined clarification rules
triggered on 4/16 required cases and 0/192 other current requests. The
library replay caught the visitor and catalogue cases but missed six of
eight required clarifications. Including the earlier direction veto, it
kept all three correct proposals, suppressed the wrong one and required
75 of the original 83 reader calls. No end-to-end savings were measured.
The original study remains failed. The lexical check can miss implicit
conditions and cannot establish full support or resolve refusals.

Run the offline regression tests from the repository root.

```sh
go test -count=1 -v ./examples/reuse-qualification/shadow -run 'TestAmbiguity|TestParallelEvidence'
```
