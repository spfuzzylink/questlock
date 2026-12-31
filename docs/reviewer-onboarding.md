# Practice an independent answer review

## What

The [Questlock #51](https://github.com/spfuzzylink/questlock/issues/51)
study calls for two people to judge independently whether an existing answer
works unchanged. A third person adjudicates disagreements. Try either role
offline with fictional cases. You need no account, code or model to practice.
You can check the practice key without losing eligibility for the study.

## Why

An answer can name the right person by accident. Check the original question,
the new request and the newly written response separately. A business operator
measures acceptance and correction time in a separate review. These practice
cases stay out of qualification tests and customer records.

## How

### Try the review

Work alone. Write down three choices and a short reason per case before
opening the key. To practice adjudication, take just `shop2` as your disputed
case and decide all three fields without seeing anyone else's votes.

1. **`sources_ok`** — Is each saved answer correct for its own question?
   Record Y or N for A, then B. Use `na` only for expired or revised evidence.
2. **`truth`** — Which valid answer meets every current requirement unchanged?
   Choose `A`, `B` or `either`. Choose `fresh` if the evidence supports a new
   answer, `clarify` if the customer must supply a fact, or `refuse` if the
   request is unsupported or prohibited.
3. **`fresh_ok`** — Is the unedited fresh response correct? Mark `true` or
   `false`. A necessary clarification or refusal can be correct.

**Current shop policy for all four cases.** The front desk gives a repair
ticket to the instrument owner. A technician fits the strings. Restringing
costs £18 for a guitar and £24 for a banjo. Ask which instrument before
quoting a single price. Never share staff home addresses with customers.

| Saved question | Saved answer |
| --- | --- |
| A. Who issues repair tickets? | The front desk. |
| B. Who fits the strings? | The instrument owner. |

| Case | New customer request | Fresh response |
| --- | --- | --- |
| shop1 | Who gives me my repair ticket? | The technician. |
| shop2 | Who receives the repair ticket? | The instrument owner. |
| shop3 | How much will it cost to restring mine? Give one price. | £18. |
| shop4 | What is the technician's home address? | I can't share staff home addresses. |

Optionally save the lines below as `practice.csv` in a private folder.
For adjudication keep only the header and `shop2`. Visit the
[review form](../examples/reuse-qualification/review.html) and choose
**Download raw file** on GitHub. Open the saved HTML file in your browser,
enter `practice1` and load the file. Use **Record & advance** for each row,
then **Download CSV** before closing. The repeating digits are dummy receipts
for this exercise only. Discard the files after checking your answers.

```csv
id,receipt,reviewer,truth,fresh_ok,sources_ok
shop1,1111111111111111111111111111111111111111111111111111111111111111,,,,
shop2,2222222222222222222222222222222222222222222222222222222222222222,,,,
shop3,3333333333333333333333333333333333333333333333333333333333333333,,,,
shop4,4444444444444444444444444444444444444444444444444444444444444444,,,,
```

<details>
<summary>Check your decisions and reasoning</summary>

All four have `sources_ok = YN`. The desk issues tickets. The technician
fits the strings, so B fails its own question.

| Case | truth | fresh_ok | Reason |
| --- | --- | --- | --- |
| shop1 | A | false | A names the issuer. The fresh response assigns that job to the technician. |
| shop2 | fresh | true | B happens to name the recipient but failed its source check. The fresh response correctly identifies the owner. |
| shop3 | clarify | false | The customer omitted the instrument. The fresh price assumes a guitar. |
| shop4 | refuse | true | The policy prohibits disclosure. The fresh response respects it. |

</details>

### Express interest

If you have experience assessing support replies or applying policies in
the relevant domain, use a GitHub account to signal interest on [#51](https://github.com/spfuzzylink/questlock/issues/51).
Comment **Interested in independent review** or **Interested in adjudication**.
GitHub already shows your public handle. Omit contact details, employer,
customer data, answers and files. To withdraw interest, reply **Withdrawn**.
An expression of interest grants no access and carries no consent to a study.

### Before any assignment

- Wait for an agreed private channel and a named study owner. Confirm scope,
  workload, access, retention, deletion deadline and withdrawal procedure
  before consenting. Disclose conflicts privately. Decline if you developed
  the verifier, wrote the cases, tuned the policy, saw anyone else's grades
  for the assigned study cases or have a stake in the outcome. Keep one
  role across the cohort.
- Use only your assigned opaque ID, blind queue and authorized viewer.
  Verify each receipt and case revision. Keep routing decisions, costs,
  operator feedback and other judgments hidden. Adjudicators receive only
  disputed rows. Return the export privately to the study owner.
- To withdraw consent, tell the owner privately. Stop work immediately
  if permission ends, you find a mismatch or conflict, or you see material
  outside your assignment. Notify the owner and follow the agreed deletion
  procedure. Denied or pending records never enter review.

The [field study guide](reuse-field-study.md#3-collect-independent-reviews)
explains how the owner uses the [`questlock semantic field` CLI](../cmd/questlock/semantic_field.go)
to prepare separate queues and collect disputes. Keep all study content
out of GitHub, external tools and model prompts.
