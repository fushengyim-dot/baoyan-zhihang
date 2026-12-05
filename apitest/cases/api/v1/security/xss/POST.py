"""XSS 反例：模型与用户文本按纯文本传输，响应中不得出现可执行的 script 标签包裹。"""
import harness


def run(env=None):
    env = env or harness.env()
    checks = []
    teacher = harness.login(env["teacher"], env["teacher_password"])
    student = harness.login(env["student"], env["student_password"])
    payload = "<script>alert(1)</script>"
    status, body = harness.call_as("POST", "/api/v1/knowledge/search", {"query": payload, "mode": "keyword"}, teacher)
    checks.append(("脚本串按普通问句处理", status in (200, 400), "status=%s" % status))
    checks.append(("响应是 JSON 而非 HTML", isinstance(body, dict), type(body).__name__))
    status, session = harness.call_as("POST", "/api/v1/chat/sessions", {"title": payload}, student)
    if status == 201:
        title = (session.get("data") or {}).get("title") or ""
        checks.append(("会话标题原样保存，不做 HTML 解析", title == payload, title))
    else:
        checks.append(("会话接口可用", False, "status=%s" % status))
    return {"name": "XSS 反例", "checks": checks}
