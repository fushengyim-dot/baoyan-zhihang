# 验收口径

| 判据 | 手段 | 通过条件 |
| --- | --- | --- |
| 四件套核对 | `python3 scripts/check_flow.py --mode strict` 对缺件 fixture | 缺件被列出且退出 1 |
| 齐全情形 | 同上对合格 fixture | 无错误，退出 0 |
| 未勾选列出 | 解析 tasks.md | 逐条列出 `- [ ]` 条目 |
| 悬空引用 | 引用不存在的 reports 文件 | 标注悬空 |
| 观察不阻塞 | CI `flow` job 跑 observe | 作业通过，不在必过名单 |
| 门禁 | `make check` + CI `gate`/`verify` | 全绿，PR 双绿后合并 |
