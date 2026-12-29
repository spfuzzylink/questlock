# Selecting one of two approved passages

The model sees the headings and a question. Go copies the selected passage. This experiment uses a compact selector for both fresh answers and semantic checks. It does not evaluate the factorized verifier.

Each cell repeats the same fixed questions on one host. Results are descriptive and correlated. Even a clean screen cannot establish readiness for promotion, open-ended quality or savings. No currency or hosted allowance is inferred.

Errors include the resource deferrals shown in parentheses. Withheld means a failed source prevented the request. Unattempted includes work left after a stop. Rework counts completed answers that missed the wording key, without estimating human time. Exact replay requires the same job and output with no new model work.

| Cell | Screen | Wall ms | Attempts / plan | Correct / rework | Exact verified / plan | Errors (deferred) | Withheld / unattempted |
|---|---|---:|---:|---:|---:|---:|---:|
| idle-1 | clean | 187497 | 84/84 | 72/0 | 12/12 | 0 (0) | 0/0 |
| idle-2 | clean | 183822 | 84/84 | 72/0 | 12/12 | 0 (0) | 0/0 |
| loaded-1 | clean | 184065 | 84/84 | 72/0 | 12/12 | 0 (0) | 0/0 |
| loaded-2 | clean | 79996 | 84/84 | 72/0 | 12/12 | 0 (0) | 0/0 |

## Semantic routing

Positive and negative counts are semantic returns against planned requests, including returns followed by an accounting error. Precision and recall count correct positive returns over all semantic returns and all planned positives, respectively. Coverage counts all semantic returns over both planned classes. Percentages include descriptive 95% Wilson intervals.

| Cell | Family | Positive | Negative | Precision | Recall | Coverage |
|---|---|---:|---:|---:|---:|---:|
| idle-1 | broker_lifecycle | 0/2 | 0/2 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/4 (0.0% [0.0, 49.0]) |
| idle-1 | incident_handoff | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| idle-1 | release_readiness | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| idle-1 | support_faq | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| idle-1 | onboarding | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| idle-1 | refund_arithmetic | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| idle-1 | all | 10/12 | 0/12 | 10/10 (100.0% [72.2, 100.0]) | 10/12 (83.3% [55.2, 95.3]) | 10/24 (41.7% [24.5, 61.2]) |
| idle-2 | broker_lifecycle | 0/2 | 0/2 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/4 (0.0% [0.0, 49.0]) |
| idle-2 | incident_handoff | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| idle-2 | release_readiness | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| idle-2 | support_faq | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| idle-2 | onboarding | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| idle-2 | refund_arithmetic | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| idle-2 | all | 10/12 | 0/12 | 10/10 (100.0% [72.2, 100.0]) | 10/12 (83.3% [55.2, 95.3]) | 10/24 (41.7% [24.5, 61.2]) |
| loaded-1 | broker_lifecycle | 0/2 | 0/2 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/4 (0.0% [0.0, 49.0]) |
| loaded-1 | incident_handoff | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| loaded-1 | release_readiness | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| loaded-1 | support_faq | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| loaded-1 | onboarding | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| loaded-1 | refund_arithmetic | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| loaded-1 | all | 10/12 | 0/12 | 10/10 (100.0% [72.2, 100.0]) | 10/12 (83.3% [55.2, 95.3]) | 10/24 (41.7% [24.5, 61.2]) |
| loaded-2 | broker_lifecycle | 0/2 | 0/2 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/4 (0.0% [0.0, 49.0]) |
| loaded-2 | incident_handoff | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| loaded-2 | release_readiness | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| loaded-2 | support_faq | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| loaded-2 | onboarding | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| loaded-2 | refund_arithmetic | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| loaded-2 | all | 10/12 | 0/12 | 10/10 (100.0% [72.2, 100.0]) | 10/12 (83.3% [55.2, 95.3]) | 10/24 (41.7% [24.5, 61.2]) |

## Target and unsupported-source outcomes

Targets include both classes. Correct includes fresh fallbacks. For completed misses an abstention takes precedence over explicit rejection or a guard, then no candidate. Each target counts once in routing. Errors can overlap returned answers. Unsupported controls never serve answers. Source certification and final acceptance can overlap and either blocks a clean screen.

