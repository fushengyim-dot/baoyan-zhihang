# 账号登录会话轮换候选记录

- 代码候选提交：`541e9c40718afdacd2570367bf19bd9a681617e4`
- 对应规约：`openspec/changes/2026-11-09-local-account-auth/specs/local-account-auth/spec.md`
- 范围：登录会话旧token与新token原子替换；handler成功/失败测试；隔离MySQL回滚测试。

## 已运行检查

- `git diff --check` — 通过。
- 提交钩子秘密边界检查 — 通过。

## 尚未完成

- 本机没有Go可执行文件，handler和适配器测试未本机运行；等待PR精确head的GitHub `Verify`。
- MySQL集成测试需要明确的隔离数据库变量；当前本机Docker Linux引擎未运行，未执行真实事务回滚。
- 真实浏览器登录、全部账号流程和第1–10课整体验收仍未完成。
