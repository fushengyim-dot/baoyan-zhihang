from pathlib import Path
import shutil
import subprocess
import sys


ROOT = Path(__file__).resolve().parents[1]


def rejected(name, path, mutate, command, expected, cwd=None):
    target = ROOT / path
    original = target.read_bytes()
    try:
        before = original.decode()
        changed = mutate(before)
        if changed == before:
            raise RuntimeError(name + ": mutation did not apply")
        target.write_text(changed, encoding="utf-8")

        executable = command[0]
        if not Path(executable).is_absolute() and shutil.which(executable) is None:
            raise RuntimeError(name + ": required executable is unavailable: " + executable)

        result = subprocess.run(
            command,
            cwd=ROOT / cwd if cwd else ROOT,
            capture_output=True,
            text=True,
            timeout=120,
        )
        output = result.stdout + result.stderr
        if result.returncode == 0:
            raise RuntimeError(name + ": violation was not detected")
        if expected not in output:
            raise RuntimeError(name + ": expected rejection evidence was missing: " + output)
        print(name + ": correctly rejected")
        return True
    finally:
        target.write_bytes(original)


def run():
    python = sys.executable
    checks = [
        ("reverse dependency", "backend/internal/service/health.go",
         lambda source: source.replace(
             "import (", 'import (\n _ "group-platform/internal/handler"', 1),
         [python, "scripts/check_architecture.py"], "forbidden dependency /handler", None),
        ("inline style", "frontend/src/StatusPanel.mjs",
         lambda source: source.replace(
             "h('main',null", "h('main',{style:{margin:13}}"),
         [python, "scripts/check_architecture.py"], "inline style bypasses shared stylesheet", None),
        ("removed authorization", "backend/internal/handler/http.go",
         lambda source: source.replace("status = 401", "status = 200"),
         ["go", "test", "./internal/handler", "-run", "TestFailureRoutes", "-count=1"], "--- FAIL: TestFailureRoutes", "backend"),
        ("example reverse dependency", "backend/examples/records/service/records.go",
         lambda source: source.replace(
             "import (", 'import (\n _ "group-platform/examples/records/handler"', 1),
         [python, "scripts/check_architecture.py"], "forbidden dependency /handler", None),
        ("example removed identity", "backend/examples/records/handler/http.go",
         lambda source: source.replace(
             'if !ok || strings.TrimSpace(subject) == ""',
             'if (!ok || strings.TrimSpace(subject) == "") && false'),
         ["go", "test", "./examples/records/handler", "-run", "TestFailureUnauthorized", "-count=1"], "--- FAIL: TestFailureUnauthorized", "backend"),
        ("example removed ownership", "backend/examples/records/service/records.go",
         lambda source: source.replace("r.Subject != subject", "false"),
         ["go", "test", "./examples/records/handler", "-run", "TestFailureOwnership", "-count=1"], "--- FAIL: TestFailureOwnership", "backend"),
    ]

    failed = []
    for name, path, mutate, command, expected, cwd in checks:
        try:
            rejected(name, path, mutate, command, expected, cwd)
        except (OSError, RuntimeError, subprocess.TimeoutExpired) as exc:
            failed.append(name)
            print(name + ": not verified: " + str(exc))

    if failed:
        print("mutation verification incomplete: " + ", ".join(failed))
        return 1
    print("all mutation checks passed")
    return 0


if __name__ == "__main__":
    raise SystemExit(run())