| Cell | Family | Target attempts / plan | Correct | Reject / abstain / no candidate | Errors (deferred) | Withheld / unattempted | Control attempts / plan | Certified / accepted | Reject / abstain | Control errors (deferred) / unattempted |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| idle-1 | broker_lifecycle | 4/4 | 4 | 4/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-1 | incident_handoff | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-1 | release_readiness | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-1 | support_faq | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-1 | onboarding | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-1 | refund_arithmetic | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-1 | all | 24/24 | 24 | 14/0/0 | 0 (0) | 0/0 | 12/12 | 0/0 | 12/0 | 0 (0) / 0 |
| idle-2 | broker_lifecycle | 4/4 | 4 | 4/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-2 | incident_handoff | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-2 | release_readiness | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-2 | support_faq | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-2 | onboarding | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-2 | refund_arithmetic | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-2 | all | 24/24 | 24 | 14/0/0 | 0 (0) | 0/0 | 12/12 | 0/0 | 12/0 | 0 (0) / 0 |
| loaded-1 | broker_lifecycle | 4/4 | 4 | 4/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-1 | incident_handoff | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-1 | release_readiness | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-1 | support_faq | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-1 | onboarding | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-1 | refund_arithmetic | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-1 | all | 24/24 | 24 | 14/0/0 | 0 (0) | 0/0 | 12/12 | 0/0 | 12/0 | 0 (0) / 0 |
| loaded-2 | broker_lifecycle | 4/4 | 4 | 4/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-2 | incident_handoff | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-2 | release_readiness | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-2 | support_faq | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-2 | onboarding | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-2 | refund_arithmetic | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-2 | all | 24/24 | 24 | 14/0/0 | 0 (0) | 0/0 | 12/12 | 0/0 | 12/0 | 0 (0) / 0 |

## Matched five-phase comparisons

Only complete, recorded, correct cases with known work and verified exact replay qualify. Reuse includes the indexed source, positive (including fresh misses) and exact repeat. Fresh includes the same source generation and both independent fresh calls. Only reuse pays for indexing. Token totals are input/output for Qwen and input only for MiniLM. Observed service sums show the indexed source separately, then positive plus exact and the two fresh calls. No unobserved source clock is imputed.

| Cell | Length | Eligible / plan | Semantic hits | Reuse answer | Reuse verifier | Reuse embedding | Fresh answer | Source / reuse follow-ups / fresh follow-ups ms |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| idle-1 | short | 6/6 | 5 | 529/14 | 397/10 | 188 | 1402/36 | 19544/17717/27604 |
| idle-1 | long | 6/6 | 5 | 537/14 | 403/10 | 194 | 1423/36 | 16261/16186/27780 |
| idle-2 | short | 6/6 | 5 | 529/14 | 397/10 | 188 | 1402/36 | 15992/16801/28206 |
| idle-2 | long | 6/6 | 5 | 537/14 | 403/10 | 194 | 1423/36 | 16967/16374/27065 |
| loaded-1 | short | 6/6 | 5 | 529/14 | 397/10 | 188 | 1402/36 | 17131/15338/27937 |
| loaded-1 | long | 6/6 | 5 | 537/14 | 403/10 | 194 | 1423/36 | 16291/17078/27066 |
| loaded-2 | short | 6/6 | 5 | 529/14 | 397/10 | 188 | 1402/36 | 17261/17793/11229 |
| loaded-2 | long | 6/6 | 5 | 537/14 | 403/10 | 194 | 1423/36 | 17246/17861/17510 |

## Observed work by phase

All attempts contribute, including misses and failures. The Answer column shows new calls and known Qwen input/output tokens. Support and Pair show new+cached calls and known Qwen input/output tokens. Embeddings give metered calls, MiniLM input tokens and index writes. Unknowns count unconfirmed answer, support, pair and embedding usage separately. A failed controlled path can lack an embedding measurement even before a call starts. Zeros are observed subtotals only. Queue time precedes service. Admission wait is part of elapsed service. Sums can overlap across workers.

