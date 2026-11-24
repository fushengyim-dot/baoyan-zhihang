# Teacher document lifecycle verification

Implementation: `2e44112d32cc5d304df467eb1498fb1a129c7ebd`. Scope: local/test synthetic documents, incremental integration after the PNG upload chain.

|Requirement|Evidence|Result|
|---|---|---|
|PDF/DOCX extraction|TeacherDocuments tests exercise real PDFium text extraction and DOCX body/table parsing; malformed ZIP/XML, directives and bounds rejected|Passed|
|Real upload and original retention|TestIsolatedTeacherUploadHTTPMySQL: HTTP upload, owner authorization, original byte comparison, six concurrent duplicate uploads, COMMIT request/response interruption|Passed|
|Real OCR|Go1.27.4 compiled test binary, Tesseract5.5.0 chi_sim, scale divisor2, original synthetic Chinese PNG and scanned PDF; unchanged expected sentence|Passed, 14.51s for full integration run|
|Review and index|Owner checks, duplicate review/publication, induced MySQL index INSERT failure rolls back publication, withdrawal hides results, stale version conflicts|Passed|
|Revision retention|Immutable revision1, changed draft retains public text/source, inactive teacher retains public knowledge, repeated migration|Passed|
|Backend|Go1.27.4: go test -count=1 ./..., go vet ./...; isolated database suite invoked separately|Passed|
|Frontend|npm test, npm run build|14 passed; TypeScript/Vite passed|
|Dependency scan|govulncheck -show verbose ./... after Go1.27.4 and x/crypto0.59.0 upgrades|No vulnerabilities found|
|Static rules|Architecture, history secret-boundary scan, OpenSpec --all --strict --no-interactive|Passed; 9 OpenSpec items|
|Browser|Real teacher form login, teacher page, keyboard focus, mobile emulation innerWidth390 / scrollWidth390|Partial; file upload not executed because browser filesystem scope denied fixture access|

The source vulnerability scan initially detected GO-2026-6859 in Go1.27.3. The fixed toolchain and builder declarations are1.27.4. Updating x/crypto also removed an unused-module advisory. Source scanning does not certify the embedded PDFium WASM or runtime image. See https://pkg.go.dev/vuln/GO-2026-6859.

The first combined database-enabled full-suite invocation failed because the legacy-account migration test requires an empty database. No existing tables were deleted to force success. The general suite was rerun without that opt-in; the upload/lifecycle test was separately enabled on its guarded synthetic database and passed. This is not a new legacy-upgrade acceptance result.

Retrieval is literal substring matching over derived chunks, maximum20 results, not vector retrieval. Source URLs have HTTPS syntax validation; institutional authenticity requires human review. DOCX headers/footnotes/images are outside this parser. PDF parsing checks cancellation between operations; hard interruption inside WASM remains unverified. Default runtime image does not yet contain Tesseract.

Still required: competing correction/publication transactions; interrupted migration recovery; complete real browser upload-review-publish-withdraw; independent consumer and real broker recovery; formal OCR image and cold start; remaining lesson8–10 requirements. This batch does not establish course completion or production readiness. Original files, test volumes and caches are retained.

## Real OCR revalidation

On 2026-11-16 the existing Go1.27.4 integration binary was rerun with real Tesseract5.5.0, chi_sim and scale divisor2. The synthetic PNG/scanned PDF expected text was unchanged; TestIsolatedTeacherUploadHTTPMySQL passed in10.01s. This revalidates the existing implementation above, including original-byte checks, six concurrent identical uploads, COMMIT interruption, review/publication/withdrawal and immutable revision behavior. It does not add competing review/publication coverage. The runtime Tesseract version command also completed successfully.

The local application returned HTTP200 from /live. The browser-control read did not return a snapshot and was cancelled; this is not a browser workflow pass. Browser fixture access remains unverified after the earlier workspace restriction.

