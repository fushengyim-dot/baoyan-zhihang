# 第 2 步：红灯记录（A 批 角色边界与导航重排）

时间：2026-11-29 22:29
手段：先写测试、后写实现。命令与输出原文照录。

## 1. 后端：学生调用资料检索接口

```
go test ./internal/handler/ -run 'TestKnowledgeSearchRejectsStudentActor|TestKnowledgeSearchAllowsTeacherActor|TestKnowledgeSearchRejectsAnonymous' -v

=== RUN   TestKnowledgeSearchRejectsStudentActor
    role_boundary_test.go:24: 学生调用资料检索应被拒绝，实际状态码 200，响应
    {"code":"OK","message":"OK","data":{"mode":"keyword","citations":null},...}
--- FAIL: TestKnowledgeSearchRejectsStudentActor (0.00s)
=== RUN   TestKnowledgeSearchAllowsTeacherActor
--- PASS: TestKnowledgeSearchAllowsTeacherActor (0.00s)
=== RUN   TestKnowledgeSearchRejectsAnonymous
--- PASS: TestKnowledgeSearchRejectsAnonymous (0.00s)
FAIL	group-platform/internal/handler	0.041s
```

判据：学生应得 403 + `FORBIDDEN`；实际 200，说明 `/api/v1/knowledge/search` 只校验“已登录”，不校验角色。
附带结论：教师分支与未登录分支本来就是对的，缺口只在角色这一层。

## 2. 前端：学生导航里是否有教师入口

```
npx vitest run tests/student-nav-role-boundary.test.mjs

× 学生导航角色边界（A 批）> 学生端不得出现资料检索与解题助手入口
AssertionError: expected '<nav ...>信息检索 ... 资料检索 ... 解题助手 ...</nav>'
              not to contain '资料检索'
Test Files  1 failed (1)
      Tests  1 failed | 1 passed (2)
```

判据：学生导航应只有三个入口；实际渲染出「资料检索」「解题助手」，与截图一致。

## 3. 这盏红灯值什么

- 它是“界面隐藏不等于权限收口”的直接证据：页面没做隔离，接口也没做，两头都漏。
- 修复面很小（一个中间件分支 + 一份导航数组），正好是第 6 节复盘里“小改动、大边界”的例子。
- 红→绿的两次运行都要留档，写报告第 2 节和第 5 节时直接引用。

## 4. 转绿记录（同日 22:36）

```
go test ./internal/handler/
ok  group-platform/internal/handler  2.449s

npm test        （frontend，node --test）
# tests 56  # pass 56  # fail 0

make check
RESULT=PASSED
```

真实进程验证（不是只跑单测）：

```
curl 登录 demo01 → 200
curl 学生身份 POST /api/v1/knowledge/search → 403 {"code":"FORBIDDEN"}
```

## 5. 改旧测试的说明（必须写进报告）

`internal/handler/knowledge_test.go` 原先用 `student-token` 调检索并期望 200 —— 它把“学生可检索”写进了测试。规约变了，测试必须跟着变：令牌统一改为 `teacher-token`，并新增学生 403 用例。**这是“规约先于代码”的直接证据：行为变了，旧断言随之失效，而不是改代码去迁就旧测试。**
