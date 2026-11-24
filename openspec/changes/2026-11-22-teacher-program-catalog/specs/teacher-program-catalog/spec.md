# 教师维护的结构化院校、项目与导师资料

## ADDED Requirements

### Requirement: Teacher-managed catalog records
The system SHALL store institution, program, and mentor catalog records in MySQL with source provenance and explicit review status. A record SHALL be versioned by optimistic expected-version checks. Records are retained after withdrawal; deleting an account SHALL retain shared records while clearing creator and event actor foreign keys to NULL.

#### Scenario: Catalog field contract
- **GIVEN** a teacher submits a catalog record
- **WHEN** the service validates it
- **THEN** it stores a UUID `id`; `kind` in `institution|program|mentor`; institution name (1–120 Unicode characters); optional college (0–120); name/title (1–160); summary (1–2000); source type in `official|public_case|organization_promotion|internal_dataset`; source title (1–200); an HTTPS source URL (1–2048) for web sources, while `internal_dataset` may use an empty URL; optional source date; status in `draft|published|withdrawn`; positive version; nullable creator account ID; and created/updated timestamps

#### Scenario: Create a candidate
- **WHEN** an authenticated teacher submits a valid catalog record
- **THEN** the service stores it as version 1 with status `draft` and returns its identifier
- **AND** a student cannot read the record

#### Scenario: Update a candidate
- **WHEN** an authenticated teacher updates a draft or published record using its current version
- **THEN** the record version increments and status becomes `draft`, so the prior published content is no longer exposed as current
- **AND** a stale version returns a conflict without changing the record

#### Scenario: Publish or withdraw
- **WHEN** an authenticated teacher explicitly publishes a draft or withdraws a published record using its current version
- **THEN** status and version change atomically and an audit event is recorded
- **AND** no automated collection or extraction can publish a record

#### Scenario: Student reads published catalog
- **WHEN** a student or anonymous visitor requests the public catalog
- **THEN** only current published records are returned with their source attribution and direct URL
- **AND** draft, withdrawn, internal-dataset records, creator identity, and unapproved content are omitted

#### Scenario: Source type remains visible
- **WHEN** a record uses a public case or organization promotion as an outcome signal
- **THEN** the result labels its source type and does not present it as an official admissions fact

### Requirement: Catalog authorization and bounded input
All catalog writes SHALL require a server-authenticated teacher, reject cross-origin browser writes, reject unknown JSON fields and query parameters, enforce documented field bounds and HTTPS source URLs, and return no internal SQL or filesystem errors. Students SHALL have no catalog mutation route.

#### Scenario: Reject unauthorized write
- **WHEN** a student or anonymous caller attempts to create, update, publish, or withdraw a catalog record
- **THEN** the service denies the request and performs no write

#### Scenario: Reject malformed or stale input
- **WHEN** a request contains unknown fields, overlong values, a non-HTTPS URL for a web source, invalid status/kind, or a stale expected version
- **THEN** the service rejects it before mutation or returns a conflict for the stale version

### Requirement: Catalog source lifecycle
Before production sources are collected or imported, the source access basis, reuse treatment, retention period, deletion triggers, and backup lifecycle SHALL be recorded. The catalog capability SHALL NOT itself schedule or perform collection.

#### Scenario: Collection remains disabled
- **GIVEN** source policy or access authorization is not recorded
- **WHEN** the catalog is used
- **THEN** teachers may enter and attribute a candidate manually, but no automated source collection is triggered