RabbitMQ4.4.0-alpine is present at digest sha256:7b77c3d3a996c7fcca1ca8bf53ce1557ff43c13b8ca2c132df6031781b209ef2. Docker Scout v1.24.0 refused to scan without Docker authentication; no vulnerability result was produced. The independent consumer and broker recovery remain untested.

## Required real OCR and migration006 recovery

The enabled upload integration test no longer has a simulated OCR fallback. Missing REAL_TEACHER_OCR_EXECUTABLE, REAL_TEACHER_OCR_FIXTURE or REAL_TEACHER_SCANNED_PDF fails before database writes. General Go tests keep the database integration test visibly skipped unless its isolated database gate is configured; a general-suite pass is not OCR acceptance.

- Go1.27.4 full general suite and go vet: passed after the test changes.
- Missing real executable configuration, network disabled: expected FAIL with `real OCR acceptance requires REAL_TEACHER_OCR_EXECUTABLE`,0.00s. This proves rejection, not recognition success.
- Real Tesseract5.5.0, synthetic PNG/scanned PDF, divisor2: the complete TestIsolatedTeacherUploadHTTPMySQL passed in9.83s. The expected Chinese sentence and original-byte assertions were unchanged.
- TestIsolatedTeacherRevisionMigrationRecovery: five freshly-created synthetic databases represent migration006 after0,1,2,3,4 SQL statements but before its receipt. The real MigrateN3 entrypoint ran twice for each; source text/hash metadata, corrected text, publication pointer and single receipt/revision counts were preserved. All five passed in6.33s. Databases are retained. This covers statement-boundary recovery, not process kill, hardware power loss, file integrity or backup restore.
- Architecture, diff whitespace and all9 strict OpenSpec validations passed.

No application behavior or dependency changed in this increment. Competing review/publication, complete browser upload, independent consumer/broker recovery, formal image scanning and lesson8–10 completion remain open.

## Concurrent lifecycle acceptance

The real OCR upload integration test was extended with two barrier-released HTTP corrections using expected version2 and distinct text. Exactly one returned200 and one409; total immutable revision count became3. Concurrent publish/withdraw requests for revision3 both completed; final state, publication pointer count, chunk count and authenticated search matched either complete serialized outcome. This is a two-request contention test, not a load/stress proof.

Real Tesseract5.5.0 with synthetic PNG/scanned PDF, scale divisor2, and isolated MySQL: TestIsolatedTeacherUploadHTTPMySQL passed in10.30s including the new assertions. Full general Go tests and go vet also passed. Architecture, diff whitespace and9 strict OpenSpec validations passed. Browser connection reopened the local document page; complete browser intake remains unverified. No runtime code or dependency changed.

## Browser origin forwarding repair

Browser intake of the manually selected synthetic scanned PDF returned403 while /accounts/me returned200 with teacher role. The reverse proxy did not explicitly preserve Host, so the backend compared the browser Origin including port18894 against its internal upstream host. Config now forwards Host via $http_host without changing the configured upstream or disabling role/origin checks. NGINX documentation: https://nginx.org/en/docs/http/ngx_http_proxy_module.html#proxy_set_header.

A browser PUT targeting a nonexistent synthetic document reproduced403 before the change and returned404 after NGINX configuration validation and reload. Account role remained teacher. This verifies that same-origin writes reach owner/resource lookup; it is not a successful upload. The file input was cleared by the existing403 UI handling, requiring manual reselection. Full upload-review-publish-search-withdraw remains pending. All9 strict OpenSpec validations and diff checks passed; no backend executable or dependency changed.

## Successful browser lifecycle after proxy repair

The browser used runtime source9a7711e and proxy repair76339f2 (recording baseline68b432e), the existing isolated MySQL instance and real Tesseract5.5.0. A manually selected synthetic scanned PDF (35,959bytes) uploaded successfully. OCR returned all expected Chinese characters separated by spaces; the reviewer removed those spaces to obtain 研究生招生通知中文识别测试. This is successful assisted recognition, not exact raw OCR formatting.