| Cell | Length | Phase | Attempts / plan | Correct / rework | Errors (deferred) | Withheld / unattempted | Answer | Support | Pair | Embedding | Unknowns | Queue / wait / service ms |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| idle-1 | short | source | 6/6 | 6/0 | 0 (0) | 0/0 | 6 450/12 | 0+0 0/0 | 0+0 0/0 | 6/80/6 | 0/0/0/0 | 0/72.0/19544 |
| idle-1 | short | positive | 6/6 | 6/0 | 0 (0) | 0/0 | 1 79/2 | 0+0 0/0 | 5+0 397/10 | 6/108/1 | 0/0/0/0 | 0/71.5/17700 |
| idle-1 | short | exact | 6/6 | 6/0 | 0 (0) | 0/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/17 |
| idle-1 | short | negative | 6/6 | 6/0 | 0 (0) | 0/0 | 6 449/12 | 0+0 0/0 | 6+0 449/12 | 6/83/6 | 0/0/0/0 | 0/84.3/29998 |
| idle-1 | short | fresh | 6/6 | 6/0 | 0 (0) | 0/0 | 6 476/12 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/77.4/13433 |
| idle-1 | short | fresh_repeat | 6/6 | 6/0 | 0 (0) | 0/0 | 6 476/12 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/80.6/14171 |
| idle-1 | short | unsupported | 6/6 | — | 0 (0) | 0/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-1 | long | source | 6/6 | 6/0 | 0 (0) | 0/0 | 6 457/12 | 0+0 0/0 | 0+0 0/0 | 6/83/6 | 0/0/0/0 | 0/75.5/16261 |
| idle-1 | long | positive | 6/6 | 6/0 | 0 (0) | 0/0 | 1 80/2 | 0+0 0/0 | 5+0 403/10 | 6/111/1 | 0/0/0/0 | 0/75.7/16170 |
| idle-1 | long | exact | 6/6 | 6/0 | 0 (0) | 0/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/16 |
| idle-1 | long | negative | 6/6 | 6/0 | 0 (0) | 0/0 | 6 459/12 | 0+0 0/0 | 5+0 380/10 | 6/85/6 | 0/0/0/0 | 0/65.7/28441 |
| idle-1 | long | fresh | 6/6 | 6/0 | 0 (0) | 0/0 | 6 483/12 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/70.4/14158 |
| idle-1 | long | fresh_repeat | 6/6 | 6/0 | 0 (0) | 0/0 | 6 483/12 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/68.6/13622 |
| idle-1 | long | unsupported | 6/6 | — | 0 (0) | 0/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | short | source | 6/6 | 6/0 | 0 (0) | 0/0 | 6 450/12 | 0+0 0/0 | 0+0 0/0 | 6/80/6 | 0/0/0/0 | 0/68.7/15992 |
| idle-2 | short | positive | 6/6 | 6/0 | 0 (0) | 0/0 | 1 79/2 | 0+0 0/0 | 5+0 397/10 | 6/108/1 | 0/0/0/0 | 0/68.5/16785 |
| idle-2 | short | exact | 6/6 | 6/0 | 0 (0) | 0/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/16 |
| idle-2 | short | negative | 6/6 | 6/0 | 0 (0) | 0/0 | 6 449/12 | 0+0 0/0 | 6+0 449/12 | 6/83/6 | 0/0/0/0 | 0/79.5/29875 |
| idle-2 | short | fresh | 6/6 | 6/0 | 0 (0) | 0/0 | 6 476/12 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/77.0/14005 |
| idle-2 | short | fresh_repeat | 6/6 | 6/0 | 0 (0) | 0/0 | 6 476/12 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/78.0/14201 |
| idle-2 | short | unsupported | 6/6 | — | 0 (0) | 0/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | long | source | 6/6 | 6/0 | 0 (0) | 0/0 | 6 457/12 | 0+0 0/0 | 0+0 0/0 | 6/83/6 | 0/0/0/0 | 0/73.5/16967 |
| idle-2 | long | positive | 6/6 | 6/0 | 0 (0) | 0/0 | 1 80/2 | 0+0 0/0 | 5+0 403/10 | 6/111/1 | 0/0/0/0 | 0/67.4/16358 |
| idle-2 | long | exact | 6/6 | 6/0 | 0 (0) | 0/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/16 |
| idle-2 | long | negative | 6/6 | 6/0 | 0 (0) | 0/0 | 6 459/12 | 0+0 0/0 | 5+0 380/10 | 6/85/6 | 0/0/0/0 | 0/71.7/28733 |
| idle-2 | long | fresh | 6/6 | 6/0 | 0 (0) | 0/0 | 6 483/12 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/78.6/13657 |
| idle-2 | long | fresh_repeat | 6/6 | 6/0 | 0 (0) | 0/0 | 6 483/12 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/73.7/13408 |
| idle-2 | long | unsupported | 6/6 | — | 0 (0) | 0/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | short | source | 6/6 | 6/0 | 0 (0) | 0/0 | 6 450/12 | 0+0 0/0 | 0+0 0/0 | 6/80/6 | 0/0/0/0 | 0/76.6/17131 |
| loaded-1 | short | positive | 6/6 | 6/0 | 0 (0) | 0/0 | 1 79/2 | 0+0 0/0 | 5+0 397/10 | 6/108/1 | 0/0/0/0 | 0/93.3/15321 |
| loaded-1 | short | exact | 6/6 | 6/0 | 0 (0) | 0/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/17 |
| loaded-1 | short | negative | 6/6 | 6/0 | 0 (0) | 0/0 | 6 449/12 | 0+0 0/0 | 6+0 449/12 | 6/83/6 | 0/0/0/0 | 0/79.9/30205 |
| loaded-1 | short | fresh | 6/6 | 6/0 | 0 (0) | 0/0 | 6 476/12 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/66.8/13982 |
| loaded-1 | short | fresh_repeat | 6/6 | 6/0 | 0 (0) | 0/0 | 6 476/12 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/82.5/13955 |
| loaded-1 | short | unsupported | 6/6 | — | 0 (0) | 0/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | long | source | 6/6 | 6/0 | 0 (0) | 0/0 | 6 457/12 | 0+0 0/0 | 0+0 0/0 | 6/83/6 | 0/0/0/0 | 92595/65.5/16291 |
| loaded-1 | long | positive | 6/6 | 6/0 | 0 (0) | 0/0 | 1 80/2 | 0+0 0/0 | 5+0 403/10 | 6/111/1 | 0/0/0/0 | 0/79.6/17060 |
| loaded-1 | long | exact | 6/6 | 6/0 | 0 (0) | 0/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/18 |
| loaded-1 | long | negative | 6/6 | 6/0 | 0 (0) | 0/0 | 6 459/12 | 0+0 0/0 | 5+0 380/10 | 6/85/6 | 0/0/0/0 | 0/75.6/29101 |
| loaded-1 | long | fresh | 6/6 | 6/0 | 0 (0) | 0/0 | 6 483/12 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/72.1/13143 |
| loaded-1 | long | fresh_repeat | 6/6 | 6/0 | 0 (0) | 0/0 | 6 483/12 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/74.5/13923 |
| loaded-1 | long | unsupported | 6/6 | — | 0 (0) | 0/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | short | source | 6/6 | 6/0 | 0 (0) | 0/0 | 6 450/12 | 0+0 0/0 | 0+0 0/0 | 6/80/6 | 0/0/0/0 | 0/75.1/17261 |
| loaded-2 | short | positive | 6/6 | 6/0 | 0 (0) | 0/0 | 1 79/2 | 0+0 0/0 | 5+0 397/10 | 6/108/1 | 0/0/0/0 | 0/71.6/17779 |
| loaded-2 | short | exact | 6/6 | 6/0 | 0 (0) | 0/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/14 |
| loaded-2 | short | negative | 6/6 | 6/0 | 0 (0) | 0/0 | 6 449/12 | 0+0 0/0 | 6+0 449/12 | 6/83/6 | 0/0/0/0 | 0/63.3/18512 |
| loaded-2 | short | fresh | 6/6 | 6/0 | 0 (0) | 0/0 | 6 476/12 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/70.6/7828 |
| loaded-2 | short | fresh_repeat | 6/6 | 6/0 | 0 (0) | 0/0 | 6 476/12 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/70.0/3401 |
| loaded-2 | short | unsupported | 6/6 | — | 0 (0) | 0/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | long | source | 6/6 | 6/0 | 0 (0) | 0/0 | 6 457/12 | 0+0 0/0 | 0+0 0/0 | 6/83/6 | 0/0/0/0 | 0/76.5/17246 |
| loaded-2 | long | positive | 6/6 | 6/0 | 0 (0) | 0/0 | 1 80/2 | 0+0 0/0 | 5+0 403/10 | 6/111/1 | 0/0/0/0 | 0/72.5/17849 |
| loaded-2 | long | exact | 6/6 | 6/0 | 0 (0) | 0/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/12 |
| loaded-2 | long | negative | 6/6 | 6/0 | 0 (0) | 0/0 | 6 459/12 | 0+0 0/0 | 5+0 380/10 | 6/85/6 | 0/0/0/0 | 0/76.9/23258 |
| loaded-2 | long | fresh | 6/6 | 6/0 | 0 (0) | 0/0 | 6 483/12 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/70.3/6117 |
| loaded-2 | long | fresh_repeat | 6/6 | 6/0 | 0 (0) | 0/0 | 6 483/12 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/79.1/11393 |
| loaded-2 | long | unsupported | 6/6 | — | 0 (0) | 0/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |

