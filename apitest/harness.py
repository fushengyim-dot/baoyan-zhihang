"""Shared helpers for the lesson-5..10 API suite.

Contract: every case module exposes `run(env) -> dict` with keys
{"name", "checks": [(label, ok, detail)], "wrote": ...}.
"""
import json, os, urllib.error, urllib.request


class ApiError(Exception):
    pass


def env():
    return {
        "base": os.environ.get("API_BASE", "http://127.0.0.1:18770").rstrip("/"),
        "student": os.environ.get("STUDENT_USERNAME", ""),
        "student_password": os.environ.get("STUDENT_PASSWORD", ""),
        "teacher": os.environ.get("TEACHER_USERNAME", ""),
        "teacher_password": os.environ.get("TEACHER_PASSWORD", ""),
    }


def call(method, path, body=None, token=None, raw=False, base=None):
    url = (base or env()["base"]) + path
    data = json.dumps(body).encode() if body is not None else None
    request = urllib.request.Request(url, data=data, method=method)
    if body is not None:
        request.add_header("Content-Type", "application/json")
    if token:
        request.add_header("Authorization", "Bearer " + token)
    try:
        with urllib.request.urlopen(request, timeout=60) as response:
            payload = response.read()
            if raw:
                return response.status, payload.decode("utf-8"), dict(response.headers)
            return response.status, json.loads(payload or b"{}"), dict(response.headers)
    except urllib.error.HTTPError as error:
        payload = error.read()
        if raw:
            return error.code, payload.decode("utf-8"), dict(error.headers)
        try:
            return error.code, json.loads(payload or b"{}"), dict(error.headers)
        except json.JSONDecodeError:
            raise ApiError(f"{method} {path} returned non-JSON body")


def login(username, password):
    if not username or not password:
        raise ApiError("缺少测试账号环境变量（STUDENT_USERNAME/STUDENT_PASSWORD 等）")
    status, body, headers = call("POST", "/api/v1/sessions", {"username": username, "password": password})
    if status != 200 or body.get("code") != "OK":
        raise ApiError(f"登录失败 status={status} code={body.get('code')}")
    data = body.get("data") or {}
    token = data.get("token") or ""
    if token:
        return token
    # Cookie mode: keep the session cookie for follow-up calls.
    cookie = headers.get("Set-Cookie", "").split(";")[0]
    if cookie:
        return "cookie:" + cookie
    raise ApiError("登录响应既没有令牌也没有会话 Cookie")


def auth_headers(token):
    return {"Authorization": "Bearer " + token} if token and not token.startswith("cookie:") else {}


def call_raw_as(method, path, body, token):
    """像 call(raw=True) 一样拿到原始文本，但支持 Cookie 会话（无 Bearer 令牌的部署）。"""
    if token and token.startswith("cookie:"):
        cookie = token[len("cookie:"):]
        request = urllib.request.Request((env()["base"]) + path, data=json.dumps(body).encode() if body is not None else None, method=method)
        request.add_header("Cookie", cookie)
        request.add_header("Content-Type", "application/json")
        try:
            with urllib.request.urlopen(request, timeout=60) as response:
                return response.status, response.read().decode("utf-8"), dict(response.headers)
        except urllib.error.HTTPError as error:
            return error.code, error.read().decode("utf-8"), dict(error.headers)
    return call(method, path, body, token, raw=True)


def call_as(method, path, body, token):
    if token and token.startswith("cookie:"):
        cookie = token[len("cookie:"):]
        request = urllib.request.Request((env()["base"]) + path, data=json.dumps(body).encode() if body is not None else None, method=method)
        request.add_header("Cookie", cookie)
        if body is not None:
            request.add_header("Content-Type", "application/json")
        try:
            with urllib.request.urlopen(request, timeout=60) as response:
                return response.status, json.loads(response.read() or b"{}")
        except urllib.error.HTTPError as error:
            return error.code, json.loads(error.read() or b"{}")
    return call(method, path, body, token)[:2]


def sse_frames(text):
    frames = []
    for block in text.strip().split("\n\n"):
        for line in block.splitlines():
            if line.startswith("data:"):
                frames.append(json.loads(line[5:].strip()))
    return frames
