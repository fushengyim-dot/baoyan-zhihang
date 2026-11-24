# Account Compose lifecycle acceptance

Status: scoped lifecycle acceptance passed on PR head `cd7bb097f652679cdc899df7bea9e2020ce7edb9`; a documentation-only evidence update is awaiting final-head Verify.

Initial acceptance wiring commit: `966b68b812591d8a6e8b6713d1f6e85cf72c1405`.
Follow-up assertion correction: `d6f4133dcd042b16e3e36dfd39b738312acd94bb`.

## Scope

Verify adds a uniquely named Compose project and a test-only loopback MySQL port. Using generated synthetic student and teacher accounts, `scripts/account_compose_acceptance.mjs` is intended to exercise registration, login, profile/report creation and owner reads, teacher read-only behavior, API restart with MySQL retained, explicit student deletion, stale-session denial, and deletion cascades across account, credentials, sessions, profiles, and reports. Cleanup stops only this named project and does not remove its volumes.

## Local checks performed

- `node --check scripts/account_compose_acceptance.mjs` — passed.
- YAML parsing for Verify and `compose.account-acceptance.yaml` — passed.
- `docker compose -f compose.yaml -f compose.account-acceptance.yaml config --quiet` with synthetic settings — passed. This only rendered configuration; it did not start containers.
- `python scripts/check_architecture.py` — passed.
- `python scripts/check_secrets.py --history` — passed.
- `openspec validate 2026-11-09-local-account-auth --strict --no-interactive` — passed.
- `openspec validate --all --strict --no-interactive` — 11 passed, 0 failed.
- `git diff --check` — passed.

The first live PR Verify run `44092552002` completed all preceding checks, then found that the account ID is 32 hexadecimal characters rather than a hyphenated UUID. The test was corrected and the full workflow passed on head `cd7bb097f652679cdc899df7bea9e2020ce7edb9` in run `44093738355`. Its log explicitly reports `account Compose acceptance: registration, ownership, teacher read-only, API restart, self-delete cascade PASS`; the same run completed all remaining workflow steps, including clean revision reproduction. The generated credentials were masked, the uniquely named Compose project was stopped without `-v`, and its temporary env file was removed.

## Not run / acceptance gate

Local Go tests and live Compose/HTTP/MySQL lifecycle were not run: this environment has no Go toolchain, and local Docker services were intentionally left untouched. A new PR Verify success on the exact final head after this evidence-only update is still required before merge. This batch does not complete the course 1–10 objective, the source rubric check, or remaining security/delivery acceptance tracked privately in `internal/TASKS.md`.
