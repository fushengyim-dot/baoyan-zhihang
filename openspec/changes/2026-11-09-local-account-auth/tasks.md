Candidate integration on current main: unchecked items require verification against this candidate; earlier results do not certify the current version.

## 1. Contract and OpenSpec

- [x] 1.1 Confirm student self-registration, teacher provisioning, password change/reset, teacher read scope, retention/deletion, and isolated verification scope with the user.
- [ ] 1.2 Validate this change against the existing OpenSpec requirements and all eight standards; R46-specific strict validation passes. Repository-wide strict validation is blocked by the pre-existing empty change `2026-11-09-n3-manual-profile-input`.
- [x] 1.3 Record the additive migration, rollback and dependency plan before implementation.

## 2. Account persistence and authentication

- [x] 2.1 Add an additive, repeat-safe migration for account credentials and account sessions; preserve existing synthetic/profile/report rows.
- [x] 2.2 Add username/password validation and Argon2id hash verification with bounded, versioned parameters.
- [x] 2.3 Implement student registration, login, logout, current-account read, password change, and explicit self-deletion through service/repository interfaces.
- [x] 2.4 Add local maintenance commands to create teacher accounts, reset passwords, and delete accounts using hidden password input.
- [x] 2.5 Enforce server-side session, role, and resource ownership on all existing N3 APIs; keep teacher reads read-only and limited to submitted profiles. Evidence: PR #25 Verify run `44066481644`, `TestIsolatedAccountN3AuthorizationOwnership`.

## 3. User interface and documentation

- [ ] 3.1 Add sign-in and student-registration forms; remove identity selection from account-auth mode while preserving the isolated synthetic mode.
- [ ] 3.2 Show current account, logout and password-change actions; preserve keyboard, narrow-screen, loading, error and fictional-data disclosures.
- [x] 3.3 Update README, environment example, dependency inventory and configuration documentation without exposing credentials.
- [x] 3.4 Verify that the registration action is a non-submit button and sends only the registration request.

## 4. Verification and record

- [ ] 4.1 Add normal, failure, boundary, duplicate-registration, role-denial, cross-owner, session-rotation, persistence and deletion tests.
- [ ] 4.2 Run R46 strict OpenSpec validation, one-click checks, architecture, secret/history and dependency/security scans. Full-repository OpenSpec validation remains blocked by the unrelated empty change `2026-11-09-n3-manual-profile-input`; see the validation record.
- [x] 4.3 Verify migration from an empty database and seeded legacy synthetic account, session, profile and report rows in separate isolated MySQL schemas; repeat migration and confirm prior rows remain unchanged. PR #26 Verify run `44088034584`: both migration cases PASS in disposable MySQL schemas; the live preview volume was not used or changed.
- [x] 4.4 Run the isolated account-auth Compose flow; verify student registration/login, student ownership, teacher read-only scope, restart readback and explicit delete cascade. Preserve the disposable volume during teardown; never use the preview project or its volume. PR #27 final head `5dd19106fac8b878db322c5c38a6c457a9425aa6`, Verify run `44095273097`.
- [x] 4.5 Record exact commands/results and remaining limits in the release/review record and local task tracker; record candidate before PR; do not deploy. PR #27 final head `5dd19106fac8b878db322c5c38a6c457a9425aa6`.
- [x] 4.6 Run an isolated MySQL route-level authorization matrix with two students and one teacher: own-profile/report read, cross-student report denial, student-to-teacher denial, teacher read-only behavior, and anonymous default denial. Assert denied writes leave row counts unchanged. Verify run `44066481644`, exact PR head `4e12d0f449c97ce86e3d1f2de08a7c239ba37b06`.
- [x] 4.7 Run the empty-schema and legacy-upgrade migration matrix explicitly in CI with disposable, uniquely named schemas; assert migration receipts, new auth-table availability, retention of every seeded legacy row, and safe repeat execution. PR #26 Verify run `44088034584`, exact tested head `ea25318316198ad442ae5d88a1326c3a465bd4f5`.
- [x] 4.8 Automate task 4.4 in Verify using a uniquely named Compose project, separate host ports and a test-only MySQL port override; exercise the real HTTP lifecycle and query the isolated database to confirm deletion cascades, then stop services without removing the test volume. PR #27 final head `5dd19106fac8b878db322c5c38a6c457a9425aa6`, Verify run `44095273097`.
- [x] 4.9 Add a real Chrome acceptance in the isolated account Compose project for the account-mode browser contract: registration does not auto-login; duplicate registration keeps a generic result; wrong credentials and service outage are distinguished; API recovery, profile/report submission, password change revokes the old session, logout, 375px layout and keyboard operation. Use generated synthetic credentials only. PR #28 final head `00eee6cb1bee2287a200bf21441d0a10495d7b4e`, Verify run `44105017233`.
