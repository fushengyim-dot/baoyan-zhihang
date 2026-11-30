# flow 流程门禁红灯与探针记录（2026-12-02）

## 红灯一：脚本不存在

实现 `scripts/check_flow.py` 之前先写单测 `scripts/test_check_flow.py`，运行：

```
python3 -m unittest test_check_flow.py
```

结果：`ModuleNotFoundError: No module named 'check_flow'`，1 个错误，用例未执行——先有检查意图，再有实现。

## 红灯二：缺件 fixture 在 strict 模式必须退出 1

构造临时目录 `openspec/changes/broken-change/`：只放 `tasks.md`（含一条 `- [ ]`）与 `verify.md`（引用不存在的 `reports/missing.md`），故意缺 `proposal.md`、`verify.md` 之外的四件套与 `specs/`。

`python3 scripts/check_flow.py --mode strict` 输出三类问题：

- `[missing_file] broken-change: 缺少文件 proposal.md`
- `[unchecked_task] broken-change: 未勾选项：…`
- `[dangling_reference] broken-change: 引用不存在的 reports/missing.md`

退出码 1；同样的 fixture 在 `--mode observe` 下退出码 0，只列报告不阻塞。

## 真实仓库基线扫描（观察模式，退出 0）

首次对本仓库全量扫描，得到历史遗留未归档 change 的流程记录若干条（缺 `verify.md`、未勾选项、早期大纲未收口）。观察版不把这些作为合并阻塞项，仅作为归档待办留底；新 change 必须四件套齐全。
