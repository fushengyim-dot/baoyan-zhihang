# 任务清单

## 1. 先写规约，不碰代码
- [x] 1.1 写 proposal.md（为什么改、改什么、影响面）
- [x] 1.2 写 `specs/institution-catalog-drilldown/spec.md`（3 条 Requirement / 6 个场景）
- [x] 1.3 `openspec validate --strict` 通过
- [x] 1.4 任务与验收口径写进 `verify.md`

## 2. 先写测试，跑到红
- [x] 2.1 写 `backend/internal/handler/catalog_drilldown_test.go`：断言 `GET /api/v1/public-institutions/{id}/colleges` 返回 200 且含 `source_url`/`verified_at`
- [x] 2.2 实测为红：路由不存在，落到院校详情分支后 404
- [x] 2.3 红灯原文存入 `reports/red-03.md`

## 3. 改实现
- [x] 3.1 仓储模型加学院对象与条目的 `source_url`/`source_date`/`verified_at`/`status`
- [x] 3.2 服务层实现三级过滤：缺来源字段丢弃、非 https 拒绝、`closed` 保留
- [x] 3.3 `http.go` 挂两条只读路由，写 404/405 分支
- [x] 3.4 种子换真实院校（北大计算机、上交计算机、北交计算机、上交人工智能、北大国际法、北大燕京学堂）
- [x] 3.5 前端院校库页签改三级列表，截止条目显示"本年度报名已截止"
- [x] 3.6 转绿：`go test ./internal/handler/ -run Catalog` 通过

## 4. 收口
- [ ] 4.1 `make check` 九项全绿
- [ ] 4.2 三查：接口入口（路径与 404）、业务逻辑（三级归属）、错误处理（缺字段与拒绝原因）
- [ ] 4.3 写 `reports/review-05.md`

## 5. 归档
- [ ] 5.1 change 移入 `openspec/changes/archive/`
- [ ] 5.2 Requirement 并入 `openspec/specs/institution-catalog-drilldown/spec.md` 基线
