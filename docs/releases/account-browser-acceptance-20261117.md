# Account-mode browser acceptance candidate

- Status: scoped browser acceptance passed on PR head `00eee6cb1bee2287a200bf21441d0a10495d7b4e`; after this evidence update, rerun Verify on the new final PR head before merge.
- Code commits: `88b942f5d56db205aa414dfd02afe2fe177ac760`, `71ea166b4385f0206b45486e976b8605337943a2`, `17c0e306cfca4d67d9b797ecf67e7e54b60739fc`.
- Scope: add a real Chrome browser acceptance for the existing account-mode page; wire it into the isolated account Compose Verify project; update OpenSpec task evidence only after the runtime passes.
- Privacy: one-time synthetic username/passwords are generated and masked by GitHub Actions. The browser script asserts the isolated project name and loopback web origin. No local, preview or production account is used.

## Local checks

- `node --check scripts/account_browser_acceptance.mjs` — passed.
- Verify workflow YAML parse — passed.
- `docker compose -f compose.yaml -f compose.account-acceptance.yaml config --quiet` with synthetic-only environment values — passed; this rendered configuration only and did not start containers.
- `python scripts/check_architecture.py` — passed.
- `python scripts/check_secrets.py --history` — passed.
- `openspec validate --all --strict --no-interactive` — 11 passed, 0 failed.
- `git diff --check` — passed.
- `node --test frontend/tests/account-page.test.mjs` — could not start because `react` is not installed in this clean checkout; no dependency installation or lockfile change was made.

## Remote acceptance gate

The PR Verify run must execute the built frontend in the uniquely named account Compose project and use real Chrome to verify registration without auto-login, generic duplicate response, wrong-password versus service-outage messaging, API recovery, valid login, profile/report submission and readback, password rotation and old-password rejection, logout, keyboard operation, and 375px horizontal-overflow checks. Merge only after the complete Verify workflow succeeds on the exact final PR head. This scoped test does not complete the overall course 1–10 acceptance.

The initial PR run `44100880001` reached this browser step but failed with `ENOTEMPTY` while removing Chrome's temporary profile because shutdown raced directory cleanup. The next run, `44102950787`, got past cleanup but timed out waiting for the registration result; the visible page remained at the login form. That version did not include request diagnostics, so whether activation sent a request is unknown. The script now closes Chrome gracefully and waits for process exit, sends native virtual key codes and Enter text through CDP, and reports only request paths/statuses on failures. This is a code hypothesis, not a pass; the complete Verify run must succeed on the new exact head.

After the corrections, PR head `00eee6cb1bee2287a200bf21441d0a10495d7b4e` passed complete Verify run `44105017233`. The real Chrome acceptance explicitly reported PASS for registration, invalid credentials, API outage recovery, keyboard login, password rotation, profile/report, logout, and 375px layout. All remaining workflow steps, including isolated Compose lifecycle and clean revision reproduction, also succeeded. This scoped result does not complete the overall course 1–10 acceptance.
