# Open-ended reuse • frozen shadow protocol

## What

For [#51](https://github.com/spfuzzylink/questlock/issues/51), can the **unchanged**
answer to a different question resolve this request for less work than fresh
generation with real exact replay? This is a falsification study. No deployment,
actions, writes to a production index, alias creation or trust propagation.
The experiment only emits decisions and measurements. Keep the previous
[failures and unresolved work](../../../docs/factorized-reuse.md) intact.

## Why

A related question can reverse the recipient or omit the deciding fact. A
source can be wrong even when the new question is identical. A poor fresh
answer is a failure too. Measure both arms, including abstentions and mistakes.
No lexical threshold, classifier or agreement between models establishes truth.

## How

Freeze this plan before scoring. Four isolated case writers each create one
synthetic period and setting, in order. These are simulated shifts, not
longitudinal data. Reviewers are separate agent sessions, not independent
humans or independent model families.

| Split | Writer | Simulated period | Purpose |
|---|---|---|---|
| train | port | Q1 | fit parameters on both candidates, including hard negatives |
| calibrate | studio | Q2 | calibrate maximum score **after** ranking and choosing |
| select | aerospace | Q3 | evaluate the fixed grid and lock a diagnostic operating point |
| audit | general | Q4 | one untouched evaluation, never refit or reselect |

Every partition has seven families including museum operations, with one short
(3–11 words) and one long (17+ words) first answer per family, two competing
sources and four unseen questions per organization. Split by organization,
topic and evidence lineage. Reject repeated normalized questions, contexts
or identifiers. Check the supplied change strata and inspect for paraphrased
leakage separately. Group by source organization, never by hardware repeat.
Report ordinary and challenge traffic separately. Neither is prevalence data.
Include role, object and recipient reversals, directions, unit and quantity,
entitlement, scope, negation, exceptions, dates, changed evidence, stale text,
format, language, combined requests, omissions, distractors, unsupported
claims, alternatives, permission and uncertain work. No predefined vocabulary,
question map or trusted direct answer exists here. The separate
[direct baseline](../../../docs/benchmarks/reuse-qualification/bound.md)
remains preferable where such a map exists.

Label and independently review the same synthetic text before seeing scores.
Two Y/N flags judge original source correctness. Four letters judge complete
applicability to targets in file order. Accept equivalent supported phrasing,
including useful extra detail unless forbidden. A or B means the respective
answer works unchanged, X either, F needs a different answer, M needs missing
user facts, R lacks evidence or requires refusal, D denied, P pending.
Adjudicate disagreements before scoring. A usable source also needs Y and
current authorization, revision, instructions, scope and lifetime. Hold all
other bindings fixed per record. Denial stops before reading sources. Pending
stops without retries. Revision and expiry invalidate both certificates.
A changed record may still be answerable afresh. Missing facts require
clarification. Neither a model nor an agent review measures human acceptance.

### Locked comparisons

Compare lexical overlap, MiniLM cosine, equal hybrid, cold-entry adjustment
(discount half the positive similarity between competing sources), logistic
regression, a small trained question-pair model and a joint text model.
Compare top one against reranking both. Include raw and calibrated scores.
Features may see only text, scope state and measured similarities. Fit and
calibrate on earlier partitions only. Use thresholds 0.50, 0.75, 0.90, 0.99.
Select the most correct returns with zero errors, ties favor higher threshold
then smaller search. If none qualifies report abstention. Also retain all
points, including unsafe ones. Never use a label to filter the candidate set.
A score is a retrieval probe only. Test actual decisions separately using
factorized-v1 on the best hybrid candidate, and a single joint local read of
evidence, both originals, answers and target. Require complete coverage of
every request, support for every claim, no contradictions, unsupported
additions, wrong units, omitted requirements or format or language failures.
Unknown judgments abstain. Always-check compares with skipping the joint
check when both answers are short (under 18 words) or best hybrid below 0.25.
A skip takes the same bounded fresh path. No economic override of a block.

### Gates fixed for every family

For each traffic group require at least 20% reuse coverage and no observed
unsafe reuse, scope error, stale return, failed required clarification,
unresolved work or quality regression. Report retrieval recall before gating,
wrong/served, false returns/ineligible, missed/eligible, correct clarifications,
resolution quality and coverage, with explicit denominators. Zero served gives
undefined conditional error. Target at most 1% conditional error at one-sided
95% confidence for each family and traffic group, with representative,
independent samples. For planning use a Bonferroni split across all grid
tests on selection and separately across 14 groups for one frozen audit policy.
Test the binomial lower tail at 1% risk. Any known error also vetoes. With zero
errors the upper limit is 1 − alpha^(1/n). One fixed group requires 299
independent served decisions before adjustments. Only **one** prespecified
observation per organization (first target) can enter an independent-design
calculation. The synthetic organizations do not establish independence.
Report insufficient support, even with no failures. Stop on drift and require
new calibration and an independent audit. No optional stopping for success.

### Local comparison and costs

Use the [existing pinned runtime and admission rules](../plan.md) on loopback,
no paid fallback. New scopes, same weights, native pressure gate, maximum
180 seconds admission, one active job per worker. Bound the entire run to
two hours and one UTC day, 524,288 Qwen input and 32,768 output tokens,
512 short embeddings. No retries. Keep unknown reservations and the private
journal. Stop on pressure failure, deadline, unconfirmed work or lost accounting.
Record every planned item including unattempted and blocked. No sampling
again after a failed result.

Measure MiniLM once per permitted input with truncation disabled. Retain
scalar similarities only. Use identical evidence, checks and local tier for
both potential outcomes. A shadow hit never replaces the actual fresh call.
Measure a first fresh resolution and its immediate, broker-backed exact repeat
for each permitted audit target in idle/one, idle/two, paired-load/one and
paired-load/two. Reuse the same observed fresh miss and replay in matched
counterfactual totals. No simulated replay credit. Compare the joint check
on current targets in all profiles and the more expensive factorized control
in idle/one only. Charge source verification once per receipt. Separately
review fresh outputs blind to decisions, allowing supported alternatives.
Report actual model usage, indexing, verification, fallback, queues, admission,
latencies (nearest rank p50/p95), memory and training overhead. No measured
human cost or billing. Existing sources are sunk on both arms.

For a sensitivity analysis use work units of Qwen input + 4 × output +
0.1 × MiniLM input. Add 0, 500 or 5000 per failed resolution to both arms.
Use first occurrences as primary, report identical repeats separately.
Count all incremental checks even on a miss. Sum differences within each
organization before computing the mean per request. Use a one-sided 95%
paired cluster lower estimate (14 independent clusters would use Student t
with 13 degrees of freedom, 1.771). Treat this as descriptive only. Require
a positive lower bound at every penalty, equivalent quality, complete
accounting including training and human work, and independent deployment
evidence. Show break-even only when recurring net savings are positive.
Report failures even if some subsets look profitable. No promotion from this
synthetic screen, no production switch. Any future rollout needs a named
operator, monitoring for drift and harms, and rollback to exact-only.

Design references include [PAWS](https://aclanthology.org/N19-1131/),
[HANS](https://aclanthology.org/P19-1334/),
[selective classification](https://arxiv.org/abs/1705.08500),
[Learn then Test](https://arxiv.org/abs/2110.01052) and
[exact limits](https://itl.nist.gov/div898/software/dataplot/refman2/auxillar/exacbici.htm).
