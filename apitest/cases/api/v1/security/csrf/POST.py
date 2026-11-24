"""CSRF 反例：带会话 Cookie 的跨站写请求必须 403，同源写请求放行。"""
import json, urllib.error, urllib.request
import harness


def post_with_origin(path, body, cookie, origin, base):
    request = urllib.request.Request(base + path, data=json.dumps(body).encode(), method="POST")
    request.add_header("Content-Type", "application/json")
    if cookie:
        request.add_header("Cookie", cookie)
    if origin:
        request.add_header("Origin", origin)
    try:
        with urllib.request.urlopen(request, timeout=30) as response:
            return response.status
    except urllib.error.HTTPError as error:
        return error.code


def run(env=None):
    env = env or harness.env()
    checks = []
    session = harness.login(env["student"], env["student_password"])
    cookie = session[len("cookie:"):] if session.startswith("cookie:") else ""
    if not cookie:
        return {"name": "CSRF 反例", "checks": [("需要 Cookie 会话模式", False, "当前为 Bearer 模式")]}
    status = post_with_origin("/api/v1/chat/sessions", {"title": "csrf-cross"}, cookie, "https://evil.example", env["base"])
    checks.append(("跨站 Origin 写请求被拒 403", status == 403, "status=%s" % status))
    status = post_with_origin("/api/v1/chat/sessions", {"title": "csrf-same"}, cookie, env["base"], env["base"])
    checks.append(("同源写请求放行", status == 201, "status=%s" % status))
    status = post_with_origin("/api/v1/chat/sessions", {"title": "csrf-none"}, cookie, "", env["base"])
    checks.append(("无 Origin 的普通客户端仍可用（非浏览器场景）", status == 201, "status=%s" % status))
    return {"name": "CSRF 反例", "checks": checks}
