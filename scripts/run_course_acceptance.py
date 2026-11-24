"""Run all available local course checks; never equate them with full acceptance."""
from __future__ import annotations

import json
import os
import shutil
import subprocess
import sys
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
GO = os.environ.get("GO", "go")
PENDING = [
    "教师第1–11课原始任务、评分与汇报要求已取得并逐项映射",
    "学生与教师功能底座在当前交付版本完成端到端验收",
    "第8课教师异步处理按原始课程测量指标与阈值验收",
    "当前交付版本真实隔离MySQL、RabbitMQ、独立消费者与OCR链路验收",
    "当前交付版本教师浏览器流程、窄屏与键盘操作验收",
    "当前交付版本镜像漏洞扫描、冷启动与安全底座验收",
    "第10课干净环境启动、回退、观测、性能及用户反馈验收",
    "第11课项目报告按教师汇报要求完成并核对证据",
    "选定交付版本的可复现启动与回退记录齐全",
]


def plan():
    py = sys.executable
    npm = shutil.which("npm.cmd" if os.name == "nt" else "npm") or "npm"
    openspec = shutil.which("openspec.cmd" if os.name == "nt" else "openspec") or "openspec"
    def windows_cli(executable: str, args: list[str]) -> list[str]:
        command = [executable, *args]
        if os.name == "nt" and executable.lower().endswith((".cmd", ".bat")):
            return [os.environ.get("COMSPEC", "cmd.exe"), "/d", "/c", "call", *command]
        return command
    return [
        ("backend-tests", [GO, "test", "./..."], ROOT / "backend"),
        ("backend-vet", [GO, "vet", "./..."], ROOT / "backend"),
        ("architecture", [py, "scripts/check_architecture.py"], ROOT),
        ("frontend-tests", windows_cli(npm, ["--prefix", "frontend", "test"]), ROOT),
        ("frontend-build", windows_cli(npm, ["--prefix", "frontend", "run", "build"]), ROOT),
        ("frontend-dependencies", windows_cli(npm, ["--prefix", "frontend", "audit", "--audit-level=high", "--registry=https://registry.npmjs.org"]), ROOT),
        ("openspec", windows_cli(openspec, ["validate", "--all", "--strict", "--no-interactive"]), ROOT),
        ("mutation-checks", [py, "scripts/check_mutations.py"], ROOT),
        ("secret-history", [py, "scripts/check_secrets.py", "--history"], ROOT),
    ]


def run_checks(checks, invoke=subprocess.run):
    results = []
    for name, command, cwd in checks:
        started = time.monotonic()
        try:
            proc = invoke(command, cwd=cwd, text=True, capture_output=True, timeout=600)
            status, output, code = ("passed" if proc.returncode == 0 else "failed",
                                    (proc.stdout + proc.stderr)[-12000:], proc.returncode)
        except (OSError, subprocess.TimeoutExpired) as exc:
            status, output, code = "failed", str(exc), -1
        results.append({"name": name, "status": status, "exit_code": code,
                        "duration_seconds": round(time.monotonic() - started, 2),
                        "command": command, "output_tail": output})
        print(f"[{status.upper()}] {name} ({results[-1]['duration_seconds']}s)")
        if output.strip():
            print(output)
    return results


def overall_status(results, pending):
    return "COMPLETE" if results and not pending and all(item["status"] == "passed" for item in results) else "INCOMPLETE"


def run() -> int:
    results = run_checks(plan())
    overall = overall_status(results, PENDING)
    receipt = {"created_unix": int(time.time()), "scope": "local-non-docker",
               "checks": results, "pending_acceptance": PENDING, "overall": overall}
    target = ROOT / ".verification" / "course-acceptance-last.json"
    target.parent.mkdir(parents=True, exist_ok=True)
    target.write_text(json.dumps(receipt, ensure_ascii=False, indent=2), encoding="utf-8")
    print(f"Receipt: {target}")
    print("OVERALL: " + overall)
    return 0 if overall == "COMPLETE" else 1


if __name__ == "__main__":
    raise SystemExit(run())
