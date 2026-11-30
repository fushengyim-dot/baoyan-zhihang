#!/usr/bin/env python3
"""流程门禁（观察版）：核对未归档 OpenSpec change 的四件套、勾选状态与评审记录引用。

observe 模式只输出报告、退出 0；strict 模式有缺项退出 1。转必需时再由 CI 把对应作业加入必过名单。
"""

from __future__ import annotations

import argparse
import re
import sys
from dataclasses import dataclass
from pathlib import Path

REQUIRED_FILES = ("proposal.md", "tasks.md", "verify.md")
UNCHECKED = re.compile(r"^- \[ \] (.+?)\s*$", re.MULTILINE)
REPORT_REF = re.compile(r"reports/[A-Za-z0-9_-]+\.md")


@dataclass(frozen=True)
class Issue:
    change: str
    kind: str
    message: str


def _change_dirs(root: Path) -> list[Path]:
    changes = root / "openspec" / "changes"
    if not changes.is_dir():
        return []
    return sorted(
        directory
        for directory in changes.iterdir()
        if directory.is_dir() and directory.name != "archive"
    )


def check_change(change_dir: Path, root: Path) -> list[Issue]:
    name = change_dir.name
    issues: list[Issue] = []

    for required in REQUIRED_FILES:
        if not (change_dir / required).is_file():
            issues.append(Issue(name, "missing_file", f"缺少文件 {required}"))

    specs_dir = change_dir / "specs"
    if not specs_dir.is_dir() or not any(specs_dir.rglob("spec.md")):
        issues.append(Issue(name, "missing_file", "缺少 specs/<能力>/spec.md"))

    tasks = change_dir / "tasks.md"
    if tasks.is_file():
        text = tasks.read_text(encoding="utf-8")
        for item in UNCHECKED.findall(text):
            issues.append(Issue(name, "unchecked_task", f"未勾选项：{item}"))

    referenced: set[str] = set()
    for document in (change_dir / "proposal.md", tasks, change_dir / "verify.md"):
        if document.is_file():
            referenced.update(REPORT_REF.findall(document.read_text(encoding="utf-8")))
    for spec in specs_dir.rglob("spec.md") if specs_dir.is_dir() else []:
        referenced.update(REPORT_REF.findall(spec.read_text(encoding="utf-8")))
    for report in referenced:
        if not (root / report).is_file():
            issues.append(Issue(name, "dangling_reference", f"引用不存在的 {report}"))

    return issues


def list_issues(root: Path) -> list[Issue]:
    issues: list[Issue] = []
    for change_dir in _change_dirs(root):
        issues.extend(check_change(change_dir, root))
    return issues


def main(argv: list[str]) -> int:
    parser = argparse.ArgumentParser(description="OpenSpec 流程门禁检查")
    parser.add_argument("--root", default=str(Path(__file__).resolve().parent.parent))
    parser.add_argument("--mode", choices=("observe", "strict"), default="observe")
    args = parser.parse_args(argv)

    issues = list_issues(Path(args.root))
    for issue in issues:
        print(f"[{issue.kind}] {issue.change}: {issue.message}")
    if not issues:
        print("flow check: 未发现流程缺项")
        return 0
    if args.mode == "strict":
        return 1
    print(f"flow check: observe 模式，{len(issues)} 条记录不阻塞合并")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1:]))
