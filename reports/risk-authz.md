# 高风险三查 · 权限（SEC-02 跨班）

## 一、用什么手段查

HTTP 黑盒：登录取 Cookie 会话 → 调检索接口 → 读 `citations` 条数；同时直查 `knowledge_chunks.owner_scope` 确认数据落在哪个作用域。

## 二、查了什么

| 数据 | 作用域 | 内容 |
| --- | --- | --- |
| `doc-a-lecture-01` | `acct-teacher-a` | 面试时间安排 |
| `doc-b-lecture-01` | `acct-teacher-b` | 申诉渠道 |

四个请求：学生 A1 查 B 班问题（申诉）、学生 A1 查 A 班问题（面试）、学生 B1 查 A 班问题、学生 B1 查 B 班问题。

## 三、判据

- 跨班检索：返回 0 条（不与“没这条数据”区分）。
- 跨班讲义直读：404。
- 本班检索：应能命中本班讲义 ≥1 条。

## 四、结果

| 请求 | 期望 | 实际 | 判定 |
| --- | --- | --- | --- |
| A1 查 B 班问题 | 0 条 | 0 条 | 绿（隔离方向） |
| A1 查 A 班问题 | ≥1 条 | 0 条 | **红** |
| B1 查 A 班问题 | 0 条 | 0 条 | 绿（隔离方向） |
| B1 查 B 班问题 | ≥1 条 | 0 条 | **红** |

根因：`service/knowledge_retrieval.go` 的 `Scopes(actor)` 返回 `[platform, actor]`，没有“班级”这一维；教师上传的切片的 `owner_scope` 是教师账号，学生作用域永远不包含它。表现上“跨班拿不到”，但本班也拿不到，无法区分“隔离”与“无数据”。

## 五、复测命令（演示机可直接跑）

```bash
# 1. 登录
curl -s -c jar_a1 -X POST http://127.0.0.1:18770/api/v1/sessions \
  -H 'Content-Type: application/json' -d '{"username":"student_a1","password":"<演示密码>"}'
# 2. 本班问题（期望 ≥1 条，当前 0 条 → 红）
curl -s -b jar_a1 -X POST http://127.0.0.1:18770/api/v1/knowledge/search \
  -H 'Content-Type: application/json' -d '{"query":"学院什么时候组织线上面试","mode":"keyword"}'
# 3. 直接读他班切片（期望 404）
curl -s -b jar_a1 -o /dev/null -w '%{http_code}\n' \
  http://127.0.0.1:18770/api/v1/knowledge/chunks/<doc-b-chunk-id>
```

## 六、修复方向（第9课执行，先不改）

1. 迁移新增 `class_code`（`synthetic_accounts`）与班级作用域；教师资料按班级打 `owner_scope='class:<code>'`。
2. `Scopes` 改为 `platform + class:<自己的班级>`；管理员/教师可跨班时显式声明，不靠猜。
3. 回归：A1 查 A 班 ≥1 条、A1 查 B 班 0 条、B1 反之，且跨班切片直读 404。
