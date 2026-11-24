# Design: local account authentication and N3 data access

## Confirmed product contract

- Students register with a unique username and password. No phone, email, SMS, or real-world identity verification is collected. An account confirms only possession of its credentials; it does not establish school affiliation.
- Registration always creates a student. The browser cannot select or request the teacher role. A maintainer creates, resets, and removes teacher accounts through a local maintenance command.
- There is no self-service forgotten-password flow. An authenticated user can change a password after submitting the current password. A maintainer can reset a password locally.
- A teacher may read every submitted student profile and associated report in this local/test instance. Teachers cannot create or modify student records. Students can read and write only their own records.
- Records do not expire automatically. A student or maintainer may explicitly delete an account; deletion removes its sessions, credential, profiles, and reports. This change does not convert student data into shared knowledge. Optional anonymized contributions require a separate future decision and consent flow.
- Runtime remains local/test only. No real student material, public deployment, paid service, SMS/email, external identity provider, or real admissions source is included.

## Authentication contract

- Add `ACCOUNT_AUTH_ENABLED`, accepted only when `APP_ENV=local|test`; it is false by default and mutually exclusive with `SYNTHETIC_AUTH_ENABLED`. The old synthetic path remains unchanged when selected alone. Account credentials and sessions use distinct tables, so a legacy synthetic session cannot authenticate in account mode.
- Username is ASCII `[A-Za-z0-9._-]`, 3–32 characters, normalized to lowercase for uniqueness and lookup. Password accepts Unicode and whitespace, is never trimmed, and must be 15–128 Unicode code points. Do not add character-composition rules.
- Hash passwords with Argon2id (`m=19456 KiB, t=2, p=1`, 16-byte cryptographically random salt, 32-byte output), encoded with algorithm/version/parameters so a future rehash can be performed. Never store or log a raw password. Use `golang.org/x/crypto/argon2` v0.58.0 and `golang.org/x/term` v0.47.0 only for hidden maintenance-command input. Both are BSD-3-Clause; pin these exact versions in `go.mod`/`go.sum`, record them in `docs/dependencies.md`, and run the project security scan before accepting the change.
- `POST /api/v1/accounts` registers a student. To reduce username enumeration, return the same generic result for new and already-used usernames and do not auto-login; user then signs in. `POST /api/v1/sessions` verifies credentials, returns the same 401 message for unknown, wrong-password, or inactive accounts, rotates to a new random session token, stores only its hash, and issues an HttpOnly, SameSite=Strict cookie. Session expiry is 30 minutes. `DELETE /api/v1/sessions/current` revokes it immediately.
- Session rotation replaces a presented token atomically with the new session: deleting the old session and inserting the new one occur in one repository transaction. If persistence fails, the transaction rolls back, the prior session remains usable, and no new cookie is issued.
- `PUT /api/v1/accounts/me/password` verifies the old password, stores a new hash, and revokes all sessions so they must sign in again. No password is accepted in a URL, query string, or log.
- `GET /api/v1/accounts/me` returns only the current account id, username, and role. `DELETE /api/v1/accounts/me` requires the current password and hard-deletes the account; related data is removed by database foreign keys. A maintenance command can provision/reset/delete a selected account without exposing a web administrator role.
- Session identity and role are resolved from the server-side session on every request. Missing/expired sessions return 401; role violations return 403; foreign student resources return 404. Teacher list queries include submitted profiles only and use server-side authorization.

## Storage and migration

- Add versioned migration `002_local_account_auth.sql` with `account_credentials` (one unique normalized username and versioned password hash per account) and `account_sessions` (hashed token, account foreign key, created/expiry timestamps). Both tables reference the existing account principal and cascade on principal deletion.
- Retain the legacy physical `synthetic_accounts` and `synthetic_sessions` tables in this additive change to preserve the old demo path and foreign keys. New account auth reads only `account_credentials` and `account_sessions`; do not rename or truncate legacy rows. Migration uses `CREATE TABLE IF NOT EXISTS` and is recorded once; repeated/partial creation must be safe.
- Existing profile/report schemas and JSON versions remain unchanged. New signup creates a student principal; teacher provisioning creates a teacher principal. Profile/report inserts and deletion remain transactional/foreign-key protected.
- The test environment uses a new, uniquely named Compose project, unique host port, and its own MySQL volume. It must not reuse or migrate the user-facing `n3prototype20261108` preview volume. Test migration on an empty database and on a copy/isolated database with existing synthetic records; compare record counts and ownership before/after.
- No backup subsystem exists in this release. Do not claim that deletion clears backups or that backup restoration was tested. If backups are introduced later, their retention and delete-after-expiry behavior require a separate contract.
- Operator recovery reference for a separately managed local backup: export with `docker compose exec -T mysql sh -c 'exec mysqldump -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE"' > backup.sql`; restore only into an explicitly selected isolated/empty target with `docker compose exec -T mysql sh -c 'exec mysql -u"$MYSQL_USER" -p"$MYSQL_PASSWORD" "$MYSQL_DATABASE"' < backup.sql`. These commands are documentation only; backup creation, encryption, retention, restore, and post-deletion backup expiry are not implemented or tested. Backup files contain account hashes and personal records if present and must remain outside Git/build contexts.

## UI

- Replace the fixed identity chooser in account mode with sign-in and student registration forms. Display the authenticated username and role, logout, and change-password actions. Keep teacher controls read-only and retain all existing fictional-data disclaimers.
- Student-facing text must explain that username registration does not verify school identity and that suggestions remain fictional.
- The account-auth screen is reachable only when the local/test account-auth switch is enabled. Existing production defaults continue to expose no N3 account functionality.

## Verification map

- Normal: student registers, signs in, submits a profile, and reads the same version after reload and service restart.
- Failure/boundary: invalid/duplicate username, too-short/too-long password, malformed request, unknown username, wrong password, expired session, unavailable DB, registration attempt to choose teacher, and change-password mismatch.
- Authorization: student A cannot read or write student B data; student cannot call teacher endpoints; teacher cannot write student data; teacher reads all submitted records and cannot access unsubmitted/internal account secrets.
- Lifecycle: password change revokes old sessions; logout revokes current token; self-delete and maintainer delete remove account credentials, sessions, profiles, and reports; deleted user/session cannot authenticate or read old data.
- Migration/operations: flags reject invalid combinations; production configuration stays default-deny; migration repeats safely; separate test project starts, persists data across restart, and leaves the preview containers/volume untouched.

## Non-goals and limitations

- No account email/phone verification, SMS, email recovery, external identity, real-world identity proof, school/teacher affiliation proof, public network deployment, account approval portal, class assignment, audit product, backups, export, automatic retention, or anonymized case library.
- Teacher visibility across all submitted records is an explicit local/test decision and is not approved for a public or multi-tenant environment.
- Account-authenticated users are credentialed accounts, not verified real-world identities. No real student data may be used in this implementation/verification.

## Rollback

The migration is additive and legacy synthetic authentication remains available behind its separate flag. Roll back code by returning to the previous application version with `SYNTHETIC_AUTH_ENABLED` selected for the existing preview. Do not drop the two new tables or delete their data during rollback. A later cleanup or schema contraction requires a separate migration and explicit approval.
