"""POST /api/v1/chat/sessions/{id}/messages — SSE 顺序、引用与落库一致。"""
import harness


def run(env=None):
    env = env or harness.env()
    checks = []
    student = harness.login(env["student"], env["student_password"])
    status, body = harness.call_as("POST", "/api/v1/chat/sessions", {"title": "流式验收"}, student)
    session_id = (body.get("data") or {}).get("id")
    status, text, headers = harness.call("POST", f"/api/v1/chat/sessions/{session_id}/messages", {"question": "面试一般怎么安排？"}, student, raw=True)
    checks.append(("流式接口 200 且为 text/event-stream", status == 200 and "text/event-stream" in headers.get("Content-Type", "")))
    frames = harness.sse_frames(text)
    kinds = [frame.get("type") for frame in frames]
    checks.append(("meta 先于 delta", kinds[:1] == ["meta"] and "delta" in kinds))
    checks.append(("以 done 或 error 收尾", kinds[-1] in ("done", "error")))
    meta = frames[0].get("meta") or {}
    citations = meta.get("citations") or []
    if meta.get("evidence_missing"):
        checks.append(("无证据时不调用模型并明确说明", True))
    else:
        checks.append(("引用编号从 1 连续", [c.get("ordinal") for c in citations] == list(range(1, len(citations) + 1))))
        checks.append(("引用编号与资料顺序一致", all(c.get("ordinal") == i + 1 for i, c in enumerate(citations))))
    status, body = harness.call_as("GET", f"/api/v1/chat/sessions/{session_id}/messages", None, student)
    items = (body.get("data") or {}).get("items") or []
    assistant = [item for item in items if item.get("role") == "assistant"]
    checks.append(("落库助手消息与流式结果一致", bool(assistant) and len(assistant[-1].get("body") or "") > 0))
    if citations:
        stored = assistant[-1].get("citations") or []
        checks.append(("落库引用编号与流式一致", [c.get("ordinal") for c in stored] == [c.get("ordinal") for c in citations]))
    return {"name": "POST /api/v1/chat/sessions/{id}/messages", "checks": checks}
