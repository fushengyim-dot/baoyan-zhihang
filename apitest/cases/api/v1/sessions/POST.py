"""POST /api/v1/sessions — 登录取令牌，并校验令牌真的能访问受保护接口。"""
import harness


def run(env=None):
    env = env or harness.env()
    token = harness.login(env["student"], env["student_password"])
    status, body = harness.call_as("GET", "/api/v1/chat/sessions", None, token)
    checks = [
        ("登录返回 200/OK", bool(token)),
        ("令牌可访问受保护接口", status == 200 and body.get("code") == "OK"),
        ("未带令牌访问受保护接口返回 401", harness.call("GET", "/api/v1/chat/sessions")[0] == 401),
    ]
    return {"name": "POST /api/v1/sessions", "checks": checks, "token": token}
