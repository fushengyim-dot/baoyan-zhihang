# 2026-11-30-b-catalog-drilldown

## Why

院校库现在是一层平铺：一所院校一个卡片，学院只是字符串数组，招生信息挂在院校下且没有"来源核验日期"这一层。学生无法回答"这所院校今年开了哪些学院、每个学院的通知从哪来、什么时候核验过"。第 0 步范围里这条列为必做（改版三处之二），也是第 2 节"AI 写了什么"里唯一还没落地的能力。

## What Changes

- 院校库改为三级：院校 → 本年度开放学院 → 学院招生信息条目。
- 每条招生信息必须带 `source_url`（官方来源）、`source_date`（页面发布日期）、`verified_at`（我们核验的日期）；缺任一项，服务端直接过滤，不进学生端。
- 报名已截止的条目仍然可读：`status=closed` 时列表与详情照常返回，不返回 404。
- 真实院校数据来自外部来源表 `official_sources.csv`（6 行、3 所院校、5 个学院），本轮以它做种子，字段一一对应。

## Impact

- 规约：`openspec/specs/institution-catalog-drilldown/spec.md`（新增）
- 代码：`backend/internal/handler/http.go`（新增两条只读路由）、`backend/internal/service/public_institutions.go`、`backend/internal/repository/public_information.go`（学院与条目模型加来源字段）、`backend/internal/adapter/synthetic_public_information.go`（种子换成真实院校）
- 前端：`frontend/src/PublicInformation.mjs` 的院校库页签改为三级列表
- 不涉及鉴权变更；均为只读接口
