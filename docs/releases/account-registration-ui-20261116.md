# 学生注册页面行为复验

- 日期：2026-11-16；工作基线为私有分支 `codex/course-foundations-followup` 当前提交 `0c2657ab628481dcbe7b863ae9ad83d176dafbcf`。
- 规约：`local-account-auth` 新增场景要求学生注册动作只发送注册请求，不提交登录表单。
- 检查：新增页面回归测试确认注册控件为非提交按钮，点击后只调用 `POST /api/v1/accounts`，不调用登录接口。
- 验证：`npm test`（23项通过）、`npm run build`、`npm audit --offline`（0项漏洞）、`node --check frontend/src/N3Demo.mjs`、`openspec validate 2026-11-09-local-account-auth --strict --no-interactive`、`git diff --check` 均通过。
- 范围：测试使用内存响应替身；本记录不代表真实浏览器、MySQL或教师课程1—10完整验收通过。
