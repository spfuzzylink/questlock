# Matched waterfront stages

Run `go run ./examples/reuse-qualification/shadow/cmd --stages examples/reuse-qualification/shadow/testdata/tide`
from the repository root for offline JSON. [Serving remains blocked](screens.md).

Each profile repeats the same cases. First use includes one quarter of
reader startup (`ColdMS`) and on-demand shared source qualification
(`SourceReadsPerOrg`, including zero-read organizations). Source answers
already existed. Their generation and a deployment index were unmeasured.

Within each organization use fixture order and the explicit paraphrase
tag, independent of eligibility or success. Each profile has 14 first
and four later paraphrases, 34 other current requests, one expired and
one revised request. An organization's first target can be a changed
request. Denied and pending stops are separate.

Fresh includes admission. Queue is separate and may overlap service.
Target reads include zero-read skips. Pairs give nearest-rank p50/p95.
Fallback and avoided work partition fresh time. Exact repeats overlap
all groups and cancel between arms. Reader source and target times,
reader wait and unallocated overhead sum to CostUS. Shared work and
overhead cannot be assigned to individual requests, so these component
percentiles cannot establish end-to-end policy latency.

Savings and first profitable request counts reuse the [matched model](contrast_cost.go)
at the observed mix. IncludingDevelopment adds the prior measurement
run once across four profiles. Neither scenario measures human acceptance.


Each profile proposed reuse for 4/14 first paraphrases, 0/4 later ones,
2/34 changed requests and neither invalidation. At zero added human penalty
and including development measurements, the descriptive lower estimates
were −265.7, −264.6, −265.1 and −224.8 milliseconds saved per permitted
request in idle-1, idle-2, loaded-1 and loaded-2 order. Projected first
profitable request counts at the same average mix were 156, 150, 153 and
65. These projections do not imply a positive lower bound at those counts.
