# Why

学生端「推免演练系统」已经能完成填报、复试确认与待录取确认，但教师端看不到这套演练数据：

- 教师「学生情况」页仍读旧接口 `/api/v1/teacher/student-volunteer-plans`，只有旧的自由填报方案，没有资格、交费、通知、待录取等演练状态。
- 没有任何跨学生的汇总视图，教师无法回答「这一届演练到哪一步了、谁卡住了、谁已经接受待录取」。
- 教师四个页面各自写导航，入口不一致。

课程第 3 课要求角色访问控制与班级（学生）隔离，第 9 课要求「形成可查询的审计记录」。本 change 先补只读数据后台与演练详情，把教师端从「只有旧表单」推进到「能看到演练全貌」，审计查询留到下一 change。

# What Changes

- 新增只读教师总览接口 `GET /api/v1/teacher/volunteer-overview`：六项汇总计数 + 每生一行（账号、姓名、本科院校、资格、个人信息齐全、占用名额、待确认通知、当前阶段、最近更新时间）。
- 新增只读教师详情接口 `GET /api/v1/teacher/volunteer-overview/{student_id}`：单生完整演练文档（六步进度、当前志愿、历史记录、复试通知、待录取通知、最近 20 条消息）。
- 取数口径：每位学生只取 `student_volunteer_plans` 的最新版本；账号名从 `account_credentials` 左连取得，绝不返回密码或会话。
- 角色边界：仅教师可读；学生 403，匿名 401，未知学生 404，非法学生 ID 400，最多返回 50 人。
- 新增教师端页面 `/teacher-dashboard`：汇总卡、筛选框（账号/姓名/院校）、学生表、行内展开详情、只读声明。
- 抽出教师统一导航 `TeacherNav`（数据后台 / 学生情况 / 资料管理 / 院校与导师资料 / 助手配置），并在数据后台、学生情况、院校与导师资料三页接入。
- 抽出共享情境时间与状态词表（`scenarioTime.mjs`、`simulationLabels.mjs`），学生端演练页改为复用，避免教师端与学生端口径漂移。
- 修正生产接线：`AccountSessionStore` 未转发新的总览存储方法，导致真实环境返回 503；补转发方法并加接线回归测试。

# Impact

- Affected specs: `teacher-volunteer-overview`（新增能力）
- Affected code: `backend/internal/{repository,adapter,service,handler}`、`frontend/src/{TeacherDashboard,TeacherNav,scenarioTime,simulationLabels,TeacherVolunteerPlans,TeacherCatalog,main}`、`frontend/tests/teacher-dashboard.test.mjs`
- 不改数据库表结构；只读投影，无写入路径。
- 未覆盖：教师审计查询（第 9 课）、教师端复用到「学生情况」页替换旧方案接口。
