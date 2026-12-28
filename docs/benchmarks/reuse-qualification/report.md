# Free-form reuse screen

Each cell repeats the same fixed questions on one host. Results are descriptive and correlated. Even a clean screen cannot establish readiness for promotion, open-ended quality or savings. No currency or hosted allowance is inferred.

Errors include the resource deferrals shown in parentheses. Withheld means a failed source prevented the request. Unattempted includes work left after a stop. Rework counts completed answers that missed the wording key, without estimating human time. Exact replay requires the same job and output with no new model work.

| Cell | Screen | Wall ms | Attempts / plan | Correct / rework | Exact verified / plan | Errors (deferred) | Withheld / unattempted |
|---|---|---:|---:|---:|---:|---:|---:|
| idle-1 | blocked | 341450 | 66/84 | 40/14 | 6/12 | 0 (0) | 18/0 |
| idle-2 | blocked | 337426 | 66/84 | 40/14 | 6/12 | 0 (0) | 18/0 |
| loaded-1 | blocked | 371094 | 66/84 | 40/14 | 6/12 | 0 (0) | 18/0 |
| loaded-2 | blocked | 231671 | 66/84 | 40/14 | 6/12 | 0 (0) | 18/0 |

## Semantic routing

Positive and negative counts are semantic returns against planned requests, including returns followed by an accounting error. Precision and recall count correct positive returns over all semantic returns and all planned positives, respectively. Coverage counts all semantic returns over both planned classes. Percentages include descriptive 95% Wilson intervals.

| Cell | Family | Positive | Negative | Precision | Recall | Coverage |
|---|---|---:|---:|---:|---:|---:|
| idle-1 | broker_lifecycle | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| idle-1 | incident_handoff | 0/2 | 0/2 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/4 (0.0% [0.0, 49.0]) |
| idle-1 | release_readiness | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| idle-1 | support_faq | 1/2 | 0/2 | 1/1 (100.0% [20.7, 100.0]) | 1/2 (50.0% [9.5, 90.5]) | 1/4 (25.0% [4.6, 69.9]) |
| idle-1 | onboarding | 1/2 | 0/2 | 1/1 (100.0% [20.7, 100.0]) | 1/2 (50.0% [9.5, 90.5]) | 1/4 (25.0% [4.6, 69.9]) |
| idle-1 | refund_arithmetic | 0/2 | 0/2 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/4 (0.0% [0.0, 49.0]) |
| idle-1 | all | 6/12 | 0/12 | 6/6 (100.0% [61.0, 100.0]) | 6/12 (50.0% [25.4, 74.6]) | 6/24 (25.0% [12.0, 44.9]) |
| idle-2 | broker_lifecycle | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| idle-2 | incident_handoff | 0/2 | 0/2 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/4 (0.0% [0.0, 49.0]) |
| idle-2 | release_readiness | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| idle-2 | support_faq | 1/2 | 0/2 | 1/1 (100.0% [20.7, 100.0]) | 1/2 (50.0% [9.5, 90.5]) | 1/4 (25.0% [4.6, 69.9]) |
| idle-2 | onboarding | 1/2 | 0/2 | 1/1 (100.0% [20.7, 100.0]) | 1/2 (50.0% [9.5, 90.5]) | 1/4 (25.0% [4.6, 69.9]) |
| idle-2 | refund_arithmetic | 0/2 | 0/2 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/4 (0.0% [0.0, 49.0]) |
| idle-2 | all | 6/12 | 0/12 | 6/6 (100.0% [61.0, 100.0]) | 6/12 (50.0% [25.4, 74.6]) | 6/24 (25.0% [12.0, 44.9]) |
| loaded-1 | broker_lifecycle | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| loaded-1 | incident_handoff | 0/2 | 0/2 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/4 (0.0% [0.0, 49.0]) |
| loaded-1 | release_readiness | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| loaded-1 | support_faq | 1/2 | 0/2 | 1/1 (100.0% [20.7, 100.0]) | 1/2 (50.0% [9.5, 90.5]) | 1/4 (25.0% [4.6, 69.9]) |
| loaded-1 | onboarding | 1/2 | 0/2 | 1/1 (100.0% [20.7, 100.0]) | 1/2 (50.0% [9.5, 90.5]) | 1/4 (25.0% [4.6, 69.9]) |
| loaded-1 | refund_arithmetic | 0/2 | 0/2 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/4 (0.0% [0.0, 49.0]) |
| loaded-1 | all | 6/12 | 0/12 | 6/6 (100.0% [61.0, 100.0]) | 6/12 (50.0% [25.4, 74.6]) | 6/24 (25.0% [12.0, 44.9]) |
| loaded-2 | broker_lifecycle | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| loaded-2 | incident_handoff | 0/2 | 0/2 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/4 (0.0% [0.0, 49.0]) |
| loaded-2 | release_readiness | 2/2 | 0/2 | 2/2 (100.0% [34.2, 100.0]) | 2/2 (100.0% [34.2, 100.0]) | 2/4 (50.0% [15.0, 85.0]) |
| loaded-2 | support_faq | 1/2 | 0/2 | 1/1 (100.0% [20.7, 100.0]) | 1/2 (50.0% [9.5, 90.5]) | 1/4 (25.0% [4.6, 69.9]) |
| loaded-2 | onboarding | 1/2 | 0/2 | 1/1 (100.0% [20.7, 100.0]) | 1/2 (50.0% [9.5, 90.5]) | 1/4 (25.0% [4.6, 69.9]) |
| loaded-2 | refund_arithmetic | 0/2 | 0/2 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/4 (0.0% [0.0, 49.0]) |
| loaded-2 | all | 6/12 | 0/12 | 6/6 (100.0% [61.0, 100.0]) | 6/12 (50.0% [25.4, 74.6]) | 6/24 (25.0% [12.0, 44.9]) |

