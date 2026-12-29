# When to look up approved text before asking a model

## What

**Use direct lookup for a reviewed one-to-one catalog.** It matched all
36 answerable requests, withheld text for all 24 required declines and
all 60 additional challenges, with zero model calls. A person must
authorize the entire catalog and confirm the subject of each passage.
This is the most efficient tested option by model usage.

**In the separate model comparison, all four profiles passed the row
checks.** Each reused 12 of 12 paraphrases correctly and answered all 12
changes correctly. Each arm declined 24 of 24 ambiguous or unsupported
requests and replayed 12 of 12 exact repeats. All 12 corrupt-source
controls were rejected. No rework, unknown charges or unattempted rows
were observed in this final trial. These results apply only to the tested
read-only tasks with a reviewed vocabulary.

| Per profile, both lengths | Canonical request, Qwen input / output | Original wording, Qwen input / output |
| --- | ---: | ---: |
| Shared first selection alone | 2,550 / 24 | 2,550 / 24 |
| First selection plus paraphrase | 2,550 / 24 | 5,100 / 48 |
| Complete mix, including source and exact repeat | 5,100 / 48 | 7,650 / 72 |

The mix used 24 versus 36 model calls, one-third fewer Qwen input tokens
and one-third fewer output tokens. It passed separately for short and long
texts. This compares two **model-backed** workflows, both with exact
replay. The benefit depends on the fraction of rephrasings, cache validity
and correct first selections. It does not establish a reduction in customer
cost, latency, human work or errors in production. General free-form reuse
remains unqualified.

## Why this result is narrower than general reuse

The [earlier layout study](layout.md) replayed every paraphrase but missed
one answerable refund change. A correct reuse decision cannot fix a bad
fresh selection. That study, two failed offline screens, an interrupted run
and the [first stopped study](body.md) remain visible. The final test
changed the contract and the population. A pass cannot isolate the effect
of the new prompt or establish performance on unrestricted questions.

### When the catalog is enough

The publisher certifies that a single subject determines one complete
authorized answer. Each approved passage positively mentions exactly one
subject, possibly through a reviewed alias. Draw an edge from each subject
to every passage containing its name or an alias at word boundaries. The
compiler requires three subjects, three passages and exactly one edge at
each vertex. That gives one possible assignment, independent of passage
order. With a single recognized question subject, the corresponding text
can be returned without asking a model. For approved layouts, Go renders
the ordered lines as a paragraph, bullets or numbered steps.

This proves a unique **text association** under the contract. It cannot
prove the assertions are true or the mentions affirmative. Editorial review
is essential. The direct checks reject several common disqualifiers but do
not understand arbitrary negations, exceptions or instructions. “Glass
containers” and “basil leaves” in these fixtures depend on the publisher's
local definitions. In another business those phrases may mean different
things. The call site must select the current authorized scope and review
wording, competing subjects and every alias in context.

### What the direct test measured

On [12 new synthetic records](../../../examples/reuse-qualification/bound-topics.json),
a separate agent supplied [independent labels](../../../examples/reuse-qualification/bound.json)
after the implementation and evidence were frozen. The record author then
reviewed the labels, subjects and layouts. Each of six business families has
a short and a long record. Three changes each involve a fact, role, scenario
or layout. There are 36 complete passages, 36 concept names, 72 aliases and
160 neutral term entries. Reviewing and maintaining them costs human time,
which was not measured. A manually maintained exact map could also require
zero model calls.

| Direct lookup, offline | Observed |
| --- | ---: |
| Source / paraphrase / changed request, exact approved bytes | 12/12 each |
| Exact repeats with identical bytes | 12/12 |
| Ambiguous / unsupported requests withheld | 12/12 each |
| Additional distinct challenge questions withheld | 60/60 |
| Corrupt drafts rejected / stale answers rejected on a change | 12/12 each |
| Model calls / embeddings / broker requests | 0/0/0 |

