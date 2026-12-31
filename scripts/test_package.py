"""Release-boundary tests: no host metadata or accidental private inputs."""

import importlib.util
from pathlib import Path
import tarfile
import tempfile
import unittest
import json
import stat
import subprocess
import sys
import zipfile


spec = importlib.util.spec_from_file_location("package", Path(__file__).with_name("package.py"))
package = importlib.util.module_from_spec(spec)
spec.loader.exec_module(package)


class PackageTests(unittest.TestCase):
    def test_plugin_archive_is_reproducible_and_has_only_public_inputs(self):
        documents = {name: package.public_file(package.ROOT, name)
                     for name in (*package.PLUGIN_FILES, "LICENSE", "ATTRIBUTION.md", "THIRD_PARTY_NOTICES.md")}
        metadata = {"version": "0.11.0", "os": "linux", "arch": "arm64"}
        with tempfile.TemporaryDirectory() as temp:
            first, second = Path(temp) / "one.zip", Path(temp) / "two.zip"
            for output in (first, second):
                package.plugin_archive(output, b"public executable fixture", documents, metadata)
            self.assertEqual(first.read_bytes(), second.read_bytes())
            with zipfile.ZipFile(first) as bundle:
                expected = {*documents, "BUILDINFO.json"}
                for client in ("openai", "claude"):
                    expected.add(f"plugins/{client}/bin/questlock")
                    for name in ("LICENSE", "ATTRIBUTION.md", "THIRD_PARTY_NOTICES.md"):
                        expected.add(f"plugins/{client}/{name}")
                        self.assertEqual(bundle.read(f"plugins/{client}/{name}"), documents[name])
                    binary = bundle.getinfo(f"plugins/{client}/bin/questlock")
                    self.assertEqual(stat.S_IMODE(binary.external_attr >> 16), 0o755)
                    self.assertEqual(bundle.read(binary), b"public executable fixture")
                self.assertEqual(set(bundle.namelist()), expected)
                self.assertEqual(json.loads(bundle.read("BUILDINFO.json")), metadata)
                for entry in bundle.infolist():
                    self.assertEqual(entry.date_time, (1980, 1, 1, 0, 0, 0))
                    self.assertEqual(entry.extra, b"")
                    self.assertEqual(entry.comment, b"")
                    self.assertTrue(stat.S_ISREG(entry.external_attr >> 16))
                self.assertFalse(any("token" in n or "settings" in n for n in bundle.namelist()))

    def test_plugin_launcher_installer_and_brand_copies_match(self):
        for client in ("openai", "claude"):
            root = package.ROOT / "plugins" / client
            for source, target in (("scripts/plugin-run.sh", "scripts/run.sh"),
                                   ("scripts/install.sh", "scripts/install.sh"),
                                   ("assets/questlock-icon.svg", "assets/questlock-icon.svg"),
                                   ("examples/revisions/json-status.json", "examples/checked-json.json"),
                                   ("internal/agentsetup/assets/references/local-worker.json", "examples/local-extraction.json")):
                self.assertEqual((root / target).read_bytes(), (package.ROOT / source).read_bytes())
            for name in ("LICENSE", "ATTRIBUTION.md", "THIRD_PARTY_NOTICES.md"):
                self.assertEqual((root / name).read_bytes(), (package.ROOT / name).read_bytes())

    def test_inference_release_material_is_packaged_without_private_inputs(self):
        required = {
            "ACCESSIBILITY.md",
            "docs/benchmarks/reuse-efficiency/approved-forms-live.jsonl",
            "docs/benchmarks/reuse-efficiency/approved-forms-summary.json",
            "examples/approved-questions/main.go", "examples/approved-questions/cases.json",
            "examples/approved-questions/README.md",
            "docs/reuse-efficiency-validation-v0.16.0.md", "docs/benchmarks/reuse-efficiency/index.json",
            "docs/benchmarks/reuse-efficiency/verify.py",
            "docs/approved-questions.md", "examples/approved-questions/policy.json",
            "docs/diagrams/approved-questions.drawio", "docs/diagrams/approved-questions.svg",
            "examples/semantic/independent-round3-evaluation.json", "examples/semantic/unsupported-round3-evaluation.json",
            "examples/semantic/independent-round4-evaluation.json", "examples/semantic/unsupported-round4-evaluation.json",
            "docs/execution-validation-v0.10.0.md", "docs/execution-validation-v0.10.0.json",
            "docs/go-integration.md", "examples/execution/README.md",
            "examples/execution/main.go", "examples/execution/local-task.json",
            "examples/execution/sglang-task.json", "examples/execution/hosted-budget.example.json",
            "examples/execution/admission.json",
            "docs/local-agent-teams.md", "docs/diagrams/local-agent-teams.drawio",
            "docs/diagrams/local-agent-teams.svg", "examples/teams/README.md",
            "docs/local-team-validation-v0.9.0.md", "docs/local-team-validation-v0.9.0.json",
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
            "docs/inference-observability.md", "docs/delegation.md", "docs/measurements-v0.3.0.md",
            "assets/questlock-v0.3.0.svg",
            "assets/questlock-v0.4.0.svg",
            "assets/questlock-v0.5.0.svg", "docs/runtime-cache.md",
            "assets/questlock-v0.6.0.svg", "docs/checked-revisions.md",
            "docs/diagrams/checked-revisions.drawio", "docs/diagrams/checked-revisions.svg",
            "examples/revisions/README.md", "examples/revisions/bold-product.json",
            "examples/revisions/bold-mission.json", "examples/revisions/json-status.json",
            "examples/revisions/comparison.json",
            "docs/diagrams/runtime-layers.drawio", "docs/diagrams/runtime-layers.svg",
            "deploy/sglang/README.md", "deploy/sglang/dense.json", "deploy/sglang/hicache.json",
            "deploy/sglang/hisparse.json", "deploy/sglang/hisparse-prefill.json", "deploy/sglang/task.json",
            "examples/inference/openrouter-summary.json",
            "docs/diagrams/inference-runtime.drawio", "docs/diagrams/inference-runtime.svg",
            "evaluation/fixtures/quickstart.json",
            "docs/outcomes.md", "docs/diagrams/human-outcomes.drawio", "docs/diagrams/human-outcomes.svg",
            "examples/outcomes/README.md", "examples/outcomes/completed-run.json", "examples/outcomes/accept.json",
        }
        self.assertTrue(required.issubset(package.PUBLIC_FILES))
        self.assertIn("examples/paraphrase-reuse/report.go", package.PUBLIC_FILES)
        self.assertIn("examples/paraphrase-reuse/resource-policy.json", package.PUBLIC_FILES)
        self.assertEqual(len(package.PUBLIC_FILES), len(set(package.PUBLIC_FILES)))
        self.assertEqual(package.TARGETS, ("darwin/amd64", "darwin/arm64", "linux/amd64", "linux/arm64"))
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            for name in package.PUBLIC_FILES:
                path = root / name
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_bytes(("public fixture: " + name).encode())
            for name in ("scripts/langfuse/private.env", "scripts/langfuse/request.json",
                         "examples/reuse-qualification/journal.jsonl",
                         "docs/benchmarks/reuse-qualification/private.db",
                         "evaluation/fixtures/private-request.json", "evaluation/fixtures/nested/quickstart.json"):
                path = root / name
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text("private fixture never packaged")
            documents = {name: package.public_file(root, name) for name in package.PUBLIC_FILES}
            output = root / "release.tar.gz"
            package.archive(output, b"binary fixture", documents, {"version": "0.3.0"})
            with tarfile.open(output) as bundle:
                self.assertEqual(set(bundle.getnames()), {"questlock", "BUILDINFO.json", *package.PUBLIC_FILES})
                for name in required:
                    self.assertEqual(bundle.extractfile(name).read(), documents[name])

    def test_release_allowlist_preserves_third_party_notices_verbatim(self):
        self.assertIn("THIRD_PARTY_NOTICES.md", package.PUBLIC_FILES)
        notice = package.public_file(package.ROOT, "THIRD_PARTY_NOTICES.md")
        with tempfile.TemporaryDirectory() as temp:
            output = Path(temp) / "release.tar.gz"
            package.archive(output, b"binary fixture", {"THIRD_PARTY_NOTICES.md": notice}, {"version": "0.1.1"})
            with tarfile.open(output) as bundle:
                self.assertEqual(bundle.extractfile("THIRD_PARTY_NOTICES.md").read(), notice)

    def test_archived_examples_and_linked_evidence_are_complete(self):
        documents = {name: package.public_file(package.ROOT, name)
                     for name in package.PUBLIC_FILES}
        with tempfile.TemporaryDirectory() as temp:
            output, unpacked = Path(temp) / "release.tar.gz", Path(temp) / "unpacked"
            package.archive(output, b"binary fixture", documents, {"version": "0.19.0"})
            with tarfile.open(output) as bundle:
                names = set(bundle.getnames())
                self.assertIn("docs/capacity-routing.md", names)
                self.assertIn("docs/benchmarks/factorized-reuse/README.md", names)
                self.assertIn("examples/paraphrase-reuse/cases.json", names)
                # Shipping main.go alone can omit helpers required by an example.
                for directory in ("examples/capacity-dispatch", "examples/paraphrase-reuse",
                                  "examples/approved-questions"):
                    self.assertIn(f"{directory}/README.md", names)
                    for source in (package.ROOT / directory).iterdir():
                        if source.suffix == ".go" and not source.name.endswith("_test.go"):
                            name = f"{directory}/{source.name}"
                            self.assertIn(name, names)
                            self.assertEqual(bundle.extractfile(name).read(), source.read_bytes())
                # The audit links to tests and a nested Go package. Include the
                # embedded inputs, frozen plans and evidence for all six studies.
                example = "examples/reuse-qualification"
                evidence = "docs/benchmarks/reuse-qualification"
                expected = {str(p.relative_to(package.ROOT))
                            for p in (package.ROOT / example).rglob("*.go")}
                expected.add(f"{example}/review.html")
                expected.update(f"{example}/shadow/{name}" for name in (
                    "screens.md",
                    "clarify.md",
                    "condition.md",
                    "isolation.md",
                    "testdata/grove/entailment.csv",
                    "testdata/grove/isolation.csv",
                    "testdata/kite/entailment.csv",
                    "testdata/kite/isolation.csv",
                    "testdata/night/a.txt",
                    "testdata/night/b.txt",
                    "testdata/night/entailment.csv",
                    "testdata/night/isolation.csv",
                    "testdata/night/period.json",
                    "testdata/night/plan.md",
                    "testdata/night/resolved.txt",
                    "pair.md",
                    "testdata/grove/a.txt",
                    "testdata/grove/b.txt",
                    "testdata/grove/direct.csv",
                    "testdata/grove/pairs.csv",
                    "testdata/grove/period.json",
                    "testdata/grove/plan.md",
                    "testdata/grove/resolved.txt",
                    "testdata/kite/a.txt",
                    "testdata/kite/b.txt",
                    "testdata/kite/baseline.csv",
                    "testdata/kite/direct.csv",
                    "testdata/kite/pairs.csv",
                    "testdata/kite/period.json",
                    "testdata/kite/resolved.txt",
                    "testdata/trail/a.txt",
                    "testdata/trail/b.txt",
                    "testdata/trail/period.json",
                    "testdata/trail/resolved.txt",
                    "testdata/condition.csv",
                    "testdata/order.csv",
                    "testdata/loom/a.txt",
                    "testdata/loom/b.txt",
                    "testdata/loom/measure.jsonl",
                    "testdata/loom/period.json",
                    "testdata/loom/plan.md",
                    "testdata/loom/resolved.txt",
                    "risk.md",
                    "stages.md",
                    "testdata/book/a.txt",
                    "testdata/book/b.txt",
                    "testdata/book/measure.jsonl",
                    "testdata/book/period.json",
                    "testdata/book/plan.md",
                    "testdata/book/resolved.txt",
                    "testdata/field/a.txt",
                    "testdata/field/b.txt",
                    "testdata/field/measure.jsonl",
                    "testdata/field/period.json",
                    "testdata/field/resolved.txt",
                    "testdata/wave/a.txt",
                    "testdata/wave/b.txt",
                    "testdata/wave/judgments.txt",
                    "testdata/wave/measure.jsonl",
                    "testdata/wave/period.json",
                    "testdata/wave/resolved.txt",
                    "testdata/tide/a.txt",
                    "testdata/tide/b.txt",
                    "testdata/tide/grades.json",
                    "testdata/tide/judgments.txt",
                    "testdata/tide/measure.jsonl",
                    "testdata/tide/period.json",
                    "testdata/tide/resolved.txt",
                    "testdata/tide/trace.json",
                    "README.md", "protocol.md", "testdata/train.json", "testdata/calibrate.json",
                    "testdata/select.json", "testdata/audit.json", "testdata/labels.txt",
                    "testdata/review.txt", "testdata/resolved.txt", "testdata/novel.json",
                    "testdata/novel.txt", "testdata/hold.json", "testdata/hold.txt",
                    "testdata/final.json", "testdata/final.txt",
                    "contrast/plan.md", "contrast/encode.py", "testdata/proof.json",
                    "testdata/proof-first.txt", "testdata/proof-second.txt",
                    "testdata/proof-resolved.txt", "testdata/contrast-dev.jsonl",
                    "contrast/ridge.md", "testdata/ridge.json", "testdata/ridge-first.txt",
                    "testdata/ridge-second.txt", "testdata/ridge-resolved.txt",
                    "contrast/guard.md", "contrast/remaining.md", "testdata/guard.json", "testdata/guard-first.txt",
                    "testdata/guard-second.txt", "testdata/guard-resolved.txt"))
                expected.update(f"{evidence}/guard/{name}" for name in (
                    "remaining.json", "remaining-grades.json", "README.md", "trace.json", "grades.json", "encoder.jsonl"))
                expected.update(f"{evidence}/ridge/{name}" for name in (
                    "README.md", "trace.json", "grades.json", "encoder.jsonl"))
                expected.update(f"{evidence}/contrast/{name}" for name in (
                    "README.md", "trace.json", "grades.json", "encoder.jsonl"))
                expected.update(f"{example}/{name}" for name in (
                    "README.md", "plan.md", "continuation.md", "selector-plan.md",
                    "workload.json", "fresh.json", "body-plan.md", "body.json",
                    "intent-plan.md", "intent.json", "topics.json",
                    "layout-plan.md", "layout-topics.json", "layout.json", "layout-fresh.json",
                    "lookup-topics.json", "lookup.json",
                    "bound-plan.md", "bound-topics.json", "bound.json"))
                expected.update(f"{evidence}/shadow/{name}" for name in (
                    "README.md", "grades.json", "report.md", "trace.json"))
                expected.update(f"{evidence}/{name}" for name in (
                    "README.md", "continuation.patch", "first-stop.json", "observations.json",
                    "body.md", "body-first-stop.json", "body-observations.json",
                    "body-remaining.patch", "body-report.md", "intent-interrupted.json",
                    "layout.md", "layout-report.md", "layout-observations.json",
                    "bound.md", "bound-report.md", "bound-observations.json",
                    "report.md", "selector.md", "selector-observations.json", "selector-report.md"))
                self.assertEqual({name for name in names if name.startswith(
                    (example + "/", evidence + "/"))}, expected)
                expected.update(("docs/reuse-field-study.md", "semantic/field.go", "outcomes/field.go",
                                 "docs/reviewer-onboarding.md", "outcomes/intake.go",
                                 "docs/reuse-audit.md", "semantic/audit.go", "questions/topic.go", "examples/approved-replies/questions.md",
                                 "examples/approved-replies/invitation-topic.json",
                                 "examples/approved-replies/README.md", "examples/approved-replies/invitations.json",
                                 "examples/approved-replies/invitations-reviewed.json"))
                for name in expected:
                    self.assertEqual(bundle.extractfile(name).read(), (package.ROOT / name).read_bytes())
                # Exercise the published verifier from archived files only. It
                # follows index/derivation references and checks all twelve reports.
                for name in names:
                    if name.startswith("docs/benchmarks/factorized-reuse/"):
                        path = unpacked / name
                        path.parent.mkdir(parents=True, exist_ok=True)
                        path.write_bytes(bundle.extractfile(name).read())
            result = subprocess.run(
                [sys.executable, str(unpacked / "docs/benchmarks/factorized-reuse/verify.py")],
                cwd=unpacked, capture_output=True, text=True, timeout=30,
            )
            self.assertEqual(result.returncode, 0, result.stdout + result.stderr)

    def test_archive_has_only_explicit_inputs_and_normalized_ownership(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            (root / "private.token").write_text("local fixture never packaged")
            first, second = root / "first.tar.gz", root / "second.tar.gz"
            for output in (first, second):
                package.archive(output, b"binary fixture", {"LICENSE": b"license"}, {"version": "0.1.0"})
            self.assertEqual(first.read_bytes(), second.read_bytes())
            with tarfile.open(first) as bundle:
                self.assertEqual(bundle.getnames(), ["questlock", "LICENSE", "BUILDINFO.json"])
                for entry in bundle:
                    self.assertTrue(entry.isfile())
                    self.assertEqual((entry.uid, entry.gid, entry.mtime, entry.uname, entry.gname),
                                     (0, 0, 0, "", ""))
                self.assertEqual(bundle.getmember("questlock").mode, 0o755)
                self.assertEqual(bundle.extractfile("questlock").read(), b"binary fixture")

    def test_symlinked_public_inputs_cannot_copy_private_files(self):
        with tempfile.TemporaryDirectory() as temp:
            root = Path(temp)
            (root / "private.txt").write_text("private fixture")
            (root / "README.md").symlink_to("private.txt")
            with self.assertRaises(ValueError):
                package.public_file(root, "README.md")
            (root / "real-docs").mkdir()
            (root / "real-docs/installation.md").write_text("private fixture")
            (root / "docs").symlink_to("real-docs", target_is_directory=True)
            with self.assertRaises(ValueError):
                package.public_file(root, "docs/installation.md")


if __name__ == "__main__":
    unittest.main()
