# 任务

## 1. 规约
- [x] 1.1 写 proposal 与 3 条 Requirement（分段可回退、报告只给区间、模拟复刻官方约束）
- [x] 1.2 `npx @fission-ai/openspec@1.15.0 validate --all --strict` 通过

## 2. 红灯
- [x] 2.1 后端：第 4 个志愿保存期望 409，当前实测 201
- [x] 2.2 后端：锁定期内修改期望 409，当前实测 200
- [x] 2.3 前端：定位页期望六段目录与"保存本段"，当前实测单表单
- [ ] 2.4 红灯原文存 `reports/red-06.md`

## 3. 实现
- [x] 3.1 定位页六段问卷 + 分段保存 + 段完成标记
- [x] 3.2 定位报告三档区间 + 依据，删除绝对话术
- [x] 3.3 志愿模拟 3 个上限、提交锁定 48 小时、只读倒计时
- [x] 3.4 首屏演练声明
- [x] 3.5 转绿

## 4. 收口
- [ ] 4.1 `make check` 九项全绿
- [ ] 4.2 三查 + `reports/review-06.md`
- [ ] 4.3 报告第 2/3 节补 C 批证据

## 5. 归档
- [ ] 5.1 change 入 archive
- [ ] 5.2 Requirement 并入 `openspec/specs/positioning-and-simulation/spec.md`
