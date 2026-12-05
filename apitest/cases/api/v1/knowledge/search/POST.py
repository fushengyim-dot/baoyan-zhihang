"""POST /api/v1/knowledge/search — 教师身份三模式与引用编号；学生调用必须 403。

A 批权限收紧后该接口只对教师开放（学生走检索页面与助手的检索链路），
所以这里用教师令牌跑主路径，另外单独断言学生令牌被拒。
"""
import harness


def run(env=None):
    env = env or harness.env()
    token = harness.login(env["teacher"], env["teacher_password"])
    student = harness.login(env["student"], env["student_password"])
    checks = []
    status, body = harness.call_as("POST", "/api/v1/knowledge/search", {"query": "面试安排", "mode": "keyword"}, student)
    checks.append(("学生调用返回 403", status == 403, "status=%s" % status))
    for mode in ("keyword", "hybrid", "vector"):
        status, body = harness.call_as("POST", "/api/v1/knowledge/search", {"query": "面试安排", "mode": mode, "top_k": 4}, token)
        code = body.get("code")
        if mode == "keyword":
            checks.append(("keyword 模式返回 200", status == 200 and code == "OK", "status=%s code=%s" % (status, code)))
        else:
            # 混合与向量模式依赖 embedding 服务：能力存在即可，依赖缺失时必须给明确错误码而不是 500。
            degraded = status == 503 and code == "DEPENDENCY_UNAVAILABLE"
            disabled = status == 403 and code == "VECTOR_DISABLED"
            checks.append((f"{mode} 模式返回 200，或在依赖不可用时明确报错", (status == 200 and code == "OK") or degraded or disabled,
                           "status=%s code=%s" % (status, code)))
            if status != 200:
                continue
        citations = (body.get("data") or {}).get("citations") or []
        ordinals = [item.get("ordinal") for item in citations]
        checks.append((f"{mode} 引用编号从 1 连续", ordinals == list(range(1, len(citations) + 1))))
    status, body = harness.call_as("POST", "/api/v1/knowledge/search", {"query": "", "mode": "keyword"}, token)
    checks.append(("空查询返回 400", status == 400))
    status, body = harness.call_as("POST", "/api/v1/knowledge/search", {"query": "' OR '1'='1", "mode": "keyword"}, token)
    checks.append(("SQL 注入样式检索词不报 500", status in (200, 400)))
    return {"name": "POST /api/v1/knowledge/search", "checks": checks}