The first offline test on this Mac took 16.91 ms to build all 12 indexes
and 0.34 ms for the 132 in-memory calls, including repeats and challenges.
This is a single Go fixture timing. It excludes draft checks, authorization,
loading and editorial work. There is no cross-request cache on the direct
path, so those calls do not count as verified broker hits. Do not infer
end-to-end latency, dollars saved or human acceptance from this measurement.

## How the model comparison ran

- The [plan](../../../examples/reuse-qualification/bound-plan.md) and
  separate [model prompt](../../../examples/reuse-qualification/passage/bound.go)
  were frozen before authoring the evidence. Both model paths recognize
  one concept in the same reviewed vocabulary. The model sees the resulting
  question and all three unheaded texts, never the association, labels or
  challenge list. It chooses content and may decline. Go expands the letter
  to approved text. The publisher controls eligible layouts.
- The model comparison does not consult the direct compiler. It measures
  how two applications already using a model handle a second wording. Both
  have one-hour exact replay. One uses the original wording in its identity.
  The other uses the canonical request in the same scoped broker. Prompt,
  policy, budget and model are held constant. The first selection is observed
  once and charged in both comparisons. The mix includes that selection,
  a paraphrase, its exact repeat, a change and two required declines.
  Each record also gets an independent corrupt-source membership check.
- The four profiles repeat the same 12 records on one Apple M5 with 24 GiB,
  Ollama 0.40.3, Qwen 2.5 7B Q4_K_M, temperature zero, thinking off and
  immediate weight release. Idle offers one case at a time. Loaded offers
  pairs. One or two workers share one runtime. Service includes admission
  and preparation. Queue time is separate. Worker clocks can overlap.
  Wall time includes both arms. No paid routes, embeddings, model verification
  or automatic retries. No source aged past its one-hour lifetime. A stale
  or changed snapshot can require another call. The trial did not measure
  expiry rates or throughput across machines.
- Counts refer to distinct records within one profile. The same 12 topics
  across four profiles remain 12 examples. The [report](bound-report.md)
  gives descriptive Wilson intervals per family with only two records each.
  Those intervals and the challenge set cannot bound deployment error.
  Neither a trained classifier nor arbitrary semantic equivalence was tested.

| Profile | Combined wall time | Canonical / original total service | Admission wait, all rows |
| --- | ---: | ---: | ---: |
| Idle, one worker | 134.08 s | 64.75 / 95.05 s | 463 ms |
| Idle, two workers | 139.63 s | 67.01 / 98.05 s | 566 ms |
| Loaded, one worker | 147.37 s | 70.13 / 104.16 s | 540 ms |
| Loaded, two workers | 71.39 s | 56.36 / 83.00 s | 519 ms |

The loaded single-worker queue accumulated 70.56 s of waiting, charged
to the common source phase. No other profile had measurable queue time
at whole-millisecond resolution. In every profile, observed paraphrase
precision and recall were 12/12 (descriptive 95% Wilson interval 75.8–100%).
Coverage was 12/48 (14.9–38.8% interval) across paraphrases, changes and
both types of required declines.

The live runner was built from `f3f594752a632ee418b2ec3d1bfa7fd379e17f93`.
All [576 observations](bound-observations.json) matched the terminal
journal records. The final study used 40,800/384 Qwen input/output tokens
in total. Together with the interrupted and layout trials this is
94,432/838 known plus 8,192/16 still reserved. No unresolved work was
retried. The databases and raw journals remain private.

### Reproduce the checks

From the tagged source, run the following offline. Use the [integration
guide](../../../examples/approved-replies/questions.md) for implementation
and the [first study](body.md) for earlier unresolved work.

```sh
go test -count=1 -v ./examples/reuse-qualification -run 'TestBound|TestRetainedBound'
go run ./examples/reuse-qualification --bound-report docs/benchmarks/reuse-qualification/bound-observations.json
```
