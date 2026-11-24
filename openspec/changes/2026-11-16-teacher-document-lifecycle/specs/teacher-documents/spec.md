## ADDED Requirements

### Requirement: Bounded PDF and DOCX intake
The system SHALL accept PDF and DOCX through the existing authenticated multipart route, preserving original bytes, hash, owner, idempotency and commit-failure retention. Extracted text SHALL remain private pending review.

#### Scenario: PDF text and scanned pages
- **WHEN** a valid PDF of at most 200 pages is uploaded
- **THEN** text pages are extracted with page locators and pages lacking text are rendered individually for the configured real OCR; errors abort without partial publication

#### Scenario: DOCX body text
- **WHEN** a valid DOCX is uploaded
- **THEN** body paragraphs and table cell text are extracted in document order with paragraph locators; headers, footnotes and embedded-image OCR are not claimed supported

#### Scenario: Malformed and oversized documents
- **WHEN** the extension/signature is unsupported, ZIP has more than 2048 entries, total declared expanded size exceeds 64 MiB, main XML exceeds 8 MiB, XML is malformed or contains directives, PDF exceeds 200 pages, or total text exceeds 1 MiB
- **THEN** upload fails without storing a reference or publishing text; no archive entry is extracted onto disk and no external relationship is fetched

### Requirement: Reviewed publication and retrieval
The system SHALL require an owner teacher to review corrected text and official source metadata before publication. Publication and index changes SHALL be atomic, idempotent and auditable; withdrawal SHALL remove searchable text.

#### Scenario: Ownership and review
- **WHEN** an anonymous user, student or different teacher attempts correction or publication
- **THEN** authorization denies access before mutation; a valid owner can read and correct the private draft

#### Scenario: Publish and withdraw
- **WHEN** a reviewed draft with a valid official HTTPS source is published
- **THEN** retrieval includes only its reviewed indexed text with source identity; duplicate publication does not duplicate chunks, and withdrawal makes it unsearchable

### Requirement: Teacher document browser workflow
The system SHALL provide /teacher-documents with login-state feedback, teacher-only upload/review controls and authenticated published-text search. Loading, empty, error and retry states SHALL be keyboard accessible and usable on a narrow screen.

#### Scenario: Review before publication
- **WHEN** a teacher uploads a document and edits extracted text or source metadata
- **THEN** publication remains disabled until those changes are saved, errors preserve editable content, and retrying an uncertain upload uses the same idempotency key for unchanged input

#### Scenario: Immutable revisions and retained publication
- **WHEN** an owner saves a changed draft
- **THEN** a complete immutable revision is inserted; editing a published document preserves its previous searchable revision until explicit publication or withdrawal

#### Scenario: Account retirement
- **WHEN** the uploading teacher account is deactivated or removed
- **THEN** saved originals, revisions, audit events and previously published knowledge remain retained; account retirement does not implicitly withdraw knowledge

### Requirement: Real OCR acceptance cannot silently use a test double
The explicitly enabled MySQL upload acceptance test SHALL use the real configured Tesseract executable and synthetic PNG and scanned-PDF fixtures. Missing OCR configuration SHALL fail before database mutation, rather than falling back to a simulated extractor. Non-enabled integration tests SHALL remain visibly skipped.

#### Scenario: Missing real OCR acceptance inputs
- **WHEN** the isolated database acceptance test is enabled without any required executable or fixture path
- **THEN** the test fails with the missing variable name and performs no database writes

#### Scenario: Real recognition is exercised
- **WHEN** real OCR inputs are configured and the acceptance test runs
- **THEN** both PNG and scanned PDF recognition are compared against their unchanged expected synthetic text and originals remain byte-identical

### Requirement: Revision migration resumes without losing published knowledge
Migration006 SHALL recover from any completed SQL-statement prefix before its migration receipt is recorded. Retrying the application migration entrypoint SHALL preserve source metadata, corrected text and the published revision pointer, without duplicate revisions.

#### Scenario: Partial revision upgrade
- **WHEN** migration006 has completed zero or more statements but has not recorded completion
- **THEN** running MigrateN3 twice completes the upgrade, preserves the original and reviewed text, and leaves exactly one revision and publication pointer for the published synthetic record

### Requirement: Concurrent lifecycle operations serialize
Concurrent corrections SHALL enforce expected versions, and publication/withdrawal SHALL atomically maintain state and derived retrieval data.

#### Scenario: Competing corrections
- **WHEN** different corrections concurrently use the same expected version
- **THEN** exactly one succeeds, the other conflicts and exactly one revision is added

#### Scenario: Competing publication and withdrawal
- **WHEN** publication and withdrawal concurrently target the same reviewed version
- **THEN** final state, publication pointer and searchable chunks match one complete serial order

### Requirement: Reverse proxy preserves browser authority
The local reverse proxy SHALL preserve the original Host including its port for authenticated teacher writes, while continuing to route only to the configured upstream. Application origin and role checks SHALL remain enabled.

#### Scenario: Browser writes through a non-default local port
- **WHEN** a logged-in teacher writes from the same local page origin through the proxy
- **THEN** the origin comparison uses the browser-facing host and port; cross-origin requests remain forbidden
