import unittest
from pathlib import Path
import tempfile

from check_flow import check_change, list_issues


def write(path: Path, text: str) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(text, encoding="utf-8")


class FlowGateTests(unittest.TestCase):
    def test_complete_change_has_no_issues(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            change = root / "openspec" / "changes" / "ok-change"
            write(change / "proposal.md", "# 提案\n")
            write(change / "tasks.md", "- [x] 1.1 已完成\n")
            write(change / "verify.md", "记录：reports/ok.md\n")
            write(change / "specs" / "capability" / "spec.md", "# spec\n")
            write(root / "reports" / "ok.md", "# 评审记录\n")
            issues = list_issues(root)
            self.assertEqual(issues, [])

    def test_incomplete_change_reports_missing_files_unchecked_and_dangling(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            change = root / "openspec" / "changes" / "broken-change"
            # 故意缺 proposal.md、verify.md、specs 目录
            write(change / "tasks.md", "- [ ] 2.1 未勾选\n")
            write(change / "verify.md", "引用：reports/missing.md\n")
            issues = list_issues(root)
            kinds = {(issue.change, issue.kind) for issue in issues}
            self.assertIn(("broken-change", "missing_file"), kinds)
            self.assertIn(("broken-change", "unchecked_task"), kinds)
            self.assertIn(("broken-change", "dangling_reference"), kinds)
            self.assertTrue(any("proposal.md" in issue.message for issue in issues))
            self.assertTrue(any("missing.md" in issue.message for issue in issues))

    def test_archive_is_not_scanned(self):
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            archived = root / "openspec" / "changes" / "archive" / "old-change"
            write(archived / "tasks.md", "- [ ] 归档后不扫描\n")
            issues = list_issues(root)
            self.assertEqual(issues, [])


if __name__ == "__main__":
    unittest.main()
