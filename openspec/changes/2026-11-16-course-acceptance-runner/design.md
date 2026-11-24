# Design

- Run local backend tests, vet, architecture, frontend tests/build/audit, strict OpenSpec validation, mutation checks and secret-boundary checks in a deterministic order.
- Continue independent checks after a failed command; record each command, exit code and bounded output.
- Report real database, queue/OCR, browser, image, and teacher-rubric acceptance as pending until evidence is supplied and checked. This runner does not start Docker, delete caches, change network policy, or fabricate evidence.
- Write a private ignored JSON receipt under `.verification/`; return nonzero whenever a check fails or any course gate remains pending.
- Run mutation checks with the current Python interpreter on Windows; if a required tool such as Go is absent, record that case as unverified and continue other independent mutations.
- Count an injected violation as detected only when output contains its expected checker diagnostic or named failing test, not merely because the command returned nonzero.
- Make no automatic retry loop. Rerunning the command resumes from current source state and creates a fresh receipt.
