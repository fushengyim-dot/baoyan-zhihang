#!/usr/bin/env python3
"""Run every apitest case and write a self-contained HTML report.

The report is generated on demand and never committed; only the cases live in git.
"""
import datetime, html, importlib.util, os, sys
from pathlib import Path

ROOT = Path(__file__).resolve().parent
sys.path.insert(0, str(ROOT))
import harness  # noqa: E402


def load(path):
    spec = importlib.util.spec_from_file_location("case_" + path.stem + str(abs(hash(path))), path)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def main():
    cases = sorted(p for p in (ROOT / "cases").rglob("*.py") if p.name != "__init__.py")
    if not cases:
        print("no cases found")
        return 2
    env = harness.env()
    results = []
    for path in cases:
        label = str(path.relative_to(ROOT / "cases"))
        try:
            module = load(path)
            outcome = module.run(env)
            checks = outcome.get("checks") or []
            results.append({"case": label, "name": outcome.get("name", label), "checks": checks,
                            "ok": all(ok for _, ok, *_ in checks) and bool(checks)})
        except Exception as error:  # a broken case must fail the run, not abort it
            results.append({"case": label, "name": label, "checks": [(f"执行异常: {error}", False)], "ok": False})
    total = sum(len(item["checks"]) for item in results)
    failed = sum(1 for item in results for check in item["checks"] if not check[1])
    report = ROOT / f"report-{datetime.datetime.now():%Y%m%d-%H%M%S}.html"
    rows = []
    for item in results:
        rows.append(f'<h2>{html.escape(item["name"])} <span class="{"ok" if item["ok"] else "bad"}">{"PASS" if item["ok"] else "FAIL"}</span></h2>')
        rows.append("<table><tr><th>检查</th><th>结果</th><th>细节</th></tr>")
        for check in item["checks"]:
            label, ok, *detail = check
            rows.append(f'<tr><td>{html.escape(str(label))}</td><td class="{"ok" if ok else "bad"}">{"通过" if ok else "失败"}</td><td>{html.escape(str(detail[0]) if detail else "")}</td></tr>')
        rows.append("</table>")
    report.write_text(f"""<!doctype html><html lang="zh-CN"><head><meta charset="utf-8"><title>API 接口测试报告</title>
<style>body{{font-family:system-ui,sans-serif;margin:2rem;max-width:64rem}}table{{border-collapse:collapse;width:100%;margin-bottom:1.5rem}}
td,th{{border:1px solid #ddd;padding:.4rem .6rem;text-align:left}}th{{background:#f5f7fa}}.ok{{color:#1a7f37}}.bad{{color:#b42318}}</style></head>
<body><h1>API 接口测试报告</h1><p>生成时间：{datetime.datetime.now():%Y-%m-%d %H:%M:%S} · 目标：{html.escape(env["base"])}</p>
<p>用例 {len(results)} 个 · 断言 {total} 条 · 失败 {failed} 条</p>{''.join(rows)}</body></html>""", encoding="utf-8")
    print(f"cases={len(results)} checks={total} failed={failed}")
    print(f"report: {report}")
    return 0 if failed == 0 else 1


if __name__ == "__main__":
    sys.exit(main())
