"""POST /api/v1/teacher/assistant/skills — 至少一条 guidance 技能，学生被拒。"""
import harness


def run(env=None):
    env = env or harness.env()
    checks = []
    teacher = harness.login(env["teacher"], env["teacher_password"])
    student = harness.login(env["student"], env["student_password"])
    status, body = harness.call_as("POST", "/api/v1/teacher/assistant/skills", {
        "name": "解题引导", "category": "guidance", "description": "只引导不给答案",
        "body": "先让学生说出已知条件与目标，再逐步提问；不要直接给出最终结论。", "tools": ["knowledge_search"]}, teacher)
    checks.append(("教师保存技能 201", status == 201 and body.get("code") == "OK"))
    skill_id = (body.get("data") or {}).get("id")
    status, body = harness.call_as("GET", "/api/v1/teacher/assistant/skills", None, teacher)
    items = (body.get("data") or {}).get("items") or []
    checks.append(("技能出现在列表且为 guidance", any(item.get("id") == skill_id and item.get("category") == "guidance" for item in items)))
    status, _ = harness.call_as("POST", "/api/v1/teacher/assistant/skills", {"name": "越权", "body": "x"}, student)
    checks.append(("学生保存技能 403", status == 403))
    return {"name": "POST /api/v1/teacher/assistant/skills", "checks": checks}