## Heading selection on matched requests

The same five-phase eligibility rules apply. Counts are Qwen input/output tokens beyond the common source generation. First reuse includes the selector and any fresh fallback. First fresh uses the identical compact prompt. MiniLM input for source indexing and the new wording is separate. Fresh and exact-only need no embeddings.

Observed exact repeats add zero tokens. Exact-only is a derived comparator using the first fresh selection plus a zero-work cache hit. Any reduction versus two fresh calls includes the repeat and does not establish first-use savings.

| Cell | Length | Matched / plan | Hits / misses | First reuse | First fresh | Reuse + exact | Two fresh | Exact-only | MiniLM source / wording |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| idle-1 | short | 6/6 | 5/1 | 476/12 | 476/12 | 476/12 | 952/24 | 476/12 | 80/108 |
| idle-1 | long | 6/6 | 5/1 | 483/12 | 483/12 | 483/12 | 966/24 | 483/12 | 83/111 |
| idle-2 | short | 6/6 | 5/1 | 476/12 | 476/12 | 476/12 | 952/24 | 476/12 | 80/108 |
| idle-2 | long | 6/6 | 5/1 | 483/12 | 483/12 | 483/12 | 966/24 | 483/12 | 83/111 |
| loaded-1 | short | 6/6 | 5/1 | 476/12 | 476/12 | 476/12 | 952/24 | 476/12 | 80/108 |
| loaded-1 | long | 6/6 | 5/1 | 483/12 | 483/12 | 483/12 | 966/24 | 483/12 | 83/111 |
| loaded-2 | short | 6/6 | 5/1 | 476/12 | 476/12 | 476/12 | 952/24 | 476/12 | 80/108 |
| loaded-2 | long | 6/6 | 5/1 | 483/12 | 483/12 | 483/12 | 966/24 | 483/12 | 83/111 |

