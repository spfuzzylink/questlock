# Fitted reader • separate prospective evaluation

## What

The [first sequential policy](plan.md) proposed only one of 28 valid
reuses. The new hypothesis is that learned scoring can tolerate paraphrased
evidence and shifted answer boundaries while still rejecting role reversals
and incomplete requests. Keep both results and all earlier failures.

## Why

Literal interval agreement is brittle across free-form answers. A good
ranking by itself can still select unsupported claims and partial answers.
Measure the final decision, including every veto and fallback.

## How

Use seven previously published development sets, 102 organizations and
784 source/target pairs from current requests. Fit ridge logistic regression
in Go with penalty one including the intercept and 14 Newton steps. Use the
two frozen readers, lexical overlap, ordered interval comparisons and
question/answer structure. Check the fixed policy with each development set
left out in turn. Exploratory development scores informed the choices.
This is not independent calibration. The sports period motivated the design
but contributes no fitted observations. Freeze before a separate author
writes any new cases. No refitting or model choice based on this evaluation.

[The rule](../contrast_ridge.go) discards changed constraints and obvious
substitutions. Both original and target must beat null on the evidence.
Demand a minimum directional question score above .005, a target-on-answer
margin at least −10 and positive support from the evidence or extracted
values. Require a logit strictly above 0.5. Accept a unique survivor only.
This cutoff is on a linear predictor, not a probability or a risk guarantee.
Abstention uses the same fresh arm. Both answer readers are fallible.

Use a newly written 14-organization, 56-question period, original strata,
two blind reviews and adjudication, identical four profiles and all gates
from the [first plan](plan.md). Use the same trained weights in each profile.
Charge fitting on the retained development measurements once in CPU startup.
Also report a sensitivity charging the full earlier development collection.
At most 316 model reads per profile, 512 tokens each. Generation is capped
at 90,000 input and 4,800 output tokens per scope. No paid fallback, new
provider, inference retry or serving change. This experiment cannot certify
real deployment risk or costs.
