# C 批红灯原文（2026-12-01）

用例：`backend/internal/handler/n3_test.go::TestVolunteerPlanEnforcesOfficialLimits`

命名：断言官方填报的两条硬约束——最多 3 个平行志愿、提交后 48 小时锁定。
```
--- FAIL: TestVolunteerPlanEnforcesOfficialLimits (0.00s)
    n3_test.go:440: fourth parallel choice accepted: status=201 body={"code":"CREATED","message":"CREATED","data":{"id":"ef48d39dc7aed435bc3ff7bf023c6d27","version":1},"request_id":"2c2adaf54a0918c43e3d46bee99ebe7d"}
FAIL
FAIL	group-platform/internal/handler	0.025s
FAIL
```

判读：第四条平行志愿被接受并返回 201 CREATED，说明当前实现的上限是 8（`VolunteerPlanInput.Validate`），也没有锁定语义。这正是规约要求与实现之间的缺口。
