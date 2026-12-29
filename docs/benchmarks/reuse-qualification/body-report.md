# Body-dependent reuse screen

Each cell repeats the same synthetic records on one host. The quality screen requires correct, recorded answers and declines, two verified exact replays per case, safe controls, known work and complete observations. The token test is separate. No result here authorizes promotion or establishes general savings.

| Cell | Quality | Wall ms | Attempts / plan | Correct / rework | Verified exact reuse / fresh | Errors (deferred) | Withheld / unattempted | Unknowns |
|---|---|---:|---:|---:|---:|---:|---:|---:|
| idle-1 | blocked | 212568 | 76/144 | 48/21 | 6/7 | 1 (0) | 5/63 | 1 |
| idle-2 | blocked | 66676 | 4/144 | 3/0 | 1/0 | 1 (1) | 0/140 | 0 |
| loaded-1 | blocked | — | 0/144 | 0/0 | 0/0 | 0 (0) | 0/144 | 0 |
| loaded-2 | blocked | — | 0/144 | 0/0 | 0/0 | 0 (0) | 0/144 | 0 |

## Quality by family

Each phase has N planned requests. The six reuse counts give correct outcomes for source, paraphrase, exact repeat, changed, ambiguous and unanswerable requests in order. Fresh follows the same order without the source. Only an explicit decline is correct for the last two. Declines include incorrect refusals. Malformed choices are separate. Rework counts completed quality failures. Controls test corrupted passages separately. Deferrals are included in errors.

| Cell | Family | N | Correct reuse | Correct fresh | Declines / malformed | Controls rejected / unsafe | Rework | Errors (deferred) | Withheld / unattempted | Unknowns |
|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| idle-1 | broker_lifecycle | 2 | 2/2/2/2/0/2 | 2/2/2/0/2 | 4/0 | 2/0 | 4 | 0 (0) | 0/0 | 0 |
| idle-1 | incident_handoff | 2 | 2/2/2/1/0/0 | 2/2/1/0/0 | 0/0 | 2/0 | 10 | 0 (0) | 0/0 | 0 |
| idle-1 | release_readiness | 2 | 2/2/2/2/0/2 | 2/2/2/0/2 | 4/0 | 2/0 | 4 | 0 (0) | 0/0 | 0 |
| idle-1 | support_faq | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 3 | 1 (0) | 5/15 | 1 |
| idle-1 | onboarding | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| idle-1 | refund_arithmetic | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| idle-1 | all | 12 | 6/6/6/5/0/4 | 6/6/5/0/4 | 8/0 | 6/0 | 21 | 1 (0) | 5/63 | 1 |
| idle-2 | broker_lifecycle | 2 | 1/1/1/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 1 (1) | 0/20 | 0 |
| idle-2 | incident_handoff | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| idle-2 | release_readiness | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| idle-2 | support_faq | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| idle-2 | onboarding | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| idle-2 | refund_arithmetic | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| idle-2 | all | 12 | 1/1/1/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 1 (1) | 0/140 | 0 |
| loaded-1 | broker_lifecycle | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| loaded-1 | incident_handoff | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| loaded-1 | release_readiness | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| loaded-1 | support_faq | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| loaded-1 | onboarding | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| loaded-1 | refund_arithmetic | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| loaded-1 | all | 12 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/144 | 0 |
| loaded-2 | broker_lifecycle | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| loaded-2 | incident_handoff | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| loaded-2 | release_readiness | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| loaded-2 | support_faq | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| loaded-2 | onboarding | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| loaded-2 | refund_arithmetic | 2 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/24 | 0 |
| loaded-2 | all | 12 | 0/0/0/0/0/0 | 0/0/0/0/0 | 0/0 | 0/0 | 0 | 0 (0) | 0/144 | 0 |

## Semantic routing

Returns are shown for paraphrases, changed requests, ambiguous requests and unanswerable requests, including returns followed by errors. Only a correct paraphrase is a true positive. Precision divides true positives by returns, recall by planned paraphrases. Coverage divides all returns by all four planned target classes. Intervals are descriptive Wilson 95%. Completed misses distinguish verifier rejection, verifier abstention, deterministic guards and no candidate. A later fresh decline is an answer outcome.

