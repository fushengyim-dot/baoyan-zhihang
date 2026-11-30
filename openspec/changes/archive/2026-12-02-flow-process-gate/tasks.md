# 任务

## 1. 规约
- [x] 1.1 写 proposal 与 4 条 Requirement
- [x] 1.2 `openspec validate --all --strict` 通过

## 2. 红灯
- [x] 2.1 用构造的缺件 fixture 跑 strict，期望退出 1 并列出缺失文件
- [x] 2.2 红灯/探针记录存 `reports/red-07.md`

## 3. 实现
- [x] 3.1 `scripts/check_flow.py`：四件套、勾选状态、reports 悬空引用三项检查
- [x] 3.2 单测 `test_check_flow.py` 覆盖缺件、未勾选、悬空引用、齐全四种情形
- [x] 3.3 CI 增加非必需 `flow` job（observe 模式）

## 4. 收口
- [x] 4.1 `make check` 全绿
- [x] 4.2 三查 + `reports/review-07.md`
- [x] 4.3 报告补 flow 门禁证据

## 5. 归档
- [x] 5.1 change 入 archive
- [x] 5.2 Requirement 并入 `openspec/specs/process-gate/spec.md`