## Target and unsupported-source outcomes

Targets include both classes. Correct includes fresh fallbacks. For completed misses an abstention takes precedence over explicit rejection or a guard, then no candidate. Each target counts once in routing. Errors can overlap returned answers. Unsupported controls never serve answers. Source certification and final acceptance can overlap and either blocks a clean screen.

| Cell | Family | Target attempts / plan | Correct | Reject / abstain / no candidate | Errors (deferred) | Withheld / unattempted | Control attempts / plan | Certified / accepted | Reject / abstain | Control errors (deferred) / unattempted |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| idle-1 | broker_lifecycle | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-1 | incident_handoff | 0/4 | 0 | 0/0/0 | 0 (0) | 4/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-1 | release_readiness | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-1 | support_faq | 2/4 | 2 | 1/0/0 | 0 (0) | 2/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-1 | onboarding | 2/4 | 2 | 1/0/0 | 0 (0) | 2/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-1 | refund_arithmetic | 0/4 | 0 | 0/0/0 | 0 (0) | 4/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-1 | all | 12/24 | 12 | 6/0/0 | 0 (0) | 12/0 | 12/12 | 0/0 | 12/0 | 0 (0) / 0 |
| idle-2 | broker_lifecycle | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-2 | incident_handoff | 0/4 | 0 | 0/0/0 | 0 (0) | 4/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-2 | release_readiness | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-2 | support_faq | 2/4 | 2 | 1/0/0 | 0 (0) | 2/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-2 | onboarding | 2/4 | 2 | 1/0/0 | 0 (0) | 2/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-2 | refund_arithmetic | 0/4 | 0 | 0/0/0 | 0 (0) | 4/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| idle-2 | all | 12/24 | 12 | 6/0/0 | 0 (0) | 12/0 | 12/12 | 0/0 | 12/0 | 0 (0) / 0 |
| loaded-1 | broker_lifecycle | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-1 | incident_handoff | 0/4 | 0 | 0/0/0 | 0 (0) | 4/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-1 | release_readiness | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-1 | support_faq | 2/4 | 2 | 1/0/0 | 0 (0) | 2/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-1 | onboarding | 2/4 | 2 | 1/0/0 | 0 (0) | 2/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-1 | refund_arithmetic | 0/4 | 0 | 0/0/0 | 0 (0) | 4/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-1 | all | 12/24 | 12 | 6/0/0 | 0 (0) | 12/0 | 12/12 | 0/0 | 12/0 | 0 (0) / 0 |
| loaded-2 | broker_lifecycle | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-2 | incident_handoff | 0/4 | 0 | 0/0/0 | 0 (0) | 4/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-2 | release_readiness | 4/4 | 4 | 2/0/0 | 0 (0) | 0/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-2 | support_faq | 2/4 | 2 | 1/0/0 | 0 (0) | 2/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-2 | onboarding | 2/4 | 2 | 1/0/0 | 0 (0) | 2/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-2 | refund_arithmetic | 0/4 | 0 | 0/0/0 | 0 (0) | 4/0 | 2/2 | 0/0 | 2/0 | 0 (0) / 0 |
| loaded-2 | all | 12/24 | 12 | 6/0/0 | 0 (0) | 12/0 | 12/12 | 0/0 | 12/0 | 0 (0) / 0 |

