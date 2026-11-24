# Extraction worker orchestration verification

Source: `3cf5e99519eb95dc252def89e7a68634e10717c6`, OpenSpec `2026-11-16-extraction-worker`.

Native Windows Go 1.27.4; official archive SHA256 `178ab98950ac69ab25069307dc6ade79f3816e414cce95b4da166a115cde1e7e` verified before use. All build/module/temp files use the project verification directory on F:.

|Check|Result|
|---|---|
|`go test -p 1 -count=1 ./internal/service`|PASS; final restored run 1.581s, including 25 new worker cases|
|`go test -p 1 -count=1 internal/adapter/extraction_original_reader.go internal/adapter/extraction_original_reader_test.go internal/adapter/teacher_original.go`|PASS, 1.235s; 7 real filesystem cases|
|`go vet ./internal/service ./internal/repository`|PASS|
|Disable original hash/size guard; run tampered subtest|Expected FAIL: extraction and completion occurred; guard restored byte-for-byte, full service tests passed|
|`python scripts/check_architecture.py`|PASS|
|`python scripts/check_secrets.py --history`|PASS for staged scope and history|
|`openspec validate 2026-11-16-extraction-worker --strict`|PASS|

The first attempted test ran before toolchain extraction completed and failed setup with missing standard-library packages; no test passed in that attempt. Tests were rerun after extraction exited successfully.

Control-flow dependencies in worker unit tests do not perform OCR. Filesystem tests use synthetic bytes. No new real OCR, MySQL, RabbitMQ, image scan, browser or performance acceptance is claimed. The worker is not wired into runtime startup. Durable store, outbox, independent command, transport and async HTTP integration remain unchecked in the change task list. Lesson 8 and lessons 1–10 overall remain incomplete.
