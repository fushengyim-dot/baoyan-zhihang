# synthetic-location-report Specification

## Purpose
Provide an end-to-end deterministic positioning report flow using local synthetic identities, structured profiles, and approved fictional knowledge fixtures.

## ADDED Requirements

### Requirement: Local synthetic identity gate
The system SHALL expose demo identities only when explicitly enabled in local or test environment and SHALL reject the feature in all other environments.

#### Scenario: Enabled local demo
- **GIVEN** APP_ENV is local or test and SYNTHETIC_AUTH_ENABLED is true
- **WHEN** a demo identity starts a session
- **THEN** an opaque expiring session is issued and role is resolved server-side

#### Scenario: Disabled or unsafe environment
- **GIVEN** the feature is disabled or APP_ENV is not local/test
- **WHEN** a synthetic session or business route is requested
- **THEN** the route is unavailable and business APIs retain default 401 behavior

#### Scenario: Expired or revoked session
- **WHEN** a session expires, is logged out, or its account is deleted
- **THEN** subsequent business requests return 401

### Requirement: Versioned structured student profiles
The system SHALL persist immutable student profile versions containing bounded, manually entered background and preferences, with owner and creation time. Profile field bounds and the no-resume-import rule are defined by the active `student-functional-foundation` specification.

#### Scenario: Submit and read own profile
- **GIVEN** an active synthetic student and valid bounded profile
- **WHEN** the profile is submitted and the student reads their profile
- **THEN** a new version is persisted and only that student's submitted data is returned

#### Scenario: Invalid or foreign profile
- **WHEN** required fields, types, field limits, or body bounds are violated
- **THEN** HTTP 400 is returned before persistence; another student's profile is not disclosed

### Requirement: Deterministic evidence-backed report versions
The system SHALL generate synchronous immutable reports from submitted profiles and approved fictional knowledge versions, recording template, input, and evidence references.

#### Scenario: Supported report
- **GIVEN** an approved fixture matches a submitted synthetic profile
- **WHEN** a report is generated
- **THEN** a versioned deterministic report with evidence references is persisted without probabilities or guarantees

#### Scenario: No approved evidence
- **GIVEN** no approved fixture matches
- **WHEN** a report is generated
- **THEN** the internal report retains its evidence status, while the student receives the standard broad-range summary and the approved estimate caveat; the student does not see an evidence-shortage diagnosis

#### Scenario: Student and teacher views
- **WHEN** the student reads their report or a teacher reads a submitted synthetic report
- **THEN** the student receives a concise summary and the approved estimate caveat, while the authorized teacher receives the internal evidence status and mapping; neither can modify reports or fixtures

### Requirement: Authorization and resource isolation
The system SHALL authorize every business request server-side and restrict students to their own resources while limiting synthetic teachers to submitted synthetic profiles.

#### Scenario: Horizontal isolation
- **WHEN** a student reads another student's profile or report
- **THEN** HTTP 404 is returned without revealing resource existence

#### Scenario: Role boundary
- **WHEN** a student requests teacher evidence/listing or a teacher submits a student profile
- **THEN** HTTP 403 is returned without performing the operation

### Requirement: Idempotency, regeneration, and deletion
The system SHALL provide request idempotency and explicit lifecycle operations for synthetic data.

#### Scenario: Idempotent replay and conflict
- **WHEN** the same subject, operation, key, and payload are repeated
- **THEN** the original resource/version is returned; reuse with a different payload returns HTTP 409

#### Scenario: Replay report after profile changes
- **GIVEN** a report was created for a student and idempotency key
- **WHEN** the student changes the profile and repeats the same empty report request with that key
- **THEN** the original report identifier and version are returned without recomputing against the new profile
- **AND** concurrent requests with that key converge on the first stored report

#### Scenario: Explicit regeneration
- **WHEN** a new report request uses a new idempotency key
- **THEN** a new monotonically numbered report version is created for the selected profile version

#### Scenario: Delete synthetic account
- **WHEN** the current synthetic account is deleted
- **THEN** its sessions, profiles, reports, evidence, and idempotency records are hard-deleted and cannot be retrieved

### Requirement: Versioned additive persistence
The system SHALL use versioned additive MySQL migrations and persist schema migration state without destructive changes.

#### Scenario: Repeat migration
- **WHEN** the migration runner starts against an already migrated database
- **THEN** it makes no duplicate or destructive schema changes

#### Scenario: Database failure
- **WHEN** persistence is unavailable
- **THEN** the API returns a bounded 503 response without database details

### Requirement: Demo request recovery feedback
The demo SHALL clear a prior error after a successful retry.

#### Scenario: Teacher list recovers after service failure
- **GIVEN** a teacher list request failed and displayed an error
- **WHEN** a subsequent list request succeeds
- **THEN** the list is shown and the prior error is removed