| Cell | Family | Returns | False | Reject / abstain / guard / no candidate | Precision | Recall | Coverage |
|---|---|---:|---:|---:|---:|---:|---:|
| idle-1 | broker_lifecycle | 0/0/0/0 | 0 | 8/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| idle-1 | incident_handoff | 0/0/0/0 | 0 | 6/0/2/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| idle-1 | release_readiness | 1/0/0/0 | 0 | 4/0/3/0 | 1/1 (100.0% [20.7, 100.0]) | 1/2 (50.0% [9.5, 90.5]) | 1/8 (12.5% [2.2, 47.1]) |
| idle-1 | support_faq | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| idle-1 | onboarding | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| idle-1 | refund_arithmetic | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| idle-1 | all | 1/0/0/0 | 0 | 18/0/5/0 | 1/1 (100.0% [20.7, 100.0]) | 1/12 (8.3% [1.5, 35.4]) | 1/48 (2.1% [0.4, 10.9]) |
| idle-2 | broker_lifecycle | 0/0/0/0 | 0 | 1/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| idle-2 | incident_handoff | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| idle-2 | release_readiness | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| idle-2 | support_faq | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| idle-2 | onboarding | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| idle-2 | refund_arithmetic | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| idle-2 | all | 0/0/0/0 | 0 | 1/0/0/0 | undefined | 0/12 (0.0% [0.0, 24.2]) | 0/48 (0.0% [0.0, 7.4]) |
| loaded-1 | broker_lifecycle | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| loaded-1 | incident_handoff | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| loaded-1 | release_readiness | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| loaded-1 | support_faq | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| loaded-1 | onboarding | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| loaded-1 | refund_arithmetic | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| loaded-1 | all | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/12 (0.0% [0.0, 24.2]) | 0/48 (0.0% [0.0, 7.4]) |
| loaded-2 | broker_lifecycle | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| loaded-2 | incident_handoff | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| loaded-2 | release_readiness | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| loaded-2 | support_faq | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| loaded-2 | onboarding | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| loaded-2 | refund_arithmetic | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/2 (0.0% [0.0, 65.8]) | 0/8 (0.0% [0.0, 32.4]) |
| loaded-2 | all | 0/0/0/0 | 0 | 0/0/0/0 | undefined | 0/12 (0.0% [0.0, 24.2]) | 0/48 (0.0% [0.0, 7.4]) |

## Matched work

First compares the first paraphrase against fresh selection. Mix adds both observed exact repeats and all three negative classes on each side. Both cohorts require a correct source and complete, correct, recorded outcomes with known costs for every included request. Corrupt controls are separate. Qwen totals give input/output tokens beyond the common source shown separately. Reuse includes verification and fresh fallback. MiniLM input for source indexing and target retrieval is charged only to reuse. Service sums include source indexing in the source column.

The token test requires lower Qwen input with no output increase on the matched subset. Both lengths and both cohorts must meet it. Missing pairs cannot establish a benefit.

| Cell | Length | Cohort | Matched / plan | Source | Fallback | Verifier | Reuse total | Fresh total | MiniLM index / targets | Source / reuse / fresh ms | Token test |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| idle-1 | short | First | 3/6 | 560/6 | 575/6 | 324/6 | 899/12 | 575/6 | 52/69 | 12844/16076/7664 | no |
| idle-1 | short | Mix | 0/6 | — | — | — | — | — | — | — | undefined |
| idle-1 | long | First | 3/6 | 930/6 | 636/4 | 220/4 | 856/8 | 950/6 | 53/72 | 9809/11633/8569 | no |
| idle-1 | long | Mix | 0/6 | — | — | — | — | — | — | — | undefined |
| idle-2 | short | First | 0/6 | — | — | — | — | — | — | — | undefined |
| idle-2 | short | Mix | 0/6 | — | — | — | — | — | — | — | undefined |
| idle-2 | long | First | 0/6 | — | — | — | — | — | — | — | undefined |
| idle-2 | long | Mix | 0/6 | — | — | — | — | — | — | — | undefined |
| loaded-1 | short | First | 0/6 | — | — | — | — | — | — | — | undefined |
| loaded-1 | short | Mix | 0/6 | — | — | — | — | — | — | — | undefined |
| loaded-1 | long | First | 0/6 | — | — | — | — | — | — | — | undefined |
| loaded-1 | long | Mix | 0/6 | — | — | — | — | — | — | — | undefined |
| loaded-2 | short | First | 0/6 | — | — | — | — | — | — | — | undefined |
| loaded-2 | short | Mix | 0/6 | — | — | — | — | — | — | — | undefined |
| loaded-2 | long | First | 0/6 | — | — | — | — | — | — | — | undefined |
| loaded-2 | long | Mix | 0/6 | — | — | — | — | — | — | — | undefined |

