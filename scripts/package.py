#!/usr/bin/env python3
"""Build portable release archives from an explicit public-file allowlist."""

import argparse
import gzip
import hashlib
import io
import json
from pathlib import Path
import re
import subprocess
import tarfile
import tempfile
import os
import sys
import stat
import zipfile


ROOT = Path(__file__).resolve().parents[1]
TARGETS = ("darwin/amd64", "darwin/arm64", "linux/amd64", "linux/arm64")
PUBLIC_FILES = (
    # The published audit links the retained evidence and its Go tests.
    "docs/benchmarks/reuse-qualification/README.md",
    "docs/benchmarks/reuse-qualification/guard/README.md",
    "docs/benchmarks/reuse-qualification/guard/remaining.json",
    "docs/benchmarks/reuse-qualification/guard/remaining-grades.json",
    "examples/reuse-qualification/shadow/contrast/remaining.md",
    "docs/benchmarks/reuse-qualification/guard/grades.json",
    "docs/benchmarks/reuse-qualification/guard/encoder.jsonl",
    "docs/benchmarks/reuse-qualification/guard/trace.json",
    "docs/benchmarks/reuse-qualification/ridge/README.md",
    "docs/benchmarks/reuse-qualification/ridge/grades.json",
    "docs/benchmarks/reuse-qualification/ridge/encoder.jsonl",
    "docs/benchmarks/reuse-qualification/ridge/trace.json",
    "docs/benchmarks/reuse-qualification/contrast/README.md",
    "docs/benchmarks/reuse-qualification/contrast/trace.json",
    "docs/benchmarks/reuse-qualification/contrast/grades.json",
    "docs/benchmarks/reuse-qualification/contrast/encoder.jsonl",
    "docs/benchmarks/reuse-qualification/shadow/README.md",
    "docs/benchmarks/reuse-qualification/shadow/grades.json",
    "docs/benchmarks/reuse-qualification/shadow/report.md",
    "docs/benchmarks/reuse-qualification/shadow/trace.json",
    "docs/benchmarks/reuse-qualification/body-first-stop.json",
    "docs/benchmarks/reuse-qualification/body-observations.json",
    "docs/benchmarks/reuse-qualification/body-remaining.patch",
    "docs/benchmarks/reuse-qualification/body-report.md",
    "docs/benchmarks/reuse-qualification/body.md",
    "docs/benchmarks/reuse-qualification/bound-observations.json",
    "docs/benchmarks/reuse-qualification/bound-report.md",
    "docs/benchmarks/reuse-qualification/bound.md",
    "docs/benchmarks/reuse-qualification/continuation.patch",
    "docs/benchmarks/reuse-qualification/first-stop.json",
    "docs/benchmarks/reuse-qualification/intent-interrupted.json",
    "docs/benchmarks/reuse-qualification/layout-observations.json",
    "docs/benchmarks/reuse-qualification/layout-report.md",
    "docs/benchmarks/reuse-qualification/layout.md",
    "docs/benchmarks/reuse-qualification/observations.json",
    "docs/benchmarks/reuse-qualification/report.md",
    "docs/benchmarks/reuse-qualification/selector-observations.json",
    "docs/benchmarks/reuse-qualification/selector-report.md",
    "docs/benchmarks/reuse-qualification/selector.md",
    "examples/approved-replies/README.md",
    "examples/approved-replies/invitation-topic.json",
    "examples/approved-replies/questions.md",
    "examples/approved-replies/invitations.json",
    "examples/approved-replies/invitations-reviewed.json",
    "questions/topic.go",
    "examples/reuse-qualification/README.md",
    "docs/reuse-audit.md",
    "docs/reuse-field-study.md",
    "docs/reviewer-onboarding.md",
    "examples/reuse-qualification/shadow/screens.md",
    "examples/reuse-qualification/shadow/clarify.md",
    "examples/reuse-qualification/shadow/agreement.go",
    "examples/reuse-qualification/shadow/condition.go",
    "examples/reuse-qualification/shadow/condition_test.go",
    "examples/reuse-qualification/shadow/route_test.go",
    "examples/reuse-qualification/shadow/condition.md",
    "examples/reuse-qualification/shadow/assumption.go",
    "examples/reuse-qualification/shadow/isolation.go",
    "examples/reuse-qualification/shadow/isolation.md",
    "examples/reuse-qualification/shadow/isolation_replay_test.go",
    "examples/reuse-qualification/shadow/isolation_test.go",
    "examples/reuse-qualification/shadow/testdata/grove/entailment.csv",
    "examples/reuse-qualification/shadow/testdata/grove/isolation.csv",
    "examples/reuse-qualification/shadow/testdata/kite/entailment.csv",
    "examples/reuse-qualification/shadow/testdata/kite/isolation.csv",
    "examples/reuse-qualification/shadow/testdata/night/a.txt",
    "examples/reuse-qualification/shadow/testdata/night/b.txt",
    "examples/reuse-qualification/shadow/testdata/night/entailment.csv",
    "examples/reuse-qualification/shadow/testdata/night/isolation.csv",
    "examples/reuse-qualification/shadow/testdata/night/period.json",
    "examples/reuse-qualification/shadow/testdata/night/plan.md",
    "examples/reuse-qualification/shadow/testdata/night/resolved.txt",
    "examples/reuse-qualification/shadow/pair.go",
    "examples/reuse-qualification/shadow/pair.md",
    "examples/reuse-qualification/shadow/pair_measure_test.go",
    "examples/reuse-qualification/shadow/pair_replay_test.go",
    "examples/reuse-qualification/shadow/pair_test.go",
    "examples/reuse-qualification/shadow/testdata/grove/a.txt",
    "examples/reuse-qualification/shadow/testdata/grove/b.txt",
    "examples/reuse-qualification/shadow/testdata/grove/direct.csv",
    "examples/reuse-qualification/shadow/testdata/grove/pairs.csv",
    "examples/reuse-qualification/shadow/testdata/grove/period.json",
    "examples/reuse-qualification/shadow/testdata/grove/plan.md",
    "examples/reuse-qualification/shadow/testdata/grove/resolved.txt",
    "examples/reuse-qualification/shadow/testdata/kite/a.txt",
    "examples/reuse-qualification/shadow/testdata/kite/b.txt",
    "examples/reuse-qualification/shadow/testdata/kite/baseline.csv",
    "examples/reuse-qualification/shadow/testdata/kite/direct.csv",
    "examples/reuse-qualification/shadow/testdata/kite/pairs.csv",
    "examples/reuse-qualification/shadow/testdata/kite/period.json",
    "examples/reuse-qualification/shadow/testdata/kite/resolved.txt",
    "examples/reuse-qualification/shadow/testdata/trail/a.txt",
    "examples/reuse-qualification/shadow/testdata/trail/b.txt",
    "examples/reuse-qualification/shadow/testdata/trail/period.json",
    "examples/reuse-qualification/shadow/testdata/trail/resolved.txt",
    "examples/reuse-qualification/shadow/testdata/condition.csv",
    "examples/reuse-qualification/shadow/testdata/order.csv",
    "examples/reuse-qualification/shadow/testdata/loom/a.txt",
    "examples/reuse-qualification/shadow/testdata/loom/b.txt",
    "examples/reuse-qualification/shadow/testdata/loom/measure.jsonl",
    "examples/reuse-qualification/shadow/testdata/loom/period.json",
    "examples/reuse-qualification/shadow/testdata/loom/plan.md",
    "examples/reuse-qualification/shadow/testdata/loom/resolved.txt",
    "examples/reuse-qualification/shadow/risk.md",
    "examples/reuse-qualification/shadow/stages.md",
    "examples/reuse-qualification/shadow/testdata/book/a.txt",
    "examples/reuse-qualification/shadow/testdata/book/b.txt",
    "examples/reuse-qualification/shadow/testdata/book/measure.jsonl",
    "examples/reuse-qualification/shadow/testdata/book/period.json",
    "examples/reuse-qualification/shadow/testdata/book/plan.md",
    "examples/reuse-qualification/shadow/testdata/book/resolved.txt",
    "examples/reuse-qualification/shadow/clarify.go",
    "examples/reuse-qualification/shadow/clarify_test.go",
    "examples/reuse-qualification/shadow/direction.go",
    "examples/reuse-qualification/shadow/risk.go",
    "examples/reuse-qualification/shadow/risk_test.go",
    "examples/reuse-qualification/shadow/stages.go",
    "examples/reuse-qualification/shadow/stages_test.go",
    "semantic/field.go",
    "outcomes/field.go",
    "outcomes/intake.go",
    "examples/reuse-qualification/review.html",
    "examples/reuse-qualification/feedback/main.go",
    "examples/reuse-qualification/feedback/main_test.go",
    "examples/reuse-qualification/shadow/ambiguity.go",
    "examples/reuse-qualification/shadow/ambiguity_test.go",
    "examples/reuse-qualification/shadow/adaptive.go",
    "examples/reuse-qualification/shadow/adaptive_test.go",
    "examples/reuse-qualification/shadow/comparison_test.go",
    "examples/reuse-qualification/shadow/contextual.go",
    "examples/reuse-qualification/shadow/contextual_test.go",
    "examples/reuse-qualification/shadow/focus.go",
    "examples/reuse-qualification/shadow/screens_test.go",
    "examples/reuse-qualification/shadow/testdata/field/a.txt",
    "examples/reuse-qualification/shadow/testdata/field/b.txt",
    "examples/reuse-qualification/shadow/testdata/field/measure.jsonl",
    "examples/reuse-qualification/shadow/testdata/field/period.json",
    "examples/reuse-qualification/shadow/testdata/field/resolved.txt",
    "examples/reuse-qualification/shadow/testdata/wave/a.txt",
    "examples/reuse-qualification/shadow/testdata/wave/b.txt",
    "examples/reuse-qualification/shadow/testdata/wave/judgments.txt",
    "examples/reuse-qualification/shadow/testdata/wave/measure.jsonl",
    "examples/reuse-qualification/shadow/testdata/wave/period.json",
    "examples/reuse-qualification/shadow/testdata/wave/resolved.txt",
    "examples/reuse-qualification/shadow/testdata/tide/a.txt",
    "examples/reuse-qualification/shadow/testdata/tide/b.txt",
    "examples/reuse-qualification/shadow/testdata/tide/grades.json",
    "examples/reuse-qualification/shadow/testdata/tide/judgments.txt",
    "examples/reuse-qualification/shadow/testdata/tide/measure.jsonl",
    "examples/reuse-qualification/shadow/testdata/tide/period.json",
    "examples/reuse-qualification/shadow/testdata/tide/resolved.txt",
    "examples/reuse-qualification/shadow/testdata/tide/trace.json",

    "semantic/audit.go",
    "examples/reuse-qualification/contrast_live.go",
    "examples/reuse-qualification/contrast_live_test.go",
    "examples/reuse-qualification/shadow/contrast/main.go",
    "examples/reuse-qualification/shadow/contrast_fit.go",
    "examples/reuse-qualification/shadow/contrast_fit_test.go",
    "examples/reuse-qualification/shadow/contrast_ridge.go",
    "examples/reuse-qualification/shadow/contrast/ridge.md",
    "examples/reuse-qualification/shadow/testdata/ridge.json",
    "examples/reuse-qualification/shadow/testdata/ridge-first.txt",
    "examples/reuse-qualification/shadow/testdata/ridge-second.txt",
    "examples/reuse-qualification/shadow/testdata/ridge-resolved.txt",
    "examples/reuse-qualification/shadow/contrast_guard.go",
    "examples/reuse-qualification/shadow/contrast/guard.md",
    "examples/reuse-qualification/shadow/testdata/guard.json",
    "examples/reuse-qualification/shadow/testdata/guard-first.txt",
    "examples/reuse-qualification/shadow/testdata/guard-second.txt",
    "examples/reuse-qualification/shadow/testdata/guard-resolved.txt",
    "examples/reuse-qualification/shadow/contrast.go",
    "examples/reuse-qualification/shadow/contrast_cost.go",
    "examples/reuse-qualification/shadow/contrast_cost_test.go",
    "examples/reuse-qualification/shadow/contrast_dev_test.go",
    "examples/reuse-qualification/shadow/contrast_model.go",
    "examples/reuse-qualification/shadow/contrast_read.go",
    "examples/reuse-qualification/shadow/contrast_report.go",
    "examples/reuse-qualification/shadow/contrast/plan.md",
    "examples/reuse-qualification/shadow/contrast/encode.py",
    "examples/reuse-qualification/shadow/testdata/proof.json",
    "examples/reuse-qualification/shadow/testdata/proof-first.txt",
    "examples/reuse-qualification/shadow/testdata/proof-second.txt",
    "examples/reuse-qualification/shadow/testdata/proof-resolved.txt",
    "examples/reuse-qualification/shadow/testdata/contrast-dev.jsonl",
    "examples/reuse-qualification/shadow/audit.go",
    "examples/reuse-qualification/shadow/audit_test.go",
    "examples/reuse-qualification/shadow/span.go",
    "examples/reuse-qualification/shadow/span_test.go",
    "examples/reuse-qualification/shadow/binding.go",
    "examples/reuse-qualification/shadow/witness.go",
    "examples/reuse-qualification/shadow/testdata/novel.json",
    "examples/reuse-qualification/shadow/testdata/novel.txt",
    "examples/reuse-qualification/shadow/testdata/hold.json",
    "examples/reuse-qualification/shadow/testdata/hold.txt",
    "examples/reuse-qualification/shadow/testdata/final.json",
    "examples/reuse-qualification/shadow/testdata/final.txt",
    "examples/reuse-qualification/shadow/README.md",
    "examples/reuse-qualification/shadow/diagnostic.go",
    "examples/reuse-qualification/shadow/economics.go",
    "examples/reuse-qualification/shadow/economics_test.go",
    "examples/reuse-qualification/shadow/replay.go",
    "examples/reuse-qualification/shadow/replay_test.go",
    "examples/reuse-qualification/shadow/trace.go",
    "examples/reuse-qualification/shadow/validation.go",
    "examples/reuse-qualification/shadow/validation_test.go",
    "examples/reuse-qualification/shadow_live.go",
    "examples/reuse-qualification/shadow_live_test.go",
    "examples/reuse-qualification/shadow/cmd/main.go",
    "examples/reuse-qualification/shadow/models.go",
    "examples/reuse-qualification/shadow/models_test.go",
    "examples/reuse-qualification/shadow/protocol.md",
    "examples/reuse-qualification/shadow/score.go",
    "examples/reuse-qualification/shadow/score_test.go",
    "examples/reuse-qualification/shadow/study.go",
    "examples/reuse-qualification/shadow/study_test.go",
    "examples/reuse-qualification/shadow/testdata/audit.json",
    "examples/reuse-qualification/shadow/testdata/calibrate.json",
    "examples/reuse-qualification/shadow/testdata/labels.txt",
    "examples/reuse-qualification/shadow/testdata/resolved.txt",
    "examples/reuse-qualification/shadow/testdata/review.txt",
    "examples/reuse-qualification/shadow/testdata/select.json",
    "examples/reuse-qualification/shadow/testdata/train.json",
    "examples/reuse-qualification/body-plan.md",
    "examples/reuse-qualification/body.go",
    "examples/reuse-qualification/body.json",
    "examples/reuse-qualification/body_report.go",
    "examples/reuse-qualification/body_report_test.go",
    "examples/reuse-qualification/bound-plan.md",
    "examples/reuse-qualification/bound-topics.json",
    "examples/reuse-qualification/bound.go",
    "examples/reuse-qualification/bound.json",
    "examples/reuse-qualification/bound_test.go",
    "examples/reuse-qualification/continuation.md",
    "examples/reuse-qualification/evidence.go",
    "examples/reuse-qualification/evidence_test.go",
    "examples/reuse-qualification/fresh.json",
    "examples/reuse-qualification/intent-plan.md",
    "examples/reuse-qualification/intent.go",
    "examples/reuse-qualification/intent.json",
    "examples/reuse-qualification/intent_report.go",
    "examples/reuse-qualification/intent_report_test.go",
    "examples/reuse-qualification/intent_test.go",
    "examples/reuse-qualification/layout-fresh.json",
    "examples/reuse-qualification/layout-plan.md",
    "examples/reuse-qualification/layout-topics.json",
    "examples/reuse-qualification/layout.go",
    "examples/reuse-qualification/layout.json",
    "examples/reuse-qualification/layout_test.go",
    "examples/reuse-qualification/lookup-topics.json",
    "examples/reuse-qualification/lookup.json",
    "examples/reuse-qualification/live.go",
    "examples/reuse-qualification/live_test.go",
    "examples/reuse-qualification/main.go",
    "examples/reuse-qualification/passage/body.go",
    "examples/reuse-qualification/passage/body_test.go",
    "examples/reuse-qualification/passage/bound.go",
    "examples/reuse-qualification/passage/bound_test.go",
    "examples/reuse-qualification/passage/layout.go",
    "examples/reuse-qualification/passage/layout_test.go",
    "examples/reuse-qualification/passage/local.go",
    "examples/reuse-qualification/passage/passage.go",
    "examples/reuse-qualification/passage/passage_test.go",
    "examples/reuse-qualification/passage/topic.go",
    "examples/reuse-qualification/passage/topic_test.go",
    "examples/reuse-qualification/plan.md",
    "examples/reuse-qualification/protocol.go",
    "examples/reuse-qualification/protocol_test.go",
    "examples/reuse-qualification/report.go",
    "examples/reuse-qualification/report_test.go",
    "examples/reuse-qualification/retained_test.go",
    "examples/reuse-qualification/selector-plan.md",
    "examples/reuse-qualification/selector.go",
    "examples/reuse-qualification/selector_report.go",
    "examples/reuse-qualification/selector_report_test.go",
    "examples/reuse-qualification/selector_test.go",
    "examples/reuse-qualification/topics.json",
    "examples/reuse-qualification/workload.json",
    "docs/capacity-routing.md",
    "examples/capacity-dispatch/main.go", "examples/capacity-dispatch/README.md",
    "docs/factorized-reuse.md",
    "docs/benchmarks/factorized-reuse/README.md",
    "docs/benchmarks/factorized-reuse/assessment-memory-stop-pilot24.json",
    "docs/benchmarks/factorized-reuse/compact-pilot.json",
    "docs/benchmarks/factorized-reuse/evidence-pilot-discarded.json",
    "docs/benchmarks/factorized-reuse/explicit-deadline-pilot.json",
    "docs/benchmarks/factorized-reuse/explicit-deadline-r3.json",
    "docs/benchmarks/factorized-reuse/guard4-r3.json",
    "docs/benchmarks/factorized-reuse/index.json",
    "docs/benchmarks/factorized-reuse/pair14-thinking-pilot.json",
    "docs/benchmarks/factorized-reuse/pilot-cases.json",
    "docs/benchmarks/factorized-reuse/pilot24-cases.json",
    "docs/benchmarks/factorized-reuse/pilot24-derivation.json",
    "docs/benchmarks/factorized-reuse/r3-cases.json",
    "docs/benchmarks/factorized-reuse/relation-deadline-pilot.json",
    "docs/benchmarks/factorized-reuse/same-model-pilot.json",
    "docs/benchmarks/factorized-reuse/sampled-thinking-pilot.json",
    "docs/benchmarks/factorized-reuse/target-contract-pilot24.json",
    "docs/benchmarks/factorized-reuse/thinking-pilot.json",
    "docs/benchmarks/factorized-reuse/verify.py",
    "examples/paraphrase-reuse/main.go", "examples/paraphrase-reuse/helpers.go",
    "examples/paraphrase-reuse/case_options.go",
    "examples/paraphrase-reuse/report.go", "examples/paraphrase-reuse/resource-policy.json",
    "examples/paraphrase-reuse/cases.json", "examples/paraphrase-reuse/README.md",
    "docs/benchmarks/reuse-efficiency/approved-forms-live.jsonl",
    "docs/benchmarks/reuse-efficiency/approved-forms-summary.json",
    "examples/approved-questions/main.go", "examples/approved-questions/cases.json",
    "examples/approved-questions/README.md",
    'docs/reuse-efficiency-validation-v0.16.0.md',
    'docs/benchmarks/reuse-efficiency/index.json',
    'docs/benchmarks/reuse-efficiency/development-pilot.json',
    'docs/benchmarks/reuse-efficiency/withheld-native-prototype.json',
    'docs/benchmarks/reuse-efficiency/verify.py',
    'docs/benchmarks/reuse-efficiency/runs/pilot.json',
    'docs/benchmarks/reuse-efficiency/runs/baseline-v15-independent.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-single-independent.json',
    'docs/benchmarks/reuse-efficiency/runs/baseline-v15-unsupported.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-single-unsupported.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-batch-independent.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-batch-v2-independent.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-batch-v2-unsupported.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-batch-v2-pairs-independent.json',
    'docs/benchmarks/reuse-efficiency/runs/baseline-v15-round2.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-batch-v2-round2.json',
    'docs/benchmarks/reuse-efficiency/runs/baseline-v15-round2-unsupported.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-batch-v2-round2-unsupported.json',
    'docs/benchmarks/reuse-efficiency/runs/baseline-v15-round3-065.json',
    'docs/benchmarks/reuse-efficiency/runs/baseline-v15-round3-040.json',
    'docs/benchmarks/reuse-efficiency/runs/baseline-v15-round3-unsupported.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-pair-round3-065.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-pair-round3-040.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-single-round3-040.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-pair-round3-unsupported.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-single-round3-unsupported.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-pair-guard3-round1.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-single-guard3-round1.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-pair-guard3-round2.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-single-guard3-round2.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-pair-guard3-unsupported.json',
    'docs/benchmarks/reuse-efficiency/runs/candidate-single-guard3-unsupported.json',
    'docs/benchmarks/reuse-efficiency/runs/pair-v4-round1.json',
    'docs/benchmarks/reuse-efficiency/runs/pair-v4-round2.json',
    'docs/benchmarks/reuse-efficiency/runs/pair-v4-round3.json',
    'docs/benchmarks/reuse-efficiency/runs/pair-v4-unsupported1.json',
    'docs/benchmarks/reuse-efficiency/runs/pair-v4-unsupported2.json',
    'docs/benchmarks/reuse-efficiency/runs/pair-v4-unsupported3.json',
    'docs/benchmarks/reuse-efficiency/runs/baseline-v15-round4-065.json',
    'docs/benchmarks/reuse-efficiency/runs/pair-v4-round4-065.json',
    'docs/benchmarks/reuse-efficiency/runs/baseline-v15-round4-040.json',
    'docs/benchmarks/reuse-efficiency/runs/pair-v4-round4-040.json',
    'docs/benchmarks/reuse-efficiency/runs/baseline-v15-round4-unsupported.json',
    'docs/benchmarks/reuse-efficiency/runs/pair-v4-round4-unsupported.json',
    "docs/approved-questions.md", "examples/approved-questions/policy.json",
    "docs/diagrams/approved-questions.drawio", "docs/diagrams/approved-questions.svg",
    "examples/semantic/independent-evaluation.json", "examples/semantic/independent-evaluation-rubric.md",
    "examples/semantic/unsupported-answer-evaluation.json", "examples/semantic/unsupported-answer-evaluation-rubric.md",
    "examples/semantic/independent-round2-evaluation.json", "examples/semantic/independent-round2-rubric.md",
    "examples/semantic/unsupported-round2-evaluation.json", "examples/semantic/unsupported-round2-rubric.md",
    "examples/semantic/independent-round3-evaluation.json", "examples/semantic/independent-round3-rubric.md",
    "examples/semantic/unsupported-round3-evaluation.json", "examples/semantic/unsupported-round3-rubric.md",
    "examples/semantic/independent-round4-evaluation.json", "examples/semantic/independent-round4-rubric.md",
    "examples/semantic/unsupported-round4-evaluation.json", "examples/semantic/unsupported-round4-rubric.md",
    "docs/controlled-reuse-validation-v0.15.0.md", "docs/controlled-reuse-validation-v0.15.0.json",
    "docs/controlled-reuse.md", "docs/diagrams/controlled-reuse.drawio", "docs/diagrams/controlled-reuse.svg",
    "examples/semantic/controlled-evaluation.json",
    "examples/semantic/support-faq.controlled.request.json",
    "examples/semantic/support-faq.controlled-paraphrase.request.json",
    "docs/semantic-shadow.md", "docs/semantic-shadow-validation-v0.14.0.json",
    "docs/diagrams/semantic-shadow.drawio", "docs/diagrams/semantic-shadow.svg",
    "examples/semantic/README.md", "examples/semantic/support-faq.request.json",
    "examples/semantic/support-faq.paraphrase.request.json", "examples/semantic/support-faq.changed-evidence.request.json",
    "docs/writing-reuse-success-report.md",
    "docs/benchmarks/writing-reuse/observation.json", "docs/benchmarks/writing-reuse/request.json",
    "docs/benchmarks/writing-reuse/answer.txt", "docs/benchmarks/writing-reuse/verify.py",
    "docs/writing-workflows.md", "examples/writing/README.md",
    "examples/writing/reference.json", "examples/writing/evidence.json", "examples/writing/changed-evidence.json",
    "docs/diagrams/writing-workflows.drawio", "docs/diagrams/writing-workflows.svg",
    "docs/storage-retention.md", "examples/storage/retention.json",
    "docs/storage-validation-v0.12.0.md",
    "docs/diagrams/storage-retention.drawio", "docs/diagrams/storage-retention.svg",
    "docs/plugins.md", "docs/plugin-validation-v0.11.0.md",
    "docs/plugin-validation-v0.11.0.json", "docs/diagrams/plugins.drawio", "docs/diagrams/plugins.svg",
    "docs/execution-validation-v0.10.0.md", "docs/execution-validation-v0.10.0.json",
    "docs/go-integration.md", "examples/execution/README.md",
    "examples/execution/main.go", "examples/execution/local-task.json",
    "examples/execution/sglang-task.json", "examples/execution/hosted-budget.example.json",
    "examples/execution/admission.json",
    "docs/local-agent-teams.md", "docs/diagrams/local-agent-teams.drawio",
    "docs/diagrams/local-agent-teams.svg", "examples/teams/README.md",
    "docs/local-team-validation-v0.9.0.md", "docs/local-team-validation-v0.9.0.json",
    "docs/local-team-validation-v0.9.1.md", "docs/local-team-validation-v0.9.1.json",
    "examples/teams/qualified-suite-v0.9.1.json",
    "examples/teams/independent-validation-v0.9.1.json",
    "examples/teams/local-uncertain.request.json", "examples/teams/reasoning-resources.json",
    "examples/teams/codex-baseline-v0.9.0/ticket.json",
    "examples/teams/codex-baseline-v0.9.0/route.json",
    "examples/teams/codex-baseline-v0.9.0/queue.json",
    "examples/teams/codex-baseline-v0.9.0/uncertain.json",
    "examples/teams/codex-baseline-v0.9.0/resources.json",
    "examples/teams/codex-baseline-v0.9.0/rework.json",
    "examples/teams/local-observations-v0.9.1/ticket.json",
    "examples/teams/local-observations-v0.9.1/route.json",
    "examples/teams/local-observations-v0.9.1/queue.json",
    "examples/teams/local-observations-v0.9.1/uncertain.json",
    "examples/teams/local-observations-v0.9.1/resources.json",
    "examples/teams/local-observations-v0.9.1/rework.json",
    "assets/questlock-brand.svg", "docs/onboarding.md", "docs/success-report-v0.7.0.md",
    "docs/diagrams/onboarding.drawio", "docs/diagrams/onboarding.svg",
    "docs/second-gate.md", "docs/diagrams/second-gate.drawio", "docs/diagrams/second-gate.svg",
    "examples/edge/README.md",
    "docs/adaptive-admission.md",
    "docs/system-one.md",
    "docs/diagrams/system-one.drawio",
    "docs/diagrams/system-one.svg",
    "optional/system-one/requirements.txt",
    "optional/system-one/TypeSafe-LICENSE",
    "optional/system-one/TypeSafe-SDK-LICENSE",
    "optional/system-one/reuse.json",
    "optional/system-one/route.json",
    "optional/system-one/approved-local-task.json",
    "docs/local-coordination.md",
    "docs/diagrams/local-coordination.drawio",
    "docs/diagrams/local-coordination.svg",
    "examples/preferences/README.md",
    "examples/preferences/local-only.request.json",
    "examples/preferences/personal-instructions.example.md",
    "LICENSE", "ATTRIBUTION.md", "BRANDING.md", "THIRD_PARTY_NOTICES.md",
    "README.md", "CONTRIBUTING.md", "ACCESSIBILITY.md", "SECURITY.md", "VERSION",
    "assets/questlock-banner.svg", "assets/questlock-evolution.svg", "assets/questlock-v0.3.0.svg", "assets/questlock-v0.4.0.svg", "docs/release-notes.md",
    "docs/installation.md", "docs/containers.md", "docs/use-cases.md", "docs/api.md",
    "docs/architecture.md", "docs/deployment.md", "docs/validation.md", "docs/maintenance.md",
    "docs/model-workflows.md", "docs/model-architecture.md", "docs/positioning.md", "docs/local-models.md",
    "docs/inference-observability.md", "docs/delegation.md", "docs/measurements-v0.3.0.md",
    "docs/outcomes.md",
    "assets/questlock-v0.6.0.svg", "docs/checked-revisions.md",
    "docs/diagrams/checked-revisions.drawio", "docs/diagrams/checked-revisions.svg",
    "examples/revisions/README.md", "examples/revisions/bold-product.json",
    "examples/revisions/bold-mission.json", "examples/revisions/json-status.json",
    "examples/revisions/comparison.json",
    "assets/questlock-v0.5.0.svg", "docs/runtime-cache.md",
    "docs/diagrams/runtime-layers.drawio", "docs/diagrams/runtime-layers.svg",
    "deploy/sglang/README.md", "deploy/sglang/dense.json", "deploy/sglang/hicache.json",
    "deploy/sglang/hisparse.json", "deploy/sglang/hisparse-prefill.json", "deploy/sglang/task.json",
    "examples/inference/openrouter-summary.json",
    "docs/diagrams/human-outcomes.drawio", "docs/diagrams/human-outcomes.svg",
    "docs/diagrams/model-workflows.drawio", "docs/diagrams/model-system.svg", "docs/diagrams/model-lifecycle.svg",
    "docs/diagrams/inference-runtime.drawio", "docs/diagrams/inference-runtime.svg",
    "evaluation/fixtures/quickstart.json",
    "examples/model-workflows/openai-handoff.json", "examples/model-workflows/claude-handoff.json",
    "examples/model-workflows/local-handoff.json",
    "examples/outcomes/README.md", "examples/outcomes/completed-run.json",
    "examples/outcomes/failed-run.json", "examples/outcomes/reuse-run.json",
    "examples/outcomes/unknown-run.json", "examples/outcomes/accept.json",
    "examples/outcomes/rewrite.json", "examples/outcomes/reaccept.json",
    "examples/outcomes/reject.json", "examples/outcomes/unknown-effort.json",
    "examples/outcomes/cohort.json",
)

