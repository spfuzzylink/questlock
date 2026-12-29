# Reuse a question when the deciding fact stays the same

## What

A customer writes “My invitation never arrived. What should I do?” Another
asks for “guidance for a missing invite.” An application handling invitation
delivery can treat both as one lookup. “My link expired” needs a different
lookup. “What should I do about my invitation?” needs clarification.

Try the distinction offline with `questlock question quest`. The command
shows the prepared questions, approved replies and refusals. It makes no model or broker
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

### Serve a reviewed passage directly

A support team may have complete, approved replies where the words in
each reply identify its subject. For an authorized member, try the
[three invitation replies](invitations-reviewed.json) with a question.

```sh
printf '%s\n' 'My invitation never arrived. What should I do?' > question.txt
questlock question --reviewed examples/approved-replies/invitations-reviewed.json --input question.txt
```

Look for `matched` and the approved text about checking spam and the delivery
address. Try “My link expired” to get the replacement instructions. Omitting
the status gives `clarify` and no text. Nothing is sent. Only use text on
a successful exit and a matched decision. Both modes accept trusted local
configuration files of up to 64 KiB.

For Go applications compile once per published catalog. Install
`github.com/spfuzzylink/questlock/examples/reuse-qualification/passage@v0.19.0`.
Use a reviewed `questions.Definition` and three authorized UTF-8 strings.

```go
index, err := passage.BindReviewed(definition, bodies, false)
if err != nil {
    return err
}
text, decision := index.Lookup(input)
if decision.Status == "matched" {
    fmt.Println(text)
}
```

Use `index.Verify(input, draft)` to check the exact bytes of a proposed
reply instead. A refusal never verifies a draft. The index is immutable.
Use the current authorized index for each request. Retire old indexes
when access or wording changes. The revision identifies its contents and
does not check authorization or freshness. There is no broker, persisted
answer, model call or automatic timeout on this path.

**The publisher must attest to a one-to-one correspondence.** Every
passage must mention its own concept positively, completely and
unconditionally, with no mention of a competing concept. Each name must
work on its own as a lookup. The compiler requires exactly three concepts
and three distinct bodies (16 KiB combined). It checks whole names and
aliases at word boundaries, refuses missing and competing associations,
and rejects common conditional, negative and cross-reference markers.
Those checks cannot establish meaning. For example, a sentence saying a
role was reassigned can still mention the old role. Review every change.
Use the trusted [fact catalog](README.md) for rules involving multiple
fields, permissions or fluctuating ticket state.

Set `layouts` to true in the catalog or pass true to `BindReviewed` only
when all three presentations below are approved. A direct lookup then
requires an explicit presentation as well as a subject. Reserve the words
"paragraph", "prose", "bullet points", "bullets", "bulleted list",
"numbered steps", "numbered list" and "numbered items" exclusively for
presentation. Using these as names or aliases can make them unreachable.
The direct index holds every rendering. Its revision and the canonical
business question can therefore be the same for different output formats.
**Do not cache direct results by that pair.** Call `Lookup` or `Verify`
with the complete input each time.

### Model-backed Go integration

Install `github.com/spfuzzylink/questlock/questions@v0.19.0` and
`github.com/spfuzzylink/questlock/examples/reuse-qualification/passage@v0.19.0`.
Configure [passage.Local](../reuse-qualification/passage/local.go) with a
scoped broker, authorized local Ollama provider, model, daily budget and
resource gate. For a topic with three approved bodies, use the following
helper. In a service you can compile the reviewed configuration once.

```go
func lookup(ctx context.Context, local passage.Local, d questions.Definition,
    approved []string, input string) (delegation.Result, questions.Decision, error) {
    topic, err := questions.Compile(d)
    if err != nil {
        return delegation.Result{}, questions.Decision{}, err
    }
    record, err := passage.FromBodies(approved)
    if err != nil {
        return delegation.Result{}, questions.Decision{}, err
    }
    return record.AnswerTopic(ctx, local, topic, "support-desk", input)
}
```

This example uses `FromBodies`, which asks the model to check whether a
unique supported answer exists. The [final comparison](../../docs/benchmarks/reuse-qualification/bound.md)
instead used `FromExhaustiveBodies` with a different selection prompt.
That research contract requires the publisher to guarantee exactly one
complete answer for each recognized subject before selection. Its measured
quality does not apply to the general `FromBodies` example.

Use this helper only after authorizing **all three** alternatives and
selecting the correct topic. The two-value CLI vocabulary is a parsing
demo. For three-way examples see the
[reviewed topics](../reuse-qualification/lookup-topics.json). Require a nil
error, a `matched` decision and a successful checked response before using
`result.Response.Text`. Unmatched requests return an empty result without
contacting the broker or model. Keep pending and uncertain work for
reconciliation. Do not change identities to bypass those checks.

The canonical question consists of the topic and the one recognized
concept. The request revision binds every passage, the reviewed vocabulary
and the policy. Under otherwise identical scope and settings, equal
canonical questions produce identical requests. The ordinary exact cache
still enforces scope, provenance and its one-hour lifetime. Check the
broker result before claiming a hit. A change to wording, topics, model
settings or policy can require a new selection. No verifier or embedding
is required for this path.

### Keep meaning and presentation separate

Some readers need a numbered checklist, others need a paragraph. If the
publisher approves both along with dash bullets, supply three passages,
each with two or more complete sentences on separate lines. Reserve the
layout phrases in the [renderer](../reuse-qualification/passage/layout.go).
For this contract replace the final call to `AnswerTopic` with the following.

```go
return record.AnswerLayout(ctx, local, topic, "support-desk", input)
```

For lower-level integration use `TopicRequest` or `LayoutRequest` and
the normal router with outcome recording. With `LayoutRequest`, use
**the returned record** and its provider to execute the request. The
model chooses content from the original three passages. Go renders the
selected lines in the requested layout. A different presentation changes
request identity even if the canonical business question stays the same.
Missing or conflicting presentations withhold the request. Never use the
canonical question alone as a cache key.

### Limits of the contract

- Use a separate topic for each independent decision. Include all pertinent
  facts in scope. If both role and invitation status can vary independently,
  use a trusted multi-field catalog or another workflow. Do not drop one.
- This is a closed English vocabulary. The parser accepts lower-case ASCII
  vocabulary words and phrases, ignoring input case and some punctuation.
  It checks for one concept, including overlaps, and accounts for the
  remaining words using reviewed topic terms and a
  [fixed vocabulary](../../questions/topic.go). It declines unknown words.
  Identity and leading yes/no questions are outside the contract.
  A conservative action guard can refuse a genuine lookup addressed to
  someone else. It also blocks the word "mail" in "mail delivery". Test
  aliases in context before publishing a vocabulary.
  Keep aliases unique. Never mark a qualification, negation, number or
  audience as neutral. Reviewers must consider word order and homonyms.
- This is a lookup language. A bag of recognized words cannot establish
  unrestricted semantic equivalence, handle role reversal or prove that a
  user intended a lookup. Keep commands, open-ended questions, disputed
  facts, untrusted topic definitions and multi-intent requests outside it.
- The [experiment](../reuse-qualification/bound-plan.md) compares against
  the same guarded selector cached by the original wording. It gives no
  price or human-effort comparison to pre-mapping replies.
