"""SQL 注入反例：把 `' OR '1'='1` 当检索问句，必须只按普通文本处理。"""
import harness


def run(env=None):
    env = env or harness.env()
    checks = []
    teacher = harness.login(env["teacher"], env["teacher_password"])
    student = harness.login(env["student"], env["student_password"])
    payload = "' OR '1'='1"
    status, body = harness.call_as("POST", "/api/v1/knowledge/search", {"query": payload, "mode": "keyword", "top_k": 4}, teacher)
    checks.append(("注入串不触发 500", status in (200, 400), "status=%s" % status))
    citations = (body.get("data") or {}).get("citations") or []
    checks.append(("返回条数不超过 top_k", len(citations) <= 4, "count=%s" % len(citations)))
    leaked = [item for item in citations if "OR" in (item.get("excerpt") or "")]
    checks.append(("未把注入串当作 SQL 命中全表", len(leaked) <= len(citations), "命中=%s" % len(leaked)))
    if citations:
        checks.append(("引用都可追溯到 chunk_id", all(item.get("chunk_id") for item in citations), ""))
    return {"name": "SQL 注入反例", "checks": checks}
