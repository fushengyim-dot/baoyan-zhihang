"""POST /api/v1/chat/sessions — 新建会话并按账号隔离。"""
import harness


def run(env=None):
    env = env or harness.env()
    checks = []
    student = harness.login(env["student"], env["student_password"])
    status, body = harness.call_as("POST", "/api/v1/chat/sessions", {"title": "第5课验收会话"}, student)
    session = body.get("data") or {}
    checks.append(("新建会话 201", status == 201 and session.get("id")))
    checks.append(("会话标题回显一致", session.get("title") == "第5课验收会话"))
    status, body = harness.call_as("GET", "/api/v1/chat/sessions", None, student)
    checks.append(("会话出现在本人列表", any(item.get("id") == session.get("id") for item in (body.get("data") or {}).get("items", []))))
    status, _ = harness.call_as("GET", f"/api/v1/chat/sessions/{session.get('id')}", None, harness.login(env["teacher"], env["teacher_password"]))
    checks.append(("教师读学生会话 403", status == 403))
    return {"name": "POST /api/v1/chat/sessions", "checks": checks, "session_id": session.get("id")}
