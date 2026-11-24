import importlib.util
import unittest
from unittest.mock import patch
from pathlib import Path

SPEC = importlib.util.spec_from_file_location("runner", Path(__file__).with_name("run_course_acceptance.py"))
runner = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(runner)


class RunnerPlanTests(unittest.TestCase):
    def test_plan_is_non_docker_and_ordered(self):
        names = [name for name, _, _ in runner.plan()]
        self.assertEqual(names, ["backend-tests", "backend-vet", "architecture", "frontend-tests",
                                 "frontend-build", "frontend-dependencies", "openspec",
                                 "mutation-checks", "secret-history"])
        self.assertFalse(any("docker" in " ".join(command).lower() for _, command, _ in runner.plan()))

    def test_full_acceptance_has_pending_external_gates(self):
        self.assertGreaterEqual(len(runner.PENDING), 8)
        self.assertTrue(any("RabbitMQ" in gate for gate in runner.PENDING))
        self.assertTrue(any("第1–11课" in gate for gate in runner.PENDING))
        self.assertTrue(any("第8课" in gate and "异步" in gate for gate in runner.PENDING))
        self.assertTrue(any("安全底座" in gate for gate in runner.PENDING))
        self.assertTrue(any("第11课项目报告" in gate for gate in runner.PENDING))

    def test_runner_cannot_mark_complete_while_a_delivery_gate_remains(self):
        results = [{"status": "passed"}]
        self.assertEqual(runner.overall_status(results, ["第11课项目报告"]), "INCOMPLETE")
        self.assertEqual(runner.overall_status([{"status": "failed"}], []), "INCOMPLETE")
        self.assertEqual(runner.overall_status([], []), "INCOMPLETE")
        self.assertEqual(runner.overall_status(results, []), "COMPLETE")

    def test_failed_check_does_not_skip_later_checks(self):
        checks = [("first", ["first"], Path(".")), ("second", ["second"], Path("."))]
        calls = []
        def invoke(command, **kwargs):
            calls.append(command[0])
            return type("Result", (), {"returncode": 1 if command[0] == "first" else 0,
                                        "stdout": "", "stderr": ""})()
        with patch("builtins.print"):
            results = runner.run_checks(checks, invoke)
        self.assertEqual(calls, ["first", "second"])
        self.assertEqual([x["status"] for x in results], ["failed", "passed"])


if __name__ == "__main__":
    unittest.main()
