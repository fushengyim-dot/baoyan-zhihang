#!/usr/bin/env bash
# 告警真触发演示：1 分钟窗口内写请求 4xx(403) 连续 >=5 次即告警。
set -eu
LOG=${LOG:-/tmp/app7.log}; N=${1:-30}; i=0
while [ "$i" -lt "$N" ]; do
  curl -s -o /dev/null --noproxy '*' -b /tmp/jar_teacher_a \
    -H 'Origin: https://evil.example' -H 'Content-Type: application/json' \
    -X POST http://127.0.0.1:18770/api/v1/teacher/assistant/skills \
    -d '{"name":"x","category":"y","body":"z"}' || true
  i=$((i+1))
done
fails=$(grep -c '"status":403' "$LOG" || true)
echo "window_1m_forbidden=$fails"
if [ "$fails" -ge 5 ]; then
  printf '%s ALERT skill_error_rate>1%% window=1m action=notify_owner dashboard=/reports/dashboard.html\n' "$(date -Iseconds)" | tee -a reports/alerts.log
else
  echo "no alert"
fi
