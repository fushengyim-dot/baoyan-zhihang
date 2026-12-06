#!/usr/bin/env bash
# 一键验收：有 Docker 时用容器跑判据，没有时用同参数的本机离线流水线（云主机无容器权限）。
# 两种模式执行同一份清单：容器内也调用本脚本（--inner），避免两边检查项漂移。
set -u
cd "$(dirname "$0")/.."

fail=0
step() {
  echo "== $1"
  shift
  if ! "$@"; then
    echo "FAILED: $1"
    fail=1
  fi
}

# 唯一一份检查清单：两种模式都走这里。
run_checks() {
  step "配置三处一致" python3 scripts/check_env_parity.py
  step "密钥零命中" python3 scripts/check_secrets.py
  step "架构约束" python3 scripts/check_architecture.py
  step "变异检查" python3 scripts/check_mutations.py
  step "后端测试" sh -c 'cd backend && go test -shuffle=on ./...'
  step "后端静态检查" sh -c 'cd backend && go vet ./...'
  step "工具服务测试" sh -c 'cd mcp-server && go test ./...'
  if [ ! -d frontend/node_modules ]; then
    step "前端依赖安装" sh -c 'cd frontend && npm ci --no-audit --no-fund'
  fi
  step "前端测试" sh -c 'cd frontend && npm test'
  step "前端构建" sh -c 'cd frontend && npm run build'
  if [ -n "${API_BASE:-}" ]; then
    step "接口用例 (apitest)" python3 apitest/run_all.py
  else
    echo "== 接口用例 (apitest)：未设置 API_BASE，本条跳过；对运行实例执行请用 make check-api"
  fi
}

if [ "${1:-}" = "--inner" ]; then
  echo "MODE=docker(inner)"
  run_checks
else
  mode="offline"
  if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
    mode="docker"
  fi
  echo "MODE=$mode"
  if [ "$mode" = "docker" ]; then
    docker compose -p platform-verification -f compose.test.yaml run --build --rm checks || fail=1
  else
    run_checks
  fi
fi

if [ "$fail" -ne 0 ]; then
  echo "RESULT=FAILED"
  exit 1
fi
echo "RESULT=PASSED"
