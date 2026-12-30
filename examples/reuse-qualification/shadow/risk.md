# Learn then Test on the frozen probes

## What

`--risk` replays the [protocol](protocol.md)
without changing the diagnostic lock. Selection preserves grid order.
`DiagnosticIndex` is zero-based and null on abstention. Q4 evaluates only
the Q3 lock or abstains. No audit result can change selection.

## Why

A high score or zero observed errors can coexist with almost no returns.
The synthetic organizations establish neither independence nor a representative
sample. Q4 is a replay of an already reported holdout. Every result is for
planning only. Nothing qualifies or serves an answer.

## How

Fit and calibrate on Q1 and Q2. For each point and family × traffic cell,
test the null that error conditional on returning the **first target** is
at least 1%. Only the prespecified first target per organization can count.
Under independent identically distributed sampling, conditional on
`n = FirstServed`, `PValue` is the binomial lower tail through `FirstWrong`
at 1%. `RejectUnsafe` requires p ≤ alpha. Invert that tail for the exact
one-sided Clopper–Pearson `Upper` (1 if all wrong). Both are null without
first returns. `InsufficientSupport` flags fewer than the zero-error minimum.

Bonferroni uses 0.05 / (14 × grid size) on Q3 and 0.05/14
separately on Q4. Each phase has its own nominal 95% simultaneous level.
Family, organization, selected source, simulated period and other exploratory summaries use
pointwise 95% limits only, with no selection adjustment.

`Pass` requires rejection in all 14 cells. Across **all targets** in each
cell, any known error vetoes, coverage (served/total) must reach 20%, and
eligible/total below 20% makes safe coverage infeasible. Conditional error
(wrong/served) is undefined without returns. First-target limits cannot
bound later requests without additional assumptions.


For each organization the two source rows partition requests where the
ranker picked A or B before thresholding. Eligibility means **either**
candidate works. A source never picked has zero observations. These
summaries cannot establish per-source guarantees. The [field protocol](../../../docs/reuse-field-study.md)
halts on drift. Insufficient support blocks promotion. Recalibrate on
separate data and reserve a new untouched audit after any change.

Run both reports from the repository root. No model calls are made.

```sh
go run ./examples/reuse-qualification/shadow/cmd --risk
go run ./examples/reuse-qualification/shadow/cmd --risk --trace docs/benchmarks/reuse-qualification/shadow
```

| Grid | Points meeting all tests | First returns needed per cell with no errors on Q3 | Q4 wrong / proposed |
| --- | ---: | ---: | ---: |
| Offline | 0/64 | 975 | 5/6 |
| With recorded embeddings | 0/112 | 1,031 | 1/1 |

The grids overlap. These are separate replays of the same study, not two
independent audits. The per-cell Q4 minimum is 561 for one locked policy.
Both diagnostic choices have known errors. Neither supports rollout.
