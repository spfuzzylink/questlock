# Check a support reply against the ticket

## What

A member says “I can't join.” If no invitation arrived, they may need to
check the delivery address. An expired link needs a replacement. An owner
can issue one, but a member must request one. All three replies can be
approved and still be wrong for this ticket.

## Why

Use this path when the application already knows the deciding facts.
Questlock can select an approved response or check a draft without a
model, an embedding, a cache or a running broker. If delivery status is
missing, an agent can ask for that one detail before giving instructions.
The caller still owns authorization, fact accuracy, catalog review, and
the decision to send. Never promote a model's guess to a trusted fact.

For different phrasings inside a reviewed topic, see
[question keys](questions.md). That check prepares a lookup from a
request. It cannot establish ticket facts or permissions.

## How

Try the self-contained demo with `questlock reply quest`. To use the
[three-rule example](invitations.json), run the following from the source
or extracted native archive with the binary on PATH.

```sh
catalog=examples/approved-replies/invitations.json
questlock reply --catalog "$catalog" --scope support/invitations \
  --fact audience=member --fact delivery=expired
questlock reply --catalog "$catalog" --scope support/invitations \
  --fact audience=member
```

The first result has status `ready`, ID `expired-invitation` and the exact
text “Ask the workspace owner for a new invitation link.” The second is
`clarify` with `missing` set to `["delivery"]` and no text. Check an existing
draft by adding `--candidate PATH`. Even a trailing newline matters.

| Decision | Next step |
| --- | --- |
| `ready` | Use the returned approved text in the authorized workflow. |
| `clarify` | Obtain the listed missing fields from an authoritative source. |
| `conflict` | Resolve duplicate keys, even if their values agree. |
| `unsupported` | Route a combination or key outside the catalog to a person. |
| `invalid` | Check scope, identifiers and input limits. |
| `mismatch` | Withhold the draft. Recheck current facts and wording. |

**Only use text when the process succeeds and the JSON status is `ready`.**
A valid decision, including a refusal, exits successfully. Bad flags, file
errors and malformed catalogs fail the command. Use regular UTF-8 files
in a trusted directory. The CLI limits catalog JSON to 256 rules in 2 MiB and a candidate
to 16 KiB. Use non-sensitive identifiers on the command line. Other local
users or logs may see arguments. No ticket, model or messaging system is contacted.

### Go

```sh
go get github.com/spfuzzylink/questlock/replies@v0.19.0
```

```go
package main

import (
    "fmt"
    "github.com/spfuzzylink/questlock/replies"
)

func main() {
    const scope = "support/invitations"
    facts := []replies.Fact{{Key: "audience", Value: "member"}, {Key: "delivery", Value: "expired"}}
    catalog, err := replies.New(scope, []replies.Rule{{
        ID: "expired-invitation", When: facts,
        Text: "Ask the workspace owner for a new invitation link.",
    }})
    if err != nil { panic(err) }
    fmt.Println(catalog.Resolve(scope, facts).Text)
    fmt.Println(catalog.Verify(scope, facts, "Check your spam folder.").Status) // mismatch
}
```

Build one immutable catalog per authorized scope. The Go API accepts 1–1,024 rules with
unique IDs and unique combinations of the same 1–16 keys. Include **every**
fact that can change the instruction. There are no defaults or wildcards.
Keys, values and IDs use 1–64 lowercase ASCII letters, digits, periods,
underscores or hyphens and start with a letter or digit. Scopes join such
labels with slashes and have a 256-byte limit. Approved text is bounded to
16 KiB per rule and 1 MiB total. Catalog revision changes with wording,
scope, IDs or conditions, independently of ordering.

Use the current snapshot and refresh facts before serving a draft. A
revision identifies content. It conveys neither access nor freshness.
An incomplete rule set, misclassified ticket or stale permission can
still produce the wrong instruction. For open-ended questions see the
[experimental evaluation](../../docs/benchmarks/reuse-qualification/body.md).