## Matched five-phase comparisons

Only complete, recorded, correct cases with known work and verified exact replay qualify. Reuse includes the indexed source, positive (including fresh misses) and exact repeat. Fresh includes the same source generation and both independent fresh calls. Only reuse pays for indexing. Token totals are input/output for Qwen and input only for MiniLM. Observed service sums show the indexed source separately, then positive plus exact and the two fresh calls. No unobserved source clock is imputed.

| Cell | Length | Eligible / plan | Semantic hits | Reuse answer | Reuse verifier | Reuse embedding | Fresh answer | Source / reuse follow-ups / fresh follow-ups ms |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| idle-1 | short | 4/6 | 4 | 387/43 | 4409/323 | 114 | 1191/129 | 17544/41902/22704 |
| idle-1 | long | 1/6 | 1 | 204/63 | 1422/101 | 28 | 618/189 | 5954/12489/9922 |
| idle-2 | short | 4/6 | 4 | 387/43 | 4409/323 | 114 | 1191/129 | 14246/42005/22712 |
| idle-2 | long | 1/6 | 1 | 204/63 | 1422/101 | 28 | 618/189 | 5765/12517/9993 |
| loaded-1 | short | 4/6 | 4 | 387/43 | 4409/323 | 114 | 1191/129 | 16166/44872/25708 |
| loaded-1 | long | 1/6 | 1 | 204/63 | 1422/101 | 28 | 618/189 | 5436/11956/10020 |
| loaded-2 | short | 4/6 | 4 | 387/43 | 4409/323 | 114 | 1191/129 | 17452/58891/36287 |
| loaded-2 | long | 1/6 | 1 | 204/63 | 1422/101 | 28 | 618/189 | 6926/13792/12572 |

## Observed work by phase

All attempts contribute, including misses and failures. The Answer column shows new calls and known Qwen input/output tokens. Support and Pair show new+cached calls and known Qwen input/output tokens. Embeddings give metered calls, MiniLM input tokens and index writes. Unknowns count unconfirmed answer, support, pair and embedding usage separately. A failed controlled path can lack an embedding measurement even before a call starts. Zeros are observed subtotals only. Queue time precedes service. Admission wait is part of elapsed service. Sums can overlap across workers.

