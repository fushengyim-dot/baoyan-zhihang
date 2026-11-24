"""POST /api/v1/teacher/mcp/servers — 登记、连接、发现、断开，学生越权 403。

依赖：后端 MCP_AUTH_TOKEN 与 MCP_BASE（默认 http://127.0.0.1:8090）指向可用的 campus-tools。
"""
import os, time
import harness


def run(env=None):
    env = env or harness.env()
    checks = []
    teacher = harness.login(env["teacher"], env["teacher_password"])
    student = harness.login(env["student"], env["student_password"])
    name = "campus-tools-e2e-%d" % int(time.time() % 100000)
    status, body = harness.call_as("POST", "/api/v1/teacher/mcp/servers",
                                   {"name": name, "base_url": os.environ.get("MCP_BASE", "http://127.0.0.1:8090")}, teacher)
    if status != 201:
        return {"name": "POST /api/v1/teacher/mcp/servers",
                "checks": [("登记工具服务 201", False, "status=%s body=%s" % (status, body))]}
    data_raw = body.get("data") or {}
    server_id = data_raw.get("id")
    checks.append(("登记工具服务 201", bool(server_id)))
    checks.append(("响应不回显密文令牌", "token_cipher" not in str(data_raw).lower()))
    status, body = harness.call_as("POST", "/api/v1/teacher/mcp/servers/%s/connect" % server_id, None, teacher)
    data = body.get("data") or {}
    checks.append(("连接成功且标记 connected", status == 200 and data.get("connected") is True))
    tools = data.get("tools") or []
    checks.append(("发现 2 个工具且写全说明与输入结构", len(tools) == 2 and all(t.get("description") and t.get("input_schema") for t in tools)))
    status, body = harness.call_as("POST", "/api/v1/teacher/assistant/skills",
                                   {"name": "带工具技能", "body": "先讲思路", "tools": ["formula_hint@missing-server"]}, teacher)
    checks.append(("引用未连接服务器被拒 400", status == 400))
    status, body = harness.call_as("POST", "/api/v1/teacher/assistant/skills",
                                   {"name": "带工具技能", "body": "先讲思路", "tools": ["formula_hint@" + name]}, teacher)
    checks.append(("引用已连接工具可保存 201", status == 201))
    status, _ = harness.call_as("GET", "/api/v1/teacher/mcp/servers", None, student)
    checks.append(("学生查看工具服务 403", status == 403))
    status, body = harness.call_as("POST", "/api/v1/teacher/mcp/servers/%s/disconnect" % server_id, None, teacher)
    checks.append(("断开成功", status == 200 and (body.get("data") or {}).get("connected") is False))
    status, _ = harness.call_as("POST", "/api/v1/teacher/assistant/skills",
                                {"name": "断开后技能", "body": "x", "tools": ["formula_hint@" + name]}, teacher)
    checks.append(("断开后引用被拒 400", status == 400))
    return {"name": "POST /api/v1/teacher/mcp/servers", "checks": checks}
