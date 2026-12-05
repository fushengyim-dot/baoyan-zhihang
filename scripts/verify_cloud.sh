#!/usr/bin/env bash
# 云端等价验收：不依赖 Docker，直接对本机常驻服务跑第10课的关键判据。
set -uo pipefail
BASE=${BASE_URL:-http://127.0.0.1:18770}
# 演示账号口令只从本机 .env 注入，脚本内不留明文。
PASSWORD=${DEMO_PASSWORD:-}
[ -n "$PASSWORD" ] || { echo "缺少 DEMO_PASSWORD（演示账号口令，从本机 .env 读取）" >&2; exit 2; }
pass=0; fail=0
ok(){ echo "PASS $1"; pass=$((pass+1)); }
bad(){ echo "FAIL $1"; fail=$((fail+1)); }

code=$(curl -s -o /tmp/h.json -w '%{http_code}' --noproxy '*' "$BASE/health")
grep -q '"mysql":"up"' /tmp/h.json && grep -q '"qdrant":"up"' /tmp/h.json && [ "$code" = 200 ] && ok "health mysql/qdrant up" || bad "health"

python3 scripts/check_env_parity.py >/tmp/parity.txt 2>&1 && ok "config parity (.env.example/compose/config.go)" || bad "config parity"

for u in student_a1 student_b1; do
  jar=/tmp/vc_$u
  curl -s --noproxy '*' -c $jar -X POST "$BASE/api/v1/sessions" -H 'Content-Type: application/json' \
    -d "{\"username\":\"$u\",\"password\":\"$PASSWORD\"}" | grep -q '"code":"OK"' && ok "login $u" || bad "login $u"
done

q(){ curl -s --noproxy '*' -b "$1" -X POST "$BASE/api/v1/knowledge/search" -H 'Content-Type: application/json' -d "$2" | python3 -c "import sys,json;d=json.load(sys.stdin)['data'];print(len(d['citations']),','.join(c['document_id'] for c in d['citations']))"; }
a1=$(q /tmp/vc_student_a1 '{"query":"面试","mode":"keyword"}')
b1=$(q /tmp/vc_student_b1 '{"query":"申诉","mode":"keyword"}')
[ "${a1%% *}" = 1 ] && ok "A1 sees class A ($a1)" || bad "A1 scope ($a1)"
[ "${b1%% *}" = 1 ] && ok "B1 sees class B ($b1)" || bad "B1 scope ($b1)"
[ "$(q /tmp/vc_student_a1 '{"query":"申诉","mode":"keyword"}' | cut -d' ' -f1)" = 0 ] && ok "A1 cross-class empty" || bad "A1 cross-class"

sid=$(curl -s --noproxy '*' -b /tmp/vc_student_a1 -X POST "$BASE/api/v1/chat/sessions" -H 'Content-Type: application/json' -d '{"title":"cloud-verify"}' | python3 -c "import sys,json;print((json.load(sys.stdin).get('data') or {}).get('id',''))")
if [ -n "$sid" ]; then
  ev=$(curl -s --noproxy '*' -b /tmp/vc_student_a1 -N -m 60 -X POST "$BASE/api/v1/chat/sessions/$sid/messages" -H 'Content-Type: application/json' -d '{"question":"面试"}')
  echo "$ev" | grep -q '"type":"done"' && ok "chat SSE done" || bad "chat SSE"
fi

audit=$(grep '"action":"chat.message"' "${AUDIT_LOG:-/tmp/app14.log}" | tail -1)
echo "$audit" | grep -q '"skill":"解题引导"' && echo "$audit" | grep -q '"tokens":"' && ok "audit skill+tokens" || bad "audit fields"

echo "RESULT passed=$pass failed=$fail"
[ "$fail" = 0 ]