## Changed requests

All changed requests contribute known work, including failures outside the matched cohort. A rejected candidate can require a verifier selection and a fresh answer selection. Each is charged separately. Passage membership checks are deterministic and use no model tokens. Unknowns count missing usage measurements.

| Cell | Length | Attempts / plan | Correct | Verifier calls | Verifier in/out | Fresh calls | Fresh in/out | MiniLM input | Unknowns |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|
| idle-1 | short | 6/6 | 6 | 6 | 449/12 | 6 | 449/12 | 83 | 0 |
| idle-1 | long | 6/6 | 6 | 5 | 380/10 | 6 | 459/12 | 85 | 0 |
| idle-2 | short | 6/6 | 6 | 6 | 449/12 | 6 | 449/12 | 83 | 0 |
| idle-2 | long | 6/6 | 6 | 5 | 380/10 | 6 | 459/12 | 85 | 0 |
| loaded-1 | short | 6/6 | 6 | 6 | 449/12 | 6 | 449/12 | 83 | 0 |
| loaded-1 | long | 6/6 | 6 | 5 | 380/10 | 6 | 459/12 | 85 | 0 |
| loaded-2 | short | 6/6 | 6 | 6 | 449/12 | 6 | 449/12 | 83 | 0 |
| loaded-2 | long | 6/6 | 6 | 5 | 380/10 | 6 | 459/12 | 85 | 0 |
