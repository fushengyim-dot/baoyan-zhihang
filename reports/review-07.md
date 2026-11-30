# flow 流程门禁评审记录（2026-12-02）

| # | 手段 | 查了什么 | 判据 | 结果 |
| --- | --- | --- | --- | --- |
| 1 | `python3 -m unittest test_check_flow.py` | 四件套缺件、未勾选、悬空引用、齐全、归档不扫描五种情形 | 缺件 fixture 三类问题齐全；齐全 fixture 无问题；`archive/` 下不扫描 | 通过（3 用例 OK） |
| 2 | `python3 scripts/check_flow.py --mode strict`（缺件 fixture） | 严格模式退出码 | 有问题退出 1 | 通过 |
| 3 | `python3 scripts/check_flow.py --mode observe`（缺件 fixture） | 观察模式退出码 | 退出 0，输出警告行 | 通过 |
| 4 | 真实仓库全量 observe | 历史遗留 change 是否被误判为阻塞 | 观察退出 0；遗留记录留底归档待办 | 通过 |
| 5 | CI `flow` job 配置 | 是否为非必需作业、是否跑 observe | 作业不加入分支保护必过名单；脚本以 `--mode observe` 运行 | 通过 |
| 6 | `make check` 九项 | 既有清单未被破坏 | RESULT=PASSED | 通过 |

## 已知限制

- 脚本只解析 tasks.md 的 `- [ ]` / `- [x]` 标记，不判断条目对应阶段是否到期。
- 历史未归档 change（第 1–10 课遗留大纲）在观察期内持续出现在报告中；收口时按需归档，不转阻塞。
- 转必需前需要补：按 PR 改动路径只扫描本次涉及的 change，避免全仓库历史噪音。
