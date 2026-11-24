## ADDED Requirements

### Requirement: Authenticated private upload chain
The system SHALL accept bounded multipart uploads at POST /api/v1/teacher-information/documents only for server-authenticated teachers. Extraction SHALL be an explicit injected interface, with no fake production OCR executable. Supported initial input is PNG; real OCR shall be separately verified before runtime activation.

#### Scenario: Authorized upload and replay
- **WHEN** a teacher sends a valid PNG, title and Idempotency-Key
- **THEN** the system stores an exclusive original, its SHA-256, teacher identity and extracted text as pending review and returns 201 CREATED; identical retries return the same id, and changed content with the same key returns 409 CONFLICT

#### Scenario: Authorization and bounded input
- **WHEN** an anonymous user, a student, or a malformed/oversized request attempts upload
- **THEN** the system returns 401, 403 or 400 respectively before extracting or writing an original; filenames are metadata only and never storage paths

#### Scenario: Uncertain persistence
- **WHEN** persistence fails after successful original storage, including a commit with an unknown outcome
- **THEN** the original remains intact, the response is 503 without database details, and no automatic deletion occurs

### Requirement: Owner-scoped read-only reconciliation
The system SHALL expose GET /api/v1/teacher-information/documents/{id}/integrity to the uploading teacher, compare persisted hash and size with the original, and never delete files during reconciliation.

#### Scenario: Integrity and ownership
- **WHEN** the owner checks a committed document
- **THEN** matching content returns 200 OK, missing/modified content or database unavailability returns 503, and missing/foreign documents return 404

#### Scenario: Synthetic and real OCR evidence
- **WHEN** tests inject fixed OCR text for a synthetic PNG
- **THEN** results certify only the upload business chain; actual OCR recognition requires a separate run of the real executable against synthetic fixtures

#### Scenario: Operator inventory
- **WHEN** a local operator runs teacher-originals reconcile against explicitly configured isolated storage
- **THEN** the report lists referenced keys as intact or unverified and unreferenced UUID files as unreferenced-retained, without deleting files or printing content; database inventory failure aborts the report

#### Scenario: Runtime activation
- **WHEN** both TEACHER_SOURCE_DIR and TEACHER_OCR_EXECUTABLE are absolute paths and local/test account authentication is enabled
- **THEN** the server mounts the upload routes using real Tesseract and bounded execution; partial/invalid configuration fails before listening and no runtime test substitute is available

#### Scenario: Optional OCR working-image scaling
- **WHEN** TEACHER_OCR_SCALE_DIVISOR is explicitly set to an integer from 1 to 4 (default 1)
- **THEN** only the temporary OCR input is area-averaged at that divisor; persisted original bytes and hash remain unchanged, tiny/invalid inputs fail, and exact recognition is verified independently for the configured synthetic fixture