PLUGIN_FILES = (
    ".agents/plugins/marketplace.json", ".claude-plugin/marketplace.json",
    "plugins/openai/plugin.json", "plugins/openai/mcp.json",
    "plugins/claude/.claude-plugin/plugin.json", "plugins/claude/.mcp.json",
) + tuple(
    f"plugins/{client}/{name}"
    for client in ("openai", "claude")
    for name in ("README.md", "VERSION", "skills/questlock/SKILL.md",
                 "scripts/run.sh", "scripts/install.sh", "assets/questlock-icon.svg",
                 "examples/checked-json.json", "examples/local-extraction.json",
                 "LICENSE", "ATTRIBUTION.md", "THIRD_PARTY_NOTICES.md")
)


def public_file(root, name):
    path = root
    for part in Path(name).parts:
        path = path / part
        if path.is_symlink():
            raise ValueError("release inputs must not be symlinks")
    if not path.is_file():
        raise ValueError("a required release document is missing")
    return path.read_bytes()


def archive(output, binary, documents, metadata):
    """Normalize archive metadata so local usernames/paths never enter packages."""
    members = {"questlock": binary, **documents,
               "BUILDINFO.json": (json.dumps(metadata, sort_keys=True, indent=2) + "\n").encode()}
    with output.open("wb") as raw:
        with gzip.GzipFile(fileobj=raw, mode="wb", filename="", mtime=0) as compressed:
            with tarfile.open(fileobj=compressed, mode="w", format=tarfile.USTAR_FORMAT) as bundle:
                for name, data in members.items():
                    info = tarfile.TarInfo(name)
                    info.size = len(data)
                    info.mode = 0o755 if name == "questlock" else 0o644
                    info.uid = info.gid = info.mtime = 0
                    info.uname = info.gname = ""
                    bundle.addfile(info, io.BytesIO(data))


