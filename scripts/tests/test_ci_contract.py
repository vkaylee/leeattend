"""Run with: leedevkit exec apiserver -- python3 -I /workspace/scripts/tests/test_ci_contract.py."""
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

import yaml

ROOT = Path(__file__).resolve().parents[2]


class CIContract(unittest.TestCase):
    def test_workflows_use_pinned_runner_and_shared_gates(self):
        for filename in ("go-gates.yml", "manual-tests.yml"):
            source = (ROOT / ".github/workflows" / filename).read_text()
            self.assertNotIn("./leedevkit", source)
            self.assertNotIn("./apiserver/Dockerfile", source)
            workflow = yaml.safe_load(source)
            steps = workflow["jobs"]["go-gates" if filename == "go-gates.yml" else "test"]["steps"]
            self.assertTrue(any(s.get("uses") == "./.github/actions/setup-leedevkit" for s in steps))
            self.assertTrue(any("leedevkit test" in s.get("run", "") or 'args=(test "$TEST_TARGET"' in s.get("run", "") for s in steps))
            self.assertTrue(any(s.get("uses") == "actions/upload-artifact@v4" and s.get("if") == "always()" for s in steps))

    def test_release_verification_blocks_publication(self):
        workflow = yaml.safe_load((ROOT / ".github/workflows/release.yml").read_text())
        jobs = workflow["jobs"]
        self.assertEqual(set(jobs), {"test", "build-push-backend", "deploy-frontend"})
        gate = jobs["test"]
        self.assertEqual(gate["permissions"], {"contents": "read"})
        self.assertNotIn("environment", gate)
        steps = gate["steps"]
        self.assertTrue(any(s.get("uses") == "./.github/actions/setup-leedevkit" for s in steps))
        commands = "\n".join(s.get("run", "") for s in steps)
        self.assertIn("./scripts/_compose-validate.sh", commands)
        self.assertIn("leedevkit test all --json --quiet", commands)
        self.assertNotIn("./leedevkit", commands)
        self.assertNotIn("test infra", commands)
        self.assertTrue(any(s.get("uses") == "actions/upload-artifact@v4" and s.get("if") == "always()" for s in steps))
        for step in steps:
            self.assertNotIn("secrets.", str(step))
            if step.get("uses") == "docker/build-push-action@v5":
                self.assertFalse(step["with"].get("push", False))
                self.assertTrue(step["with"].get("load"))
                self.assertNotEqual(step["with"].get("file"), "./apiserver/Dockerfile")
        for name in ("build-push-backend", "deploy-frontend"):
            self.assertEqual(jobs[name]["needs"], "test")
            self.assertEqual(jobs[name]["environment"], "${{ github.event.inputs.environment }}")
            self.assertNotIn("if", jobs[name])

    def test_run_steps_have_valid_shell_syntax(self):
        files = [ROOT / ".github/workflows" / name for name in ("go-gates.yml", "manual-tests.yml", "release.yml")]
        files.append(ROOT / ".github/actions/setup-leedevkit/action.yml")
        for file in files:
            config = yaml.safe_load(file.read_text())
            groups = config["jobs"].values() if "jobs" in config else [config["runs"]]
            for group in groups:
                for step in group["steps"]:
                    if "run" in step:
                        result = subprocess.run(["bash", "-n"], input=step["run"], text=True, capture_output=True, check=False)
                        self.assertEqual(result.returncode, 0, f"{file}: {result.stderr}")

    def test_installer_rejects_corrupt_archive_before_activation(self):
        action = yaml.safe_load((ROOT / ".github/actions/setup-leedevkit/action.yml").read_text())
        script = action["runs"]["steps"][0]["run"]
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            curl = root / "curl"
            curl.write_text('#!/bin/bash\nwhile (($#)); do if [[ "$1" == --output ]]; then printf corrupt > "$2"; exit 0; fi; shift; done\nexit 2\n')
            curl.chmod(0o700)
            output = root / "github-path"
            output.touch()
            result = subprocess.run(["bash", "-euo", "pipefail", "-c", script],
                                    env={**os.environ, "PATH": f"{root}:{os.environ['PATH']}",
                                         "RUNNER_TEMP": str(root), "GITHUB_PATH": str(output)},
                                    text=True, capture_output=True, check=False)
            self.assertNotEqual(result.returncode, 0)
            self.assertIn("FAILED", result.stdout)
            self.assertEqual(output.read_text(), "")

    def test_release_runner_preserves_failure(self):
        workflow = yaml.safe_load((ROOT / ".github/workflows/release.yml").read_text())
        script = next(s["run"] for s in workflow["jobs"]["test"]["steps"] if s.get("name") == "Run full verification")
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            cli = root / "leedevkit"
            cli.write_text('#!/bin/bash\nprintf "%s\\n" "$*" > "$CALLS"\nprintf "fixture report\\n"\nexit 17\n')
            cli.chmod(0o700)
            result = subprocess.run(["bash", "-euo", "pipefail", "-c", script], cwd=root,
                                    env={**os.environ, "PATH": f"{root}:{os.environ['PATH']}", "CALLS": str(root / "calls")},
                                    capture_output=True, text=True, check=False)
            self.assertEqual(result.returncode, 17)
            self.assertEqual((root / "calls").read_text().strip(), "test all --json --quiet")
            self.assertEqual((root / ".test_logs/release-report.json").read_text(), "fixture report\n")

    def test_manual_runner_preserves_failure_and_integration_selection(self):
        workflow = yaml.safe_load((ROOT / ".github/workflows/manual-tests.yml").read_text())
        script = next(s["run"] for s in workflow["jobs"]["test"]["steps"] if s.get("name") == "Run selected gates")
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            cli = root / "leedevkit"
            cli.write_text('#!/bin/bash\nprintf "%s\\n" "$*" > "$CALLS"\nprintf "fixture report\\n"\nexit 17\n')
            cli.chmod(0o700)
            env = {**os.environ, "PATH": f"{root}:{os.environ['PATH']}", "CALLS": str(root / "calls"),
                   "TEST_TARGET": "api", "INTEGRATION_ONLY": "true", "TEST_TIMEOUT": "5"}
            result = subprocess.run(["bash", "-euo", "pipefail", "-c", script], cwd=root, env=env,
                                    capture_output=True, text=True, check=False)
            self.assertEqual(result.returncode, 17)
            self.assertEqual((root / "calls").read_text().strip(), "test api --json --quiet --e2e-only")
            self.assertEqual((root / ".test_logs/manual-report.json").read_text(), "fixture report\n")
            cli.write_text('#!/bin/bash\nexec sleep 10\n')
            env["TEST_TIMEOUT"] = "1"
            result = subprocess.run(["bash", "-euo", "pipefail", "-c", script], cwd=root, env=env,
                                    capture_output=True, text=True, check=False)
            self.assertEqual(result.returncode, 124)

    def validate(self, target="--all", pattern="", timeout="1800"):
        workflow = yaml.safe_load((ROOT / ".github/workflows/manual-tests.yml").read_text())
        step = next(s for s in workflow["jobs"]["test"]["steps"] if s.get("id") == "select")
        with tempfile.TemporaryDirectory() as directory:
            output = Path(directory) / "output"
            output.touch()
            result = subprocess.run(["bash", "-euo", "pipefail", "-c", step["run"]],
                                    env={**os.environ, "TEST_TARGET": target, "TEST_FILTER": pattern,
                                         "TEST_TIMEOUT": timeout, "GITHUB_OUTPUT": str(output)},
                                    capture_output=True, text=True, check=False)
            return result, output.read_text()

    def test_manual_inputs_are_mapped_or_rejected(self):
        for target, mapped in (("--all", "all"), ("--api", "api"), ("--web", "web"), ("--integration", "api")):
            with self.subTest(target=target):
                result, output = self.validate(target)
                self.assertEqual(result.returncode, 0, result.stderr)
                self.assertIn(f"target={mapped}\n", output)
                self.assertIn("timeout=1800\n", output)
                self.assertIn(f"integration={'true' if target == '--integration' else 'false'}\n", output)
        for boundary in ("1", "7200"):
            result, output = self.validate(timeout=boundary)
            self.assertEqual(result.returncode, 0)
            self.assertIn(f"timeout={boundary}\n", output)
        for target, pattern, timeout in (("--invalid", "", "1800"), ("--web", "auth", "1800"),
                                         ("--api", "auth", "1800"), ("--all", "", "0"),
                                         ("--all", "", "1; touch injected"), ("--all", "", "7201")):
            with self.subTest(target=target, pattern=pattern, timeout=timeout):
                result, output = self.validate(target, pattern, timeout)
                self.assertNotEqual(result.returncode, 0)
                self.assertEqual(output, "")


if __name__ == "__main__":
    unittest.main()
