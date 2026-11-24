.PHONY: check check-security

PYTHON ?= python3
NPM ?= npm
DOCKER ?= docker

# Keep this identical to the isolated test/build gate used by CI.
check:
	$(DOCKER) compose -p platform-verification -f compose.test.yaml run --build --rm checks

# Fail closed on repository secrets, removed security/architecture guards, or high/critical npm advisories.
check-security:
	$(PYTHON) scripts/check_secrets.py --history
	$(PYTHON) scripts/check_mutations.py
	$(NPM) --prefix frontend audit --audit-level=high --registry=https://registry.npmjs.org