def plugin_archive(output, binary, files, metadata):
    """One offline catalog for both clients, with no host installation state."""
    members = dict(files)
    for client in ("openai", "claude"):
        members[f"plugins/{client}/bin/questlock"] = binary
        for name in ("LICENSE", "ATTRIBUTION.md", "THIRD_PARTY_NOTICES.md"):
            members[f"plugins/{client}/{name}"] = files[name]
    members["BUILDINFO.json"] = (json.dumps(metadata, sort_keys=True, indent=2) + "\n").encode()
    with zipfile.ZipFile(output, "w", compression=zipfile.ZIP_DEFLATED, compresslevel=9) as bundle:
        for name, data in sorted(members.items()):
            entry = zipfile.ZipInfo(name, date_time=(1980, 1, 1, 0, 0, 0))
            mode = 0o755 if name.endswith(("/bin/questlock", ".sh")) else 0o644
            entry.create_system = 3
            entry.external_attr = (stat.S_IFREG | mode) << 16
            entry.compress_type = zipfile.ZIP_DEFLATED
            bundle.writestr(entry, data)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--target", action="append", choices=TARGETS,
                        help="build only this target; repeat to select several (default: all four)")
    parser.add_argument("--output", type=Path, default=ROOT / "dist")
    args = parser.parse_args()
    version = (ROOT / "VERSION").read_text().strip()
    if not re.fullmatch(r"[0-9]+\.[0-9]+\.[0-9]+", version):
        parser.error("VERSION must contain a plain semantic version such as 0.1.0")
    # A dependency/toolchain change must not silently ship stale legal notices.
    subprocess.run([sys.executable, str(ROOT / "scripts/generate-notices.py"), "--check"], cwd=ROOT, check=True)
    documents = {name: public_file(ROOT, name) for name in PUBLIC_FILES}
    plugin_files = {**documents, **{name: public_file(ROOT, name) for name in PLUGIN_FILES}}
    commit = subprocess.check_output(["git", "rev-parse", "HEAD"], cwd=ROOT, text=True).strip()
    dirty = subprocess.run(["git", "diff", "--quiet", "HEAD"], cwd=ROOT).returncode != 0
    go_version = subprocess.check_output(["go", "env", "GOVERSION"], cwd=ROOT, text=True).strip()
    args.output.mkdir(parents=True, exist_ok=True)
    checksums = []
    for target in dict.fromkeys(args.target or TARGETS):
        goos, goarch = target.split("/")
        with tempfile.TemporaryDirectory(prefix="questlock-package-") as temp:
            binary = Path(temp) / "questlock"
            env = dict(os.environ, CGO_ENABLED="0", GOOS=goos, GOARCH=goarch,
                       GOAMD64="v1", GOARM64="v8.0", GOFLAGS="", GOWORK="off", GOEXPERIMENT="")
            subprocess.run([
                "go", "build", "-mod=readonly", "-trimpath", "-buildvcs=false",
                "-ldflags", "-s -w -X main.version=" + version,
                "-o", str(binary), "./cmd/questlock",
            ], cwd=ROOT, env=env, check=True)
            output = args.output / f"questlock_{version}_{goos}_{goarch}.tar.gz"
            metadata = {
                "version": version, "commit": commit, "source_dirty": dirty,
                "go_version": go_version, "os": goos, "arch": goarch,
                "cgo_enabled": False,
            }
            archive(output, binary.read_bytes(), documents, metadata)
            digest = hashlib.sha256(output.read_bytes()).hexdigest()
            checksums.append(f"{digest}  {output.name}\n")
            print(output.name, flush=True)
            plugin_output = args.output / f"questlock-plugin_{version}_{goos}_{goarch}.zip"
            plugin_archive(plugin_output, binary.read_bytes(), plugin_files, metadata)
            digest = hashlib.sha256(plugin_output.read_bytes()).hexdigest()
            checksums.append(f"{digest}  {plugin_output.name}\n")
            print(plugin_output.name, flush=True)
    (args.output / "checksums.txt").write_text("".join(checksums))


if __name__ == "__main__":
    main()
