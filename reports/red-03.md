# B 批红灯记录（院校库三级下钻）

- 时间：2026-11-30
- 命令：`cd backend && go test ./internal/handler/ -run TestInstitutionCollegeDrilldown`
- 用例：`backend/internal/handler/catalog_drilldown_test.go`

## 实测输出（原文）

```
--- FAIL: TestInstitutionCollegeDrilldown (0.00s)
    catalog_drilldown_test.go:28: college list: 404 {"code":"NOT_FOUND","message":"资源不存在","data":null,"request_id":"d2350168195030bb9bd33042e5eb0350"}
FAIL
FAIL	group-platform/internal/handler	0.024s
FAIL
```

## 这条红说明了什么

`GET /api/v1/public-institutions/{id}/colleges` 现在根本不存在：路径落到"院校详情"分支，把 `{id}/colleges` 整体当成院校编号去查，查不到就 404。所以红的原因是**能力没实现**，不是断言写错、也不是环境问题——这正是第 2 步要的红。

期望（写在 spec 里，不写在这里）：三级都 200，学院项含 `name`/`year`/`entries`，条目项含 `title`/`source_url`/`source_date`/`verified_at`/`status`，未知学院 404。

## 下一步

按 tasks.md 第 3 步改实现，直到这条用例转绿；转绿后 `reports/review-05.md` 记录三查结论。
