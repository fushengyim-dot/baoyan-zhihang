import contextlib
import io
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tarfile
import unittest
from types import SimpleNamespace
from unittest import mock
from urllib.parse import urlparse

import verify_release


ROOT = Path(__file__).resolve().parents[1]


def revision(ref):
    return subprocess.check_output(
        ["git", "rev-parse", "--verify", ref + "^{commit}"],
        cwd=ROOT,
        text=True,
    ).strip()


class FakeResponse:
    status = 200

    def __init__(self, body):
        self.body = body

    def __enter__(self):
        return self

    def __exit__(self, *_args):
        return False

    def read(self):
        return self.body


class ReleaseVerifierTests(unittest.TestCase):
    def setUp(self):
        self.report_path = None

    def tearDown(self):
        if self.report_path:
            verification_root = (ROOT / ".verification").resolve()
            report = self.report_path.resolve()
            self.assertTrue(report.is_relative_to(verification_root))
            shutil.rmtree(report.parent, ignore_errors=True)

    def execute(self, previous, current, run_side_effect=None, response_versions=None):
        stdout = io.StringIO()
        token_values = iter(("dirabc", "project", "redact-me-pass", "redact-me-root"))
        real_run = run_side_effect or (lambda *_args, **_kwargs: SimpleNamespace(returncode=0, stdout="ok", stderr=""))
        health_index = 0
        refs = {ref: revision(ref) for ref in {previous, current} if ref is not None}
        archives = {sha: subprocess.check_output(["git", "archive", sha], cwd=ROOT) for sha in refs.values()}
        versions = response_versions or [refs[previous][:12], refs[current][:12], refs[previous][:12]]

        def git_output(command, cwd=None, text=False):
            if command[1] == "archive":
                return archives[command[2]]
            ref = command[-1].removesuffix("^{commit}")
            value = refs[ref] + "\n"
            return value if text else value.encode()

        def open_url(url, timeout):
            nonlocal health_index
            self.assertEqual(timeout, 5)
            if urlparse(url).path == "/health":
                version = versions[min(health_index, len(versions) - 1)]
                health_index += 1
                body = {"code": "OK", "data": {"version": version, "dependencies": {"mysql": "up", "qdrant": "up"}}}
                return FakeResponse(json.dumps(body).encode())
            return FakeResponse(b"<html><script src='/assets/app.js'></script></html>")

        args = ["verify_release.py", "--ref", current, "--port", "18772"]
        if previous is not None:
            args.extend(("--previous", previous))
        with contextlib.redirect_stdout(stdout), mock.patch.object(sys, "argv", args), \
                mock.patch.object(verify_release.secrets, "token_hex", side_effect=lambda _n: next(token_values)), \
                mock.patch.object(verify_release.subprocess, "run", side_effect=real_run) as run, \
                mock.patch.object(verify_release.subprocess, "check_output", side_effect=git_output), \
                mock.patch.object(tarfile.TarFile, "extractall"), \
                mock.patch.object(verify_release.urllib.request, "urlopen", side_effect=open_url):
            try:
                verify_release.main()
                raised = None
            except Exception as error:  # The CLI is expected to propagate failure to its caller.
                raised = error
        marker = "Verification report: "
        report_line = next(line for line in stdout.getvalue().splitlines() if line.startswith(marker))
        self.report_path = Path(report_line[len(marker):])
        report = json.loads(self.report_path.read_text(encoding="utf-8"))
        return report, raised, run.call_args_list, stdout.getvalue()

    def test_rollback_runs_previous_current_previous_and_stops_each_project(self):
        previous, current = "HEAD~1", "HEAD"
        report, raised, calls, _output = self.execute(previous, current)

        self.assertIsNone(raised)
        self.assertTrue(report["passed"])
        self.assertEqual([run["commit"] for run in report["runs"]], [revision(previous), revision(current), revision(previous)])
        self.assertTrue(all(run["passed"] and run["stopped"] for run in report["runs"]))
        self.assertTrue(all("elapsed_seconds" in run and run["elapsed_seconds"] >= 0 for run in report["runs"]))
        self.assertEqual(["up" if "up" in call.args[0] else "down" for call in calls], ["up", "down"] * 3)

    def test_same_resolved_revision_is_rejected_before_compose(self):
        report, raised, calls, _output = self.execute("HEAD", "HEAD")

        self.assertIsInstance(raised, ValueError)
        self.assertIn("distinct commits", report["error"])
        self.assertFalse(report["passed"])
        self.assertEqual(report["runs"], [])
        self.assertEqual(calls, [])

    def test_failed_health_check_still_stops_the_isolated_project(self):
        previous, current = "HEAD~1", "HEAD"
        report, raised, calls, _output = self.execute(previous, current, response_versions=["wrong-version"])

        self.assertIsInstance(raised, RuntimeError)
        self.assertFalse(report["passed"])
        self.assertIn("version or dependency check failed", report["error"])
        self.assertEqual(len(report["runs"]), 1)
        self.assertFalse(report["runs"][0]["passed"])
        self.assertTrue(report["runs"][0]["stopped"])
        self.assertEqual(["up" if "up" in call.args[0] else "down" for call in calls], ["up", "down"])

    def test_compose_failure_is_cleaned_and_generated_passwords_are_redacted(self):
        previous, current = "HEAD~1", "HEAD"

        def fail_start(*_args, **kwargs):
            if "up" in _args[0]:
                return SimpleNamespace(returncode=1, stdout="redact-me-pass", stderr="redact-me-root")
            return SimpleNamespace(returncode=0, stdout="stopped", stderr="")

        report, raised, calls, _output = self.execute(previous, current, run_side_effect=fail_start)

        self.assertIsInstance(raised, RuntimeError)
        self.assertIn("Compose startup failed", report["error"])
        self.assertTrue(report["runs"][0]["stopped"])
        self.assertEqual(["up" if "up" in call.args[0] else "down" for call in calls], ["up", "down"])
        evidence = self.report_path.read_text(encoding="utf-8") + "\n" + (self.report_path.parent / "0-compose.log").read_text(encoding="utf-8")
        self.assertNotIn("redact-me-pass", evidence)
        self.assertNotIn("redact-me-root", evidence)


if __name__ == "__main__":
    unittest.main()