Browser actions verified: pending upload; no search match before publication; save corrected text with a clearly synthetic institution and https://example.invalid/notice; publish; search 招生通知 returning title, corrected text and source link; withdraw; search returning no match; reload and read by ID preserving withdrawn state and reviewed text. The database independently recorded review/publish/withdraw at revision1, with one revision and zero remaining publication pointers/chunks. Retained original and input SHA256 both equal8a26cfe21b96e8d83a198ab983c6af7407ebc543133314a5cd794f6bfb73a7be.

No real documents or external source service were used. This completes the single synthetic PDF browser lifecycle, not multi-format browser coverage, student browser checks, independent consumer/broker recovery, formal OCR image acceptance or lessons8–10. Earlier failed attempts remain historical evidence above.

Browser follow-up: an isolated anonymous session saw login-required only. The existing synthetic student account logged in through the form; teacher upload/review controls were absent, and a direct authenticated GET of the teacher review endpoint returned403/FORBIDDEN with null data. The student searched the same title after a second teacher publication and saw the corrected text/source; after teacher withdrawal a fresh search returned no results. Teacher read, publish and withdraw were also exercised with Enter/Tab at390px; document scrollWidth equalled innerWidth390. Mobile-emulation mouse clicks sometimes focused an adjacent field instead of activating the requested button, while keyboard activation worked; touch/pointer accuracy remains unverified and is not marked passed. No account/password changes were made.

## Image scan attempt and runtime storage failure

Official Trivy0.76.2 was pulled at sha256:8f6bb947dbc528902e11f2f5be52f7b519f6a39d5d148f41166f2040499768fb. The image command targeted the RabbitMQ digest recorded above using remote image input and vulnerability-only scanning; no project directory, credentials or Docker socket was mounted. Public vulnerability database download reached134.12MiB, then failed writing /root/.cache/trivy/db/metadata.json with input/output error. No scan report or clean result was produced.

A subsequent read-only Docker exec against the existing test API also failed with openat etc/group: input/output error. Host D: reported zero free bytes. This establishes runtime storage failure concurrent with an exhausted host drive; it does not establish database corruption or that this download alone consumed all free space. New builds/container writes were stopped, and existing test data/caches retained. Independent consumer, broker recovery, image vulnerability acceptance and lessons8–10 remain incomplete.

## Recovery after host restart / stopped runtime

A subsequent check found Docker Desktop processes and docker-desktop WSL stopped, the original57,753,468,928-byte VHDX detached, and D: with approximately3.39GiB free. The official normal start command completed and Docker29.8.0 became reachable. No disk reset, formatting command, filesystem repair, compaction or cache cleanup was performed by the operator. The previous startup error does not establish permanent filesystem corruption.

The existing four teacher-browser containers were restarted without recreation. /live returned200. The original synthetic PDF hash remained8a26cfe21b96e8d83a198ab983c6af7407ebc543133314a5cd794f6bfb73a7be; the document remained withdrawn and its five review/publish/withdraw/publish/withdraw events remained readable. This checks that specific data and service recovery, not whole-disk/database integrity or a backup restore. The prior RabbitMQ scan container was restarted using its unchanged target and retained cache; scan completion is tracked separately.

During the resumed scan, host D: free space dropped to33,554,432bytes and C: to28,327,936bytes. The Docker VHDX grew by167,772,160bytes relative to its starting size; this alone does not explain the host-space decrease. The Windows pagefile also changed, but synchronized measurements are insufficient to attribute the remainder. The scan had no completed result. It was stopped, followed by normal stops of all four teacher-browser containers and an official Docker Desktop stop, preserving containers, volumes, images and caches.

The recovered engine reported images11.41GB (3.441GB reclaimable), container writable layers6.703GB (6.268GB reclaimable), volumes14.31GB (9.031GB reclaimable), and build cache29.96GB (19.51GB reclaimable). These are Docker accounting categories, not a cleanup authorization or guaranteed host-space recovery. Protected caches and data were not removed. Further runtime acceptance remains blocked by host free-space exhaustion; no independent-consumer acceptance or image scan pass is claimed.
