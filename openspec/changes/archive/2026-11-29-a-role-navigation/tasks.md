# tasks（A 批：角色边界与导航重排）

## 1. 规约
- [x] 1.1 权限矩阵与三个 Scenario 冻结（见 specs/role-scoped-navigation/spec.md）

## 2. 先写测试（跑到红）
- [x] 2.1 学生 token 请求 `/api/v1/knowledge/search` → 期望 403 `FORBIDDEN`，**实测 200，已红**（见 `reports/red-02.md`）
- [x] 2.2 教师 token 请求同样接口 → 200（本来就对，防御性保留）
- [x] 2.3 未登录请求 → 401（本来就对，防御性保留）
- [x] 2.4 前端导航单测：学生角色节点只有 3 个，**实测渲染出「资料检索」「解题助手」，已红**

## 3. 实现
- [x] 3.1 后端在教师路由上加角色校验，统一错误码 `FORBIDDEN`
- [x] 3.2 前端导航按角色渲染，学生端移除「资料检索」「解题助手」「项目与导师」
- [x] 3.3 教师端把「资料检索」「解题助手」入口接上现有页面组件

## 4. 收口
- [x] 4.1 `make check` 全绿（本机九项 PASSED；CI run 46274766291 success）
- [x] 4.2 三查：接口入口（谁在调）、业务逻辑（角色判断分支）、错误处理（403 与 401 的区分）
- [x] 4.3 写 `reports/review-04.md`

## 5. 归档
- [x] 5.1 change 目录移入 `openspec/changes/archive/`
- [x] 5.2 Requirement 并入 `openspec/specs/role-scoped-navigation/spec.md` 基线
