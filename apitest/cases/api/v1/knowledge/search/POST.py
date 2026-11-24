"""POST /api/v1/knowledge/search — 三种模式与引用编号顺序。"""
import harness


def run(env=None):
    env = env or harness.env()
    token = harness.login(env["student"], env["student_password"])
    checks = []
    for mode in ("keyword", "hybrid", "vector"):
        status, body = harness.call_as("POST", "/api/v1/knowledge/search", {"query": "面试安排", "mode": mode, "top_k": 4}, token)
        if mode == "vector" and status == 403:
            checks.append((f"{mode} 模式在未启用时返回 403 VECTOR_DISABLED", body.get("code") == "VECTOR_DISABLED"))
            continue
        checks.append((f"{mode} 模式返回 200", status == 200 and body.get("code") == "OK"))
        citations = (body.get("data") or {}).get("citations") or []
        ordinals = [item.get("ordinal") for item in citations]
        checks.append((f"{mode} 引用编号从 1 连续", ordinals == list(range(1, len(citations) + 1))))
    status, body = harness.call_as("POST", "/api/v1/knowledge/search", {"query": "", "mode": "keyword"}, token)
    checks.append(("空查询返回 400", status == 400))
    status, body = harness.call_as("POST", "/api/v1/knowledge/search", {"query": "' OR '1'='1", "mode": "keyword"}, token)
    checks.append(("SQL 注入样式检索词不报 500", status in (200, 400)))
    return {"name": "POST /api/v1/knowledge/search", "checks": checks}
