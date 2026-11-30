# Why

The N3 student and teacher workflow currently authenticates by letting a visitor select a fixed synthetic identity. That proves page and authorization behavior, but does not provide persistent user accounts or credentials. The approved first release needs local/test username-and-password student registration, maintainer-provisioned teacher accounts, role enforcement, and durable account-linked profiles/reports.

# What Changes

- Add local/test-only account registration, password login, logout, password change, self-deletion, and maintainer account provisioning/reset/deletion.
- Persist credential hashes and account sessions in additive MySQL tables while retaining the existing profile/report records and foreign-key ownership model.
- Keep student self-service limited to the student role. Teachers are created only by a local maintainer and can read all submitted records in this local/test instance.
- Define retention as no automatic expiry; explicit account deletion removes its sessions, profile versions, and reports. No backup/recovery claim is made by this change.
- Keep candidate data and reasoning fictional. Do not add phone/email verification, SMS, external identity, real admissions sources, public deployment, or anonymized-contribution behavior.

# Impact

Adds a local/test authentication capability, account schema migration, password hashing and maintenance CLI, N3 login/registration UI, tests, dependency records, and updated local setup guidance. Existing synthetic login remains available only under its explicit local/test switch and cannot be enabled at the same time as account authentication.
