#!/usr/bin/env bash
# 演示构建：把演示账号口令注入前端产物，方便老师现场在登录页直接看到账号密码。
# 口令来自本机 .env（不进仓库）；CI 与镜像构建不调用本脚本，产物里不含明文。
set -euo pipefail
cd "$(dirname "$0")/.."

if [ -f .env ]; then
  set -a
  # shellcheck disable=SC1091
  . ./.env
  set +a
fi

: "${DEMO_STUDENT_USERNAME:?请在 .env 里设置 DEMO_STUDENT_USERNAME}"
: "${DEMO_STUDENT_PASSWORD:?请在 .env 里设置 DEMO_STUDENT_PASSWORD}"
: "${DEMO_TEACHER_USERNAME:?请在 .env 里设置 DEMO_TEACHER_USERNAME}"
: "${DEMO_TEACHER_PASSWORD:?请在 .env 里设置 DEMO_TEACHER_PASSWORD}"

VITE_DEMO_ACCOUNTS="$(python3 - <<'PY'
import json, os
print(json.dumps([
    {"role": "student", "username": os.environ["DEMO_STUDENT_USERNAME"], "password": os.environ["DEMO_STUDENT_PASSWORD"]},
    {"role": "teacher", "username": os.environ["DEMO_TEACHER_USERNAME"], "password": os.environ["DEMO_TEACHER_PASSWORD"]},
], ensure_ascii=False))
PY
)"
export VITE_DEMO_ACCOUNTS

cd frontend
npm run build
echo "演示构建完成：登录页会显示演示账号（口令只存在于本次产物里）"
