# Async teacher upload and task status verification

Source: `422ae67a306f594bba4c2b67f2f5b8bc7594d362`; OpenSpec `2026-11-16-extraction-worker`. Native Windows Go1.27.4, verification artifacts on F:. No Docker/database/broker was started and no migration was executed.

## Implemented scope

Explicitly enabled POST extraction-tasks and owner-only GET task status. POST returns202 only after persisted-task lookup and original hash/size validation. HTTP intake never calls OCR or broker. Shared multipart/input validation preserves the synchronous route. Both storage paths lock the teacher account row and reject a key reserved by the opposite mode. Original files are retained on database errors and unknown commits. Task DTO excludes original metadata and raw errors, and HTTP responses use no-store.

## Executed checks

|Check|Result and boundary|
|---|---|
|`go test -p 1 -count=1 ./...`|PASS; final complete run included adapter5.691s, handler4.228s, service1.485s, config1.302s and both commands. Opt-in real tests skip without configuration.|
|Final added staged-corruption case|Service package rerun PASS1.406s. Corrupt staged bytes never enqueue.|
|`go vet ./...`|PASS.|
|`TestAsyncUploadNormalFailureBoundary`|Normal/replay/conflict, staging failure, database failure, known/unknown commit, query failure, revoked permission, corrupted original and invalid input covered with control-flow doubles. No OCR substitute is executed.|
|`TestAsyncUploadConcurrentIdempotency`|Eight concurrent in-memory submissions converge to one task, retaining staged files; not proof of real SQL concurrency.|
|HTTP and state tests|Teacher/anonymous/student/other-teacher, invalid forms, same-origin rejection,202/Location, replay, safe failure,503 retention,404/405, no-store and disabled route checks PASS.|
|SQL adapter checks|Actor-scoped task query, metadata-owner mismatch, synchronous teacher lock/revocation, cross-mode key conflict and unknown commit checks PASS using SQL-driver injection.|
|Meaningful mutation|Removed service authorization rejection: revoked test failed by receiving a task. Original source restored byte-for-byte; full suite then passed.|
|Architecture and OpenSpec|Architecture PASS; full strict OpenSpec10 passed,0 failed.|
|Secret boundary|Staged and history scans PASS. Only synthetic fixture literals are committed.|
|Dependencies|No dependency change; govulncheck v1.9.0 on changed code: No vulnerabilities found. Does not cover native images.|

## Remaining acceptance

`TestRealAsyncHTTPMySQL` was explicitly invoked and reported SKIP because isolated MySQL/private original configuration was absent. The command's overall PASS is not a real database pass. Prepared test covers real teacher session, concurrent HTTP intake, one task/outbox, original integrity and safe failed status, retaining synthetic originals and rows.

Still pending: real cross-mode database concurrency, transaction interruption/unknown commit, HTTP→queue→independent worker→real OCR lifecycle, broker restart/crash recovery, browser asynchronous interaction and formal images. Existing teacher page still uses synchronous upload. Default Compose requires the separately prepared teacher runtime/environment overrides described in README; an .env flag alone does not produce a verified OCR deployment. This is a tested private candidate, not lesson8–10 completion or merge/deployment readiness.