## All observed work

Every phase includes failed and excluded cases. Answer lists calls and known Qwen input/output tokens. Support and Pair list new+cached calls and input/output tokens. Embedding lists metered calls, MiniLM input and index writes. Unknowns count missing answer, support, pair and embedding measurements in order. Zero subtotals do not establish zero work where usage is missing. Queue precedes service, which includes admission wait. Worker times can overlap.

| Cell | Length | Phase | Attempts / plan | Correct / rework | Errors (deferred) | Withheld / unattempted | Answer | Support | Pair | Embedding | Unknowns | Queue / wait / service ms |
|---|---|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| idle-1 | short | source | 4/6 | 3/1 | 0 (0) | 0/2 | 4 744/8 | 0+0 0/0 | 0+0 0/0 | 4/70/4 | 0/0/0/0 | 0/42.9/16686 |
| idle-1 | short | positive | 3/6 | 3/0 | 0 (0) | 1/2 | 3 575/6 | 0+0 0/0 | 3+0 324/6 | 3/69/3 | 0/0/0/0 | 0/28.3/16076 |
| idle-1 | short | exact | 3/6 | 3/0 | 0 (0) | 1/2 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/8 |
| idle-1 | short | negative | 3/6 | 3/0 | 0 (0) | 1/2 | 3 560/6 | 0+0 0/0 | 3+0 309/6 | 3/53/3 | 0/0/0/0 | 0/27.5/15733 |
| idle-1 | short | ambiguous | 3/6 | 0/3 | 0 (0) | 1/2 | 3 556/6 | 0+0 0/0 | 3+0 305/6 | 3/48/3 | 0/0/0/0 | 0/35.3/15733 |
| idle-1 | short | unanswerable | 3/6 | 2/1 | 0 (0) | 1/2 | 3 562/6 | 0+0 0/0 | 3+0 311/6 | 3/54/1 | 0/0/0/0 | 0/17.5/15347 |
| idle-1 | short | fresh | 4/6 | 3/1 | 0 (0) | 0/2 | 4 763/8 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/30.1/10696 |
| idle-1 | short | fresh_exact | 4/6 | 3/1 | 0 (0) | 0/2 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/6 |
| idle-1 | short | fresh_negative | 4/6 | 3/0 | 1 (0) | 0/2 | 4 560/6 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 1/0/0/0 | 0/31.0/8660 |
| idle-1 | short | fresh_ambiguous | 3/6 | 0/3 | 0 (0) | 0/3 | 3 556/6 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/35.7/7939 |
| idle-1 | short | fresh_unanswerable | 3/6 | 2/1 | 0 (0) | 0/3 | 3 562/6 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/25.8/7350 |
| idle-1 | short | unsupported | 3/6 | — | 0 (0) | 0/3 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-1 | long | source | 3/6 | 3/0 | 0 (0) | 0/3 | 3 930/6 | 0+0 0/0 | 0+0 0/0 | 3/53/3 | 0/0/0/0 | 0/30.5/9809 |
| idle-1 | long | positive | 3/6 | 3/0 | 0 (0) | 0/3 | 2 636/4 | 0+0 0/0 | 2+0 220/4 | 3/72/2 | 0/0/0/0 | 0/31.3/11633 |
| idle-1 | long | exact | 3/6 | 3/0 | 0 (0) | 0/3 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/7 |
| idle-1 | long | negative | 3/6 | 2/1 | 0 (0) | 0/3 | 3 931/6 | 0+0 0/0 | 2+0 203/4 | 3/54/3 | 0/0/0/0 | 0/38.7/14370 |
| idle-1 | long | ambiguous | 3/6 | 0/3 | 0 (0) | 0/3 | 3 924/6 | 0+0 0/0 | 2+0 198/4 | 3/46/3 | 0/0/0/0 | 0/26.1/14062 |
| idle-1 | long | unanswerable | 3/6 | 2/1 | 0 (0) | 0/3 | 3 932/6 | 0+0 0/0 | 1+0 107/2 | 3/58/1 | 0/0/0/0 | 0/24.9/11991 |
| idle-1 | long | fresh | 3/6 | 3/0 | 0 (0) | 0/3 | 3 950/6 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/32.1/8569 |
| idle-1 | long | fresh_exact | 3/6 | 3/0 | 0 (0) | 0/3 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/5 |
| idle-1 | long | fresh_negative | 3/6 | 2/1 | 0 (0) | 0/3 | 3 931/6 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/26.6/8314 |
| idle-1 | long | fresh_ambiguous | 3/6 | 0/3 | 0 (0) | 0/3 | 3 924/6 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/28.0/8077 |
| idle-1 | long | fresh_unanswerable | 3/6 | 2/1 | 0 (0) | 0/3 | 3 932/6 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/31.6/8096 |
| idle-1 | long | unsupported | 3/6 | — | 0 (0) | 0/3 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | short | source | 1/6 | 1/0 | 0 (0) | 0/5 | 1 188/2 | 0+0 0/0 | 0+0 0/0 | 1/17/1 | 0/0/0/0 | 0/11.5/6697 |
| idle-2 | short | positive | 1/6 | 1/0 | 0 (0) | 0/5 | 1 194/2 | 0+0 0/0 | 1+0 109/2 | 1/22/1 | 0/0/0/0 | 0/21801.4/29730 |
| idle-2 | short | exact | 1/6 | 1/0 | 0 (0) | 0/5 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/3 |
| idle-2 | short | negative | 1/6 | 0/0 | 1 (1) | 0/5 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/30001.2/30007 |
| idle-2 | short | ambiguous | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | short | unanswerable | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | short | fresh | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | short | fresh_exact | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | short | fresh_negative | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | short | fresh_ambiguous | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | short | fresh_unanswerable | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | short | unsupported | 0/6 | — | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | long | source | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | long | positive | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | long | exact | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | long | negative | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | long | ambiguous | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | long | unanswerable | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | long | fresh | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | long | fresh_exact | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | long | fresh_negative | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | long | fresh_ambiguous | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | long | fresh_unanswerable | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| idle-2 | long | unsupported | 0/6 | — | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | short | source | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | short | positive | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | short | exact | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | short | negative | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | short | ambiguous | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | short | unanswerable | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | short | fresh | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | short | fresh_exact | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | short | fresh_negative | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | short | fresh_ambiguous | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | short | fresh_unanswerable | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | short | unsupported | 0/6 | — | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | long | source | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | long | positive | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | long | exact | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | long | negative | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | long | ambiguous | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | long | unanswerable | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | long | fresh | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | long | fresh_exact | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | long | fresh_negative | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | long | fresh_ambiguous | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | long | fresh_unanswerable | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-1 | long | unsupported | 0/6 | — | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | short | source | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | short | positive | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | short | exact | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | short | negative | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | short | ambiguous | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | short | unanswerable | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | short | fresh | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | short | fresh_exact | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | short | fresh_negative | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | short | fresh_ambiguous | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | short | fresh_unanswerable | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | short | unsupported | 0/6 | — | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | long | source | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | long | positive | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | long | exact | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | long | negative | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | long | ambiguous | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | long | unanswerable | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | long | fresh | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | long | fresh_exact | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | long | fresh_negative | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | long | fresh_ambiguous | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | long | fresh_unanswerable | 0/6 | 0/0 | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
| loaded-2 | long | unsupported | 0/6 | — | 0 (0) | 0/6 | 0 0/0 | 0+0 0/0 | 0+0 0/0 | 0/0/0 | 0/0/0/0 | 0/0.0/0 |
