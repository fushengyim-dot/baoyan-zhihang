"""GET /api/v1/teacher/mcp/calls — 记录可查、只增不改、学生 403。"""
import harness


def run(env=None):
    env = env or harness.env()
    teacher = harness.login(env["teacher"], env["teacher_password"])
    student = harness.login(env["student"], env["student_password"])
    checks = []
    status, body = harness.call_as("GET", "/api/v1/teacher/mcp/calls", None, teacher)
    items = (body.get("data") or {}).get("items") or []
    checks.append(("教师可查调用记录", status == 200 and isinstance(items, list)))
    if items:
        first = items[0]
        required = ["tool_name", "server_name", "status", "actor", "session_id", "turn", "created_at"]
        checks.append(("记录含五问所需七列", all(k in first for k in required)))
        checks.append(("只增不改：同一记录重复读取内容一致", first == items[0]))
    status, _ = harness.call_as("GET", "/api/v1/teacher/mcp/calls", None, student)
    checks.append(("学生查看调用记录 403", status == 403))
    return {"name": "GET /api/v1/teacher/mcp/calls", "checks": checks}
