# local-account-auth Specification

## Purpose
Define local/test username-and-password accounts, student and teacher permissions, persistent N3 data ownership, and account-linked data lifecycle.

## ADDED Requirements

### Requirement: Restrict account authentication to explicit local/test mode
The service SHALL enable account authentication only when `ACCOUNT_AUTH_ENABLED=true` and `APP_ENV` is `local` or `test`. Account authentication and synthetic identity authentication SHALL be mutually exclusive and disabled by default. The service SHALL NOT expose this account capability in production configuration.

#### Scenario: Enable local account mode
- **WHEN** account authentication is explicitly enabled in local/test mode and synthetic authentication is disabled
- **THEN** account registration, account sessions, and authenticated N3 APIs are available

#### Scenario: Reject unsafe or conflicting auth flags
- **WHEN** account authentication is enabled outside local/test or both account and synthetic authentication are enabled
- **THEN** configuration loading fails before serving requests

#### Scenario: No authentication mode enabled
- **WHEN** neither account nor synthetic authentication is explicitly enabled
- **THEN** account routes and protected N3 APIs remain unavailable/default-deny

### Requirement: Register students with local credentials
The service SHALL allow unauthenticated visitors to register a student using a unique username and password, without phone, email, SMS, external identity, or a user-selected role.

#### Scenario: Register a student
- **WHEN** a visitor submits a valid username and password
- **THEN** a student account is persisted and the response does not disclose whether a submitted username already existed

#### Scenario: Registration does not submit the login form
- **WHEN** a visitor chooses the student registration action from the sign-in page
- **THEN** only the registration request is sent and the sign-in request is not submitted

#### Scenario: Reject invalid credentials before persistence
- **WHEN** the username is outside the allowlist/length bounds or the password is outside the length bounds
- **THEN** registration is rejected before any account or profile row is written

#### Scenario: Prevent self-assigned teacher role
- **WHEN** a registration request includes a role or asks for teacher privileges
- **THEN** the request is rejected and no teacher account is created

#### Scenario: Duplicate username
- **WHEN** a visitor submits a username already in use, including a case-only variant
- **THEN** no second account is created and the response matches the generic registration result

### Requirement: Protect credentials and authenticate with server-side sessions
The service SHALL store only a salted, slow password hash and SHALL resolve the current account and role from a server-side session on each authenticated request.

#### Scenario: Successful login rotates session
- **WHEN** a student or teacher supplies valid credentials
- **THEN** a fresh random session token is issued in an HttpOnly, SameSite=Strict cookie, only its hash is stored server-side, and any prior presented session is revoked

#### Scenario: Failed session rotation preserves the prior session
- **WHEN** a valid login presents an existing session but the replacement session cannot be persisted
- **THEN** the prior session remains valid, no replacement cookie is issued, and the service returns a dependency-unavailable response

#### Scenario: Generic login failure
- **WHEN** a username is unknown, the password is incorrect, or the account is inactive
- **THEN** the same generic 401 response is returned without exposing credential or account details

#### Scenario: Logout or expiry
- **WHEN** the authenticated user logs out or the 30-minute session expires
- **THEN** the token cannot authorize another request

#### Scenario: Change password
- **WHEN** the authenticated account supplies its current password and a valid new password
- **THEN** the new password hash replaces the prior hash and all existing sessions are revoked

#### Scenario: Reject a wrong current password
- **WHEN** a user attempts to change a password with an incorrect current password
- **THEN** the password and existing sessions remain unchanged

### Requirement: Provision teacher accounts only through local maintenance
The system SHALL prevent public registration of teacher accounts. A local maintainer command SHALL create teachers, reset passwords, and delete accounts without placing passwords in command arguments or logs.

#### Scenario: Provision a teacher
- **WHEN** a maintainer creates a teacher account through the local command
- **THEN** the account is assigned the teacher role and a valid password hash, with no web registration path for that role

#### Scenario: Reset a password locally
- **WHEN** a maintainer resets an account password using hidden terminal input
- **THEN** the new hash is stored and all prior sessions for that account are invalidated

### Requirement: Enforce student ownership and teacher read-only scope
The service SHALL authorize each N3 request using the server-side account and role. Students SHALL access only their own profile/report data; teachers SHALL read all submitted profiles/reports in the local/test instance and SHALL NOT write student business data.

#### Scenario: Student accesses own data
- **WHEN** a student reads or writes their own profile/report through an allowed endpoint
- **THEN** the operation succeeds according to the existing versioning and idempotency contracts

#### Scenario: Student attempts another student's data
- **WHEN** a student reads or writes a record owned by a different account
- **THEN** access is denied using the existing non-disclosing ownership response and no write occurs

#### Scenario: Student attempts teacher access
- **WHEN** a student calls a teacher-only endpoint
- **THEN** the request is denied and no teacher data is returned

#### Scenario: Teacher reads submitted records
- **WHEN** a teacher requests the teacher list or a submitted report
- **THEN** all and only submitted N3 profiles/reports in this local/test instance are returned as read-only data

#### Scenario: Teacher attempts to write student records
- **WHEN** a teacher posts or changes student profile/report data
- **THEN** the request is denied and the database is unchanged

#### Scenario: Missing, invalid, or expired session
- **WHEN** an account-authenticated business API is called without a valid account session
- **THEN** the request is rejected before reading or writing business storage

### Requirement: Persist and explicitly delete account-linked N3 data
The service SHALL preserve account-linked data without automatic expiration and SHALL hard-delete all data owned by an account when the account is explicitly deleted.

#### Scenario: Persist after restart
- **WHEN** a student profile and associated report are stored and the local/test service is restarted
- **THEN** the student can read the same stored versions and a teacher can read the submitted record

#### Scenario: Student deletes own account
- **WHEN** an authenticated student or teacher confirms deletion with the current password
- **THEN** the account credential, all sessions, profile versions, and associated reports are removed and can no longer be read or used to authenticate

#### Scenario: Maintainer deletes an account
- **WHEN** a maintainer deletes an account through the local command
- **THEN** the same account-linked rows are removed through database constraints/transactional deletion

#### Scenario: No automatic expiry
- **WHEN** an account remains active and no explicit deletion occurs
- **THEN** profile/report data is not removed by an automatic age-based retention job

### Requirement: Keep account capabilities local and protect personal data
The account workflow SHALL remain local/test-only, SHALL use no external identity or messaging service, SHALL keep credentials out of logs, source, images, and test fixtures, and SHALL use isolated synthetic test data.

#### Scenario: External service is not configured
- **WHEN** account registration, login, or password change is performed
- **THEN** no SMS, email, school identity provider, or other external business service is contacted

#### Scenario: Isolated account verification
- **WHEN** integration verification is run
- **THEN** it uses a uniquely named Compose project, port, and MySQL volume, without reading or mutating the user-facing preview database

#### Scenario: Avoid claims about backups
- **WHEN** account-linked records are deleted in this change
- **THEN** validation confirms deletion from the isolated active database only and makes no claim about backups or recovery, which are not configured here