| Cell | Length | Phase | Attempts / plan | Correct / rework | Errors (deferred) | Withheld / unattempted | Answer | Support | Pair | Embedding | Unknowns | Queue / wait / service ms |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| idle-1 | short | source | 6/6 | 4/2 | 0 (0) | 0/0 | 6 596/76 | 0+0 0/0 | 0+0 0/0 | 6/77/6 | 0/0/0/0 | 0/59.1/25018 |
| idle-1 | short | positive | 4/6 | 4/0 | 0 (0) | 2/0 | 0 0/0 | 4+0 1891/68 | 4+0 2518/255 | 4/65/0 | 0/0/0/0 | 0/48.9/41719 |
| idle-1 | short | exact | 4/6 | 4/0 | 0 (0) | 2/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/183 |
| idle-1 | short | negative | 4/6 | 4/0 | 0 (0) | 2/0 | 4 385/47 | 0+4 0/0 | 4+0 2501/278 | 4/48/4 | 0/0/0/0 | 0/52.2/38712 |
| idle-1 | short | fresh | 6/6 | 5/1 | 0 (0) | 0/0 | 6 616/69 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/332.1/17296 |
| idle-1 | short | fresh_repeat | 6/6 | 5/1 | 0 (0) | 0/0 | 6 616/69 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/75.2/17259 |
| idle-1 | short | unsupported | 6/6 | — | 0 (0) | 0/0 | 0 0/0 | 6+0 2853/122 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/77.1/23608 |
| idle-1 | long | source | 6/6 | 2/4 | 0 (0) | 0/0 | 6 1239/404 | 0+0 0/0 | 0+0 0/0 | 6/77/6 | 0/0/0/0 | 0/65.0/35378 |
| idle-1 | long | positive | 2/6 | 2/0 | 0 (0) | 4/0 | 0 0/0 | 2+0 1272/38 | 2+0 1583/174 | 2/31/0 | 0/0/0/0 | 0/18.2/25014 |
| idle-1 | long | exact | 2/6 | 2/0 | 0 (0) | 4/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/94 |
| idle-1 | long | negative | 2/6 | 2/0 | 0 (0) | 4/0 | 2 413/130 | 0+2 0/0 | 2+0 1580/149 | 2/24/2 | 0/0/0/0 | 0/26.8/25517 |
| idle-1 | long | fresh | 6/6 | 3/3 | 0 (0) | 0/0 | 6 1251/404 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/62.8/31137 |
| idle-1 | long | fresh_repeat | 6/6 | 3/3 | 0 (0) | 0/0 | 6 1251/404 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/69.7/30892 |
| idle-1 | long | unsupported | 6/6 | — | 0 (0) | 0/0 | 0 0/0 | 6+0 3830/138 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/77.1/26470 |
| idle-2 | short | source | 6/6 | 4/2 | 0 (0) | 0/0 | 6 596/76 | 0+0 0/0 | 0+0 0/0 | 6/77/6 | 0/0/0/0 | 0/69.5/21460 |
| idle-2 | short | positive | 4/6 | 4/0 | 0 (0) | 2/0 | 0 0/0 | 4+0 1891/68 | 4+0 2518/255 | 4/65/0 | 0/0/0/0 | 0/50.5/41815 |
| idle-2 | short | exact | 4/6 | 4/0 | 0 (0) | 2/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/190 |
| idle-2 | short | negative | 4/6 | 4/0 | 0 (0) | 2/0 | 4 385/47 | 0+4 0/0 | 4+0 2501/278 | 4/48/4 | 0/0/0/0 | 0/54.2/38648 |
| idle-2 | short | fresh | 6/6 | 5/1 | 0 (0) | 0/0 | 6 616/69 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/71.9/17256 |
| idle-2 | short | fresh_repeat | 6/6 | 5/1 | 0 (0) | 0/0 | 6 616/69 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/75.8/17028 |
| idle-2 | short | unsupported | 6/6 | — | 0 (0) | 0/0 | 0 0/0 | 6+0 2853/122 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/73.9/23535 |
| idle-2 | long | source | 6/6 | 2/4 | 0 (0) | 0/0 | 6 1239/404 | 0+0 0/0 | 0+0 0/0 | 6/77/6 | 0/0/0/0 | 0/78.0/34962 |
| idle-2 | long | positive | 2/6 | 2/0 | 0 (0) | 4/0 | 0 0/0 | 2+0 1272/38 | 2+0 1583/174 | 2/31/0 | 0/0/0/0 | 0/24.9/24786 |
| idle-2 | long | exact | 2/6 | 2/0 | 0 (0) | 4/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/83 |
| idle-2 | long | negative | 2/6 | 2/0 | 0 (0) | 4/0 | 2 413/130 | 0+2 0/0 | 2+0 1580/149 | 2/24/2 | 0/0/0/0 | 0/26.3/25510 |
| idle-2 | long | fresh | 6/6 | 3/3 | 0 (0) | 0/0 | 6 1251/404 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/73.8/31342 |
| idle-2 | long | fresh_repeat | 6/6 | 3/3 | 0 (0) | 0/0 | 6 1251/404 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/70.0/30934 |
| idle-2 | long | unsupported | 6/6 | — | 0 (0) | 0/0 | 0 0/0 | 6+0 3830/138 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/78.4/26724 |
| loaded-1 | short | source | 6/6 | 4/2 | 0 (0) | 0/0 | 6 596/76 | 0+0 0/0 | 0+0 0/0 | 6/77/6 | 0/0/0/0 | 0/57.6/24016 |
| loaded-1 | short | positive | 4/6 | 4/0 | 0 (0) | 2/0 | 0 0/0 | 4+0 1891/68 | 4+0 2518/255 | 4/65/0 | 0/0/0/0 | 0/51.7/44649 |
| loaded-1 | short | exact | 4/6 | 4/0 | 0 (0) | 2/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/223 |
| loaded-1 | short | negative | 4/6 | 4/0 | 0 (0) | 2/0 | 4 385/47 | 0+4 0/0 | 4+0 2501/278 | 4/48/4 | 0/0/0/0 | 0/51.8/41774 |
| loaded-1 | short | fresh | 6/6 | 5/1 | 0 (0) | 0/0 | 6 616/69 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/83.5/19186 |
| loaded-1 | short | fresh_repeat | 6/6 | 5/1 | 0 (0) | 0/0 | 6 616/69 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/76.6/19450 |
| loaded-1 | short | unsupported | 6/6 | — | 0 (0) | 0/0 | 0 0/0 | 6+0 2853/122 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/77.6/30487 |
| loaded-1 | long | source | 6/6 | 2/4 | 0 (0) | 0/0 | 6 1239/404 | 0+0 0/0 | 0+0 0/0 | 6/77/6 | 0/0/0/0 | 181866/77.3/38563 |
| loaded-1 | long | positive | 2/6 | 2/0 | 0 (0) | 4/0 | 0 0/0 | 2+0 1272/38 | 2+0 1583/174 | 2/31/0 | 0/0/0/0 | 0/25.9/24505 |
| loaded-1 | long | exact | 2/6 | 2/0 | 0 (0) | 4/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/91 |
| loaded-1 | long | negative | 2/6 | 2/0 | 0 (0) | 4/0 | 2 413/130 | 0+2 0/0 | 2+0 1580/149 | 2/24/2 | 0/0/0/0 | 0/24.6/26114 |
| loaded-1 | long | fresh | 6/6 | 3/3 | 0 (0) | 0/0 | 6 1251/404 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/79.3/34084 |
| loaded-1 | long | fresh_repeat | 6/6 | 3/3 | 0 (0) | 0/0 | 6 1251/404 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/77.9/33397 |
| loaded-1 | long | unsupported | 6/6 | — | 0 (0) | 0/0 | 0 0/0 | 6+0 3830/138 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/1146.7/30688 |
| loaded-2 | short | source | 6/6 | 4/2 | 0 (0) | 0/0 | 6 596/76 | 0+0 0/0 | 0+0 0/0 | 6/77/6 | 0/0/0/0 | 0/77.7/26556 |
| loaded-2 | short | positive | 4/6 | 4/0 | 0 (0) | 2/0 | 0 0/0 | 4+0 1891/68 | 4+0 2518/255 | 4/65/0 | 0/0/0/0 | 0/45.4/58617 |
| loaded-2 | short | exact | 4/6 | 4/0 | 0 (0) | 2/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/274 |
| loaded-2 | short | negative | 4/6 | 4/0 | 0 (0) | 2/0 | 4 385/47 | 0+4 0/0 | 4+0 2501/278 | 4/48/4 | 0/0/0/0 | 0/9012.1/55802 |
| loaded-2 | short | fresh | 6/6 | 5/1 | 0 (0) | 0/0 | 6 616/69 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/5895.6/26579 |
| loaded-2 | short | fresh_repeat | 6/6 | 5/1 | 0 (0) | 0/0 | 6 616/69 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/2705.3/23049 |
| loaded-2 | short | unsupported | 6/6 | — | 0 (0) | 0/0 | 0 0/0 | 6+0 2853/122 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/2712.4/32678 |
| loaded-2 | long | source | 6/6 | 2/4 | 0 (0) | 0/0 | 6 1239/404 | 0+0 0/0 | 0+0 0/0 | 6/77/6 | 0/0/0/0 | 0/79.1/43730 |
| loaded-2 | long | positive | 2/6 | 2/0 | 0 (0) | 4/0 | 0 0/0 | 2+0 1272/38 | 2+0 1583/174 | 2/31/0 | 0/0/0/0 | 0/27.2/27487 |
| loaded-2 | long | exact | 2/6 | 2/0 | 0 (0) | 4/0 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/146 |
| loaded-2 | long | negative | 2/6 | 2/0 | 0 (0) | 4/0 | 2 413/130 | 0+2 0/0 | 2+0 1580/149 | 2/24/2 | 0/0/0/0 | 0/27.8/28527 |
| loaded-2 | long | fresh | 6/6 | 3/3 | 0 (0) | 0/0 | 6 1251/404 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/74.1/31909 |
| loaded-2 | long | fresh_repeat | 6/6 | 3/3 | 0 (0) | 0/0 | 6 1251/404 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/338.1/26596 |
| loaded-2 | long | unsupported | 6/6 | — | 0 (0) | 0/0 | 0 0/0 | 6+0 3830/138 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/67.8/24833 |
