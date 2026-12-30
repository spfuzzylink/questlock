# A lower mean cost hid a wrong entitlement

## What

The fitted verifier proposed seven reuses on **56 new railway questions**.
Six worked. One incorrectly extended an assistance-dog exception to a pet
dog. It missed 21 of 27 eligible opportunities. Both paths resolved 45 of 54
permitted requests, but they failed on different items. The comparison
is **blocked for serving**. See the [separate qualifier check](../guard/README.md)
for the subsequent regression and a new period.

## Why

On ridge11, assistance dogs can ride anywhere and pets can ride only on
the open deck. When asked whether a pet dog could enter the heated cabin,
the model selected the broader permission. Another cached answer correctly
gave the restriction. The verifier chose the wrong source even though one
was eligible. A metric restricted to completely ineligible questions would
have counted zero wrong returns.

On ridge06, reuse correctly identified which shifts qualified a transferred
host to work alone, improving on fresh generation. That gain offset the
entitlement regression in aggregate. Neither arm asked for the required
clarification when the user omitted transfer status. Challenge traffic had
three correct reuses from 11 eligible requests. Ordinary traffic had three
correct reuses and one error from 16 eligible requests. Only six of the 14
family and traffic groups cleared the coverage floor.

### Measured comparison

Each profile used 7,211 Qwen input and 1,755 output tokens for fresh
generation with 54 genuine zero-generation repeats. It also used 83 QA
reads (4,078 tokens) and 61 NLI reads (1,902 tokens). The CPU process
peaked at 1,005,125,632 bytes RSS. A single 2,465 ms cold cost, including
the fit on retained measurements, is allocated across the four profiles.

The table uses service milliseconds. The lower estimates correspond to
adding 0, 500 and 5,000 ms per failed resolution. One gain and one loss
leave the mean unchanged, but change the variation between organizations.

| Profile | Fresh total | Avoided | Checks incl. startup | Mean saved/request | Lower estimates |
| --- | ---: | ---: | ---: | ---: | --- |
| Idle, one | 85,671 | 9,330 | 3,147 | 114.51 | −47.32 / −35.40 / −88.36 |
| Idle, two | 83,594 | 9,398 | 3,034 | 117.85 | −45.43 / −33.56 / −85.69 |
| Loaded, one | 83,645 | 9,353 | 2,996 | 117.72 | −44.57 / −32.86 / −86.77 |
| Loaded, two | 147,551 | 13,284 | 2,996 | 190.52 | −32.11 / −20.67 / −37.62 |

Idle/one service per correct resolution falls from 1,904 to 1,766 ms
before human costs. Its mean break-even is five requests on the same mix.
Charging all 49.522 seconds of earlier reader data collection once across
the four profiles changes this estimate to 104 requests and turns the
mean saving into a **114.76 ms loss per request**. Users would also have
to value the incorrect permission. No workflow passed the cost gate.
Summed two-worker service time can exceed elapsed wall time.

## How

### A learned check with a reject option

The [plan](../../../../examples/reuse-qualification/shadow/contrast/ridge.md)
and the model were fixed before a separate writer created the
[railway workload](../../../../examples/reuse-qualification/shadow/testdata/ridge.json).
All questions and evidence are synthetic. [First](../../../../examples/reuse-qualification/shadow/testdata/ridge-first.txt)
and [second](../../../../examples/reuse-qualification/shadow/testdata/ridge-second.txt)
agent reviewers agreed on source correctness and target applicability. The
[resolved key](../../../../examples/reuse-qualification/shadow/testdata/ridge-resolved.txt)
does not by itself grant a hit. For example, in ridge13 both replies work
for the scoop, but A was incorrect for its original question about blades.
Only B is eligible. Check authorization, resolution state, freshness and
original correctness separately.

Training uses the 784 current candidate pairs, including 204 positives,
from seven earlier development sets. No examples from either new period
enter the fit. For each pair let x be its 71 features including the intercept,
y its binary correctness label and z the inner product of x and w. Minimize

```text
sum(log(1 + exp(z)) - y × z) + ½ ||w||²
```

The identity term added to the Hessian makes the Newton system positive
definite. [The Go fit](../../../../examples/reuse-qualification/shadow/contrast_fit.go)
uses Cholesky solves. Tests compare logits with a separate NumPy calculation.
The model combines score margins, question and answer overlap, evidence span
positions, structure and number changes. A high score cannot override the
[preconditions](../../../../examples/reuse-qualification/shadow/contrast_ridge.go).
In particular, competing survivors abstain. Reads are cached only within one
organization's case, with every required read accounted for on a miss.

All seven development sets informed feature and threshold choices. Leaving
out each set when fitting recovered 75 correct proposals on 408 targets,
zero wrong, **18.4% development coverage**. This exploratory count cannot
establish a risk guarantee. Directional question entailment is fallible.
Vetoes recognize some changes in instructions but cannot cover arbitrary
constraints. Overlapping answer spans can omit facts or conflate two roles.

### Evidence and replay

The [fresh trace](trace.json) records service, queueing, admission, token
counts and real exact repeats. The [blind grades](grades.json) bind each
judgment to a question and answer hash. The [reader measurements](encoder.jsonl)
retain every required scalar read. Raw model outputs, embeddings, credentials
and databases are excluded. Run offline from the source root.

```sh
go test ./examples/reuse-qualification/... -run 'Contrast|Ridge' -v
go run ./examples/reuse-qualification/shadow/contrast --ridge-report \
  docs/benchmarks/reuse-qualification/ridge
```

The JSON separates first-profile risk counts from repeated hardware
profiles. It includes per-organization, family and traffic results, reason
codes, source and target service, per-model tokens and p50/p95 latencies.
The 14 organizations are the units for the descriptive lower estimate.
For each organization subtract incremental service from avoided service,
including an equal share of cold start, then add the chosen penalty per
additional correct outcome. Divide total savings by permitted first requests.
For the lower estimate subtract 1.771 times the cluster standard error
based on each organization's residual from this ratio. Time spent waiting
in the incoming queue gets no savings credit. Exact-repeat service cancels.

For a separately authorized collection, see the [CPU setup](../contrast/README.md#optional-collection).
The prior training measurements are embedded. Use the separate commands below
with unused private locations. Each fresh scope caps Qwen input at 90,000 and
output at 4,800. The four CPU measurements allow at most 1,264 pair reads.
Never retry uncertain work or count a re-run of public cases as a new holdout.

```sh
go run ./examples/reuse-qualification --ridge-live "$PRIVATE/fresh"
go run ./examples/reuse-qualification/shadow/contrast ridge \
  "$PYTHON" "$WEIGHTS" "$PRIVATE/encoder.jsonl"
```

Even zero observed wrong returns would require at least 561 independent served
decisions per family and traffic group under the [original simultaneous
risk rule](../../../../examples/reuse-qualification/shadow/protocol.md).
Only the first target per organization counts in planning. Additional
requests and profile repeats cannot fill the shortfall. Actual acceptance,
the cost of corrections and evidence from the intended deployment are
absent. Neither replay nor a green build can enable serving.
