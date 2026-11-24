# 账号注册接口合同候选记录

- 代码候选提交：`ef60510119620192b92fb6bd5112bb2a2bdeb070`
- 对应规约：`openspec/changes/2026-11-09-local-account-auth/specs/local-account-auth/spec.md`
- 范围：新增重复用户名响应一致性和拒绝客户端自选教师角色测试；没有生产代码、SQL或依赖变化。

## 已运行检查

- `git diff --check` — 通过。
- 提交钩子秘密边界检查 — 通过。

## 尚未完成

- 本机副本没有Go可执行文件，新增handler测试未本机运行；等待PR精确head的GitHub `Verify`。
- 测试桩不验证真实数据库唯一索引的并发竞争，也不验证完整浏览器注册。
- 这组用例不是第1–10课整体验收。
