# Reuse a question when the deciding fact stays the same

## What

A customer writes “My invitation never arrived. What should I do?” Another
asks for “guidance for a missing invite.” An application handling invitation
delivery can treat both as one lookup. “My link expired” needs a different
lookup. “What should I do about my invitation?” needs clarification.

Try the distinction offline with `questlock question quest`. The command
shows the prepared questions and refusals. It makes no model or broker
requests, sends no messages and cannot grant access.

## Why

A list of approved full questions requires anticipating every sentence.
Similarity can miss the one word that matters. For **one read-only topic
with one exhaustive distinction**, a domain owner can review individual
terms instead. Different phrasings then share the same broker request.
The first successful selection still needs a correct answer. A bad initial
selection can be repeated. This path provides no protection against an
inaccurate or incomplete vocabulary.

If the application already knows the facts and the mapping to replies,
use the [direct catalog](README.md). No model selection is needed there.

## How

Review the [invitation topic](invitation-topic.json). It describes an
application already in the correct support queue with an authorized reader.
It does not establish their identity, account, delivery state or permissions.
The example topic has two decisive concepts. The word “invite” is neutral
inside that topic. “Never arrived” is an alias for “missing.”

```sh
printf '%s\n' 'My invitation never arrived. What should I do?' > question.txt
questlock question --topic examples/approved-replies/invitation-topic.json --input question.txt
```

A successful command returns JSON. Only `matched` supplies a canonical
question. `clarify`, `conflict` and `unsupported` withhold it. On those
statuses or an error, ask for clarification or hand off to a person.
The CLI takes regular UTF-8 files in an operator-controlled directory.
The topic file is limited to 64 KiB. The question may contain up to 2,048
bytes and 96 words, with an optional final line ending.

### Go integration

Install `github.com/spfuzzylink/questlock/questions@v0.19.0` and
`github.com/spfuzzylink/questlock/examples/reuse-qualification/passage@v0.19.0`.
For a topic with three approved bodies, build a request like this.

```go
func prepare(d questions.Definition, approved []string, input, model string,
    budget inference.TokenBudget) (delegation.Request, questions.Decision, error) {
    topic, err := questions.Compile(d)
    if err != nil {
        return delegation.Request{}, questions.Decision{}, err
    }
    record, err := passage.FromBodies(approved)
    if err != nil {
        return delegation.Request{}, questions.Decision{}, err
    }
    return record.TopicRequest(topic, "support-desk", input, model, budget)
}
```

Use this helper only after authorizing **all three** alternatives and
selecting the correct topic. The two-value CLI vocabulary is a parsing
demo. For a three-way example see the
[reviewed topics](../reuse-qualification/topics.json). On error or any
status other than `matched`, discard the empty request. On a match, run
the request through the normal delegation router using the same record's
`Provider`, scoped broker and bounded admission. See the
[worker example](../reuse-qualification/protocol.go) for outcome recording.
Only use a successful checked response. Keep pending and uncertain work
for reconciliation. Do not change identities to bypass those checks.

The canonical question consists of the topic and the one recognized
concept. The request revision binds every passage, the reviewed vocabulary
and the policy. Under otherwise identical scope and settings, equal
canonical questions produce identical requests. The ordinary exact cache
still enforces scope, provenance and its one-hour lifetime. Check the
broker result before claiming a hit. A change to wording, topics, model
settings or policy can require a new selection. No verifier or embedding
is required for this path.

### Limits of the contract

- Use a separate topic for each independent decision. Include all pertinent
  facts in scope. If both role and invitation status can vary independently,
  use a trusted multi-field catalog or another workflow. Do not drop one.
- This is a closed English vocabulary. The parser accepts lower-case ASCII
  vocabulary words and phrases, ignoring input case and some punctuation.
  It checks for one concept, including overlaps, and accounts for the
  remaining words using reviewed topic terms and a
  [fixed vocabulary](../../questions/topic.go). It declines unknown words.
  Keep aliases unique. Never mark a qualification, negation, number or
  audience as neutral. Reviewers must consider word order and homonyms.
- This is a lookup language. A bag of recognized words cannot establish
  unrestricted semantic equivalence, handle role reversal or prove that a
  user intended a lookup. Keep commands, open-ended questions, disputed
  facts, untrusted topic definitions and multi-intent requests outside it.
- The [experiment](../reuse-qualification/intent-plan.md) compares against
  the same guarded selector cached by the original wording. It gives no
  price or human-effort comparison to pre-mapping replies.
