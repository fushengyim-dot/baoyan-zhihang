# Teacher upload chain verification

Scope: `2026-11-16-teacher-upload-chain`, candidate based on `1f5ee0b`. No production release is certified.

|Scenario|Evidence|Result|
|---|---|---|
|Teacher/anonymous/student, bounded input, replay/conflict, OCR failure|`TestTeacherUploadNormalFailureBoundary` through the registered handler|Passed|
|Real HTTP multipart, account sessions, file bytes, owner access, modified-file rejection|`TestIsolatedTeacherUploadHTTPMySQL`, isolated MySQL 8.4.7 and synthetic PNG|Passed|
|COMMIT request lost / COMMIT response lost|Test-only loopback TCP proxy drops the actual MySQL request or server reply, respectively; retained files and response status asserted|Passed|
|Concurrent idempotency|Six simultaneous HTTP requests return the same id; SQL row count is exactly one|Passed|
|Read-only inventory|Referenced originals checked; two unreferenced retained files identified; file count unchanged|Passed|
|Authorization test sensitivity|In an isolated source copy, reversing the teacher role check makes the upload test fail with student HTTP 201|Expected failure detected; working tree unchanged|
|Configuration|`TestTeacherUploadConfigBoundary` tests missing paths, relative executable, disabled auth and production mode|Passed|
|Backend regression|`GOPROXY=off go test -count=1 ./...`, `go vet ./...`, server build with cached Go toolchain|Passed; gated integration tests run separately|
|Structure and specification|`python scripts/check_architecture.py`; `openspec validate --all --strict --no-interactive`|Passed, 8 OpenSpec items|
|Real OCR|Tesseract 5.5.0 with `chi_sim`, actual adapter and pre-existing synthetic image; `TestRealTeacherOCRSyntheticFixture`|Failed: expected `研究生招生通知中文识别测试`, recognized `研究生招生通知中文识别测记` after whitespace normalization|
|Real OCR with optional scaling|Same original, executable and unchanged exact-text assertion; `REAL_TEACHER_OCR_SCALE_DIVISOR=2`|Passed in 0.70s; original bytes unchanged and scratch file removed|
|Real OCR in full upload chain|`TestIsolatedTeacherUploadHTTPMySQL` using the real OCR adapter at divisor2, actual HTTP and MySQL; persisted text checked exactly|Passed in 5.01s including role denial, replay, integrity, COMMIT socket faults and six concurrent requests|

The first database attempt failed because the isolated container had no database with the test's required name. Creating the dedicated test database resolved the migration readiness failure; existing databases were not removed. The initial real-OCR test invocation had a shell argument quoting error and did not execute recognition; the corrected invocation reached the exact-text assertion and failed as recorded above. Trying segmentation modes 3, 7 and 11 preserved the same final-character error; mode 13 degraded recognition. Assertions were not weakened and no output replacement was added.

The original unscaled failure remains recorded. Subsequent area-averaging of temporary OCR input at divisor2 fixes this fixture; divisors3 and4 also recognized it correctly in a separate diagnostic. No recognized-text replacement or fixture alteration was used. The configured PNG sample's real OCR acceptance passed; diverse/small-font/multiline recognition remains unverified. PDF/DOCX support, review/correction/publication, indexes, independent worker and RabbitMQ recovery, browser UI flows, current dependency scan, formal image/cold-start and complete lessons 8–10 are not certified. Tests using fixed OCR text establish business handling only; the separately listed real-adapter test supplies the real OCR evidence. No live material was used and no external OCR service was contacted.
