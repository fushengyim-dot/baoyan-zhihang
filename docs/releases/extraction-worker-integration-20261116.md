# Durable extraction integration verification

Source commit: `a404ac86c0155b3829536d0d77560ddde49bf9f1`. Change: `2026-11-16-extraction-worker`. Environment: Windows/amd64, native Go1.27.4; build/module/temp artifacts on F:. No Docker or real database/broker was started.

## Scope

Added MySQL task/outbox adapters, additive migration007, independent command, explicit RabbitMQ transport and read-only reconciliation of in-flight originals. The HTTP upload path remains synchronous. The independent command is candidate functionality, not a verified deployment.

## Executed checks

|Requirement / check|Evidence and result|
|---|---|
|Full backend regression|`go test -p 1 -count=1 ./...`: PASS. Real integration cases skip without their explicit isolated configuration.|
|Static analysis|`go vet ./...`: PASS.|
|Claim, duplicate, attempt bound, commit uncertainty|`TestExtractionClaimNormalFailureBoundary`, `TestExtractionEnqueueAtomicFailureBoundary`: PASS with SQL-driver fault injection.|
|Transactional completion, stale token, revoked teacher, rollback|`TestExtractionCompleteNormalFailureBoundary`: PASS with SQL-driver fault injection; not proof of real locks.|
|Retry/outbox atomicity and generation fencing|`TestExtractionFailureRetryBoundary`, `TestExtractionOutboxClaimAndMarkBoundary`, `TestExtractionRecoveryAtomicBoundary`, `TestExtractionRelayNormalFailureBoundary`: PASS.|
|Broker sequence, negative confirmation, return, close, timeout, ACK/NACK failures|`TestExtractionConfirmNormalFailureBoundary`, `TestExtractionSettlementFailureBoundary`: PASS with notification/acknowledger test doubles, without broker.|
|Independent command boundaries|`TestWorkerSessionCancellationAndBrokerFailure`, `TestWorkerRejectsProductionBeforeDependencies`, configuration boundary table: PASS.|
|Original reconciliation|`TestExtractionOriginalIncludedInReconciliation`: PASS using real synthetic file and SQL-driver rows; original remains unchanged.|
|Mutation validity|Disabled work-error acknowledgement guard: targeted test FAIL as expected; restored exact bytes. Final affected-package tests PASS (adapter4.153s, service1.286s, command1.062s), vet PASS.|
|OpenSpec|`openspec validate --all --strict --no-interactive`: 10 passed,0 failed.|
|Layering and secrets|Architecture and staged/history secret checks PASS.|
|Dependency safety|Official `govulncheck` v1.9.0, `govulncheck ./...`: No vulnerabilities found. This does not scan RabbitMQ/Tesseract/PDFium native/WASM images.|

The first scanner install used the incorrect package name `govulnscan` and failed. The official module README identifies `govulncheck`; installation and scan using that name succeeded. No network or security restriction was bypassed.

## Not accepted yet

`go test -v ./internal/adapter -run '^TestRealExtractionMySQLRabbitOCR$'` explicitly reported SKIP because isolated services and real OCR fixture were not configured. Its final process status is not a real acceptance pass. The test is prepared for real extraction, concurrent enqueue, duplicate delivery, stale lease and revoked completion; it retains original files under the explicit private test directory.

Still required: real migration/retry/backup-restore, SQL concurrency and commit-disconnect, real broker restart and independent-process crash/redelivery, real OCR, bounded throughput measurement, image scan, asynchronous HTTP submission/status and remaining lesson8–10 acceptance. No merge/deployment readiness is claimed. Stopping the worker preserves originals, tables, queues and caches; rollout remains disabled by absence of explicit worker execution/configuration.
