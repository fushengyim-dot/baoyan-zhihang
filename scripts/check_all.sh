#!/usr/bin/env bash
# 一键验收：有 Docker 时用容器跑判据，没有时用同参数的本机离线流水线（云主机无容器权限）。
# 两种模式执行同一组检查，输出明确标注 MODE，便于第10课追溯“当时是在哪种环境验的”。
set -u
cd "$(dirname "$0")/.."
mode="offline"
if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
  mode="docker"
fi
echo "MODE=$mode"
fail=0

step() {
  echo "== $1"
  shift
  if ! "$@"; then
    echo "FAILED: $1"
    fail=1
  fi
}

if [ "$mode" = "docker" ]; then
  docker compose -p platform-verification -f compose.test.yaml run --build --rm checks || fail=1
else
  step "配置三处一致" python3 scripts/check_env_parity.py
  step "密钥零命中" python3 scripts/check_secrets.py
  step "后端测试" bash -c 'cd backend && go test ./...'
  step "工具服务测试" bash -c 'cd mcp-server && go test ./...'
  step "前端测试" bash -c 'cd frontend && npm test'
  step "前端构建" bash -c 'cd frontend && npm run build'
fi

if [ "$fail" -ne 0 ]; then
  echo "RESULT=FAILED"
  exit 1
fi
echo "RESULT=PASSED"
