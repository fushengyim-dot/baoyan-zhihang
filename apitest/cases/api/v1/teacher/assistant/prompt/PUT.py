"""PUT /api/v1/teacher/assistant/prompt — 教师设置提示词，学生被拒，版本递增。"""
import harness


def run(env=None):
    env = env or harness.env()
    checks = []
    teacher = harness.login(env["teacher"], env["teacher_password"])
    student = harness.login(env["student"], env["student_password"])
    status, body = harness.call_as("PUT", "/api/v1/teacher/assistant/prompt", {"body": "只依据资料回答；先引导学生梳理条件，不直接给最终答案。"}, teacher)
    checks.append(("教师保存提示词 200", status == 200 and body.get("code") == "OK"))
    version_1 = (body.get("data") or {}).get("version")
    status, body = harness.call_as("GET", "/api/v1/teacher/assistant/prompt", None, teacher)
    checks.append(("回读提示词版本一致", status == 200 and (body.get("data") or {}).get("prompt", {}).get("version") == version_1))
    status, _ = harness.call_as("PUT", "/api/v1/teacher/assistant/prompt", {"body": "越权写入"}, student)
    checks.append(("学生写入提示词 403", status == 403))
    status, _ = harness.call_as("GET", "/api/v1/teacher/assistant/prompt", None, student)
    checks.append(("学生读取教师提示词 403", status == 403))
    return {"name": "PUT /api/v1/teacher/assistant/prompt", "checks": checks}
