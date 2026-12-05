.PHONY: check check-local check-security check-env check-api

PYTHON ?= python3
NPM ?= npm
DOCKER ?= docker

# Keep this identical to the isolated test/build gate used by CI.
# 有 Docker 走容器判据；云主机/无 Docker 时自动退回同参数离线流水线。
check:
	bash scripts/check_all.sh

check-local:
	bash scripts/check_all.sh

check-env:
	$(PYTHON) scripts/check_env_parity.py

# 接口用例（apitest/，一课一脚本，一接口一文件）：需要已运行的实例与测试账号。
# API_BASE / STUDENT_USERNAME / STUDENT_PASSWORD / TEACHER_USERNAME / TEACHER_PASSWORD 从环境注入。
check-api:
	$(PYTHON) apitest/run_all.py

# Fail closed on repository secrets, removed security/architecture guards, or high/critical npm advisories.
check-security:
	$(PYTHON) scripts/check_secrets.py --history
	$(PYTHON) scripts/check_mutations.py
	$(NPM) --prefix frontend audit --audit-level=high --registry=https://registry.npmjs.org
