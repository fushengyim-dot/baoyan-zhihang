## ADDED Requirements

### Requirement: Extraction delivery is fenced and durable
The worker SHALL validate the minimal message, claim a persisted task, verify the original bytes and use the configured document extractor. It SHALL acknowledge only a terminal duplicate or a successfully committed completion/failure decision; persistence errors SHALL leave delivery unacknowledged. Results SHALL remain pending review.

#### Scenario: Duplicate terminal task
- **WHEN** a delivery names a terminal task
- **THEN** the worker acknowledges without reading or extracting the original

#### Scenario: Busy task or unknown persistence outcome
- **WHEN** claim is busy or a persistence operation fails
- **THEN** delivery is deferred without deleting the original or acknowledging success

#### Scenario: Original integrity mismatch
- **WHEN** original size or SHA256 differs from persisted metadata
- **THEN** extraction is not called and a permanent safe failure is persisted before acknowledgement

#### Scenario: Lease expires during extraction
- **WHEN** the current lease expires before persistence
- **THEN** the worker refuses to commit or acknowledge completion

#### Scenario: Authorization is revoked
- **WHEN** the task owner is no longer an active teacher
- **THEN** extraction is refused; completion also rechecks authorization in its database transaction

#### Scenario: Temporary extraction failure
- **WHEN** extraction fails temporarily
- **THEN** a bounded delayed retry decision is durably recorded before the current message is acknowledged

#### Scenario: Confirmed outbox delivery
- **WHEN** the relay sends a persistent message
- **THEN** it marks only the claimed generation dispatched after a matching positive publisher confirmation, outside the database transaction

#### Scenario: Broker interruption
- **WHEN** confirmation times out or ACK/NACK fails
- **THEN** the channel closes and subsequent recovery uses a fresh session with backoff without claiming success

#### Scenario: Confirmed persistent delivery survives broker restart
- **GIVEN** a durable queue has a confirmed persistent message
- **WHEN** a consumer receives it without acknowledging and the isolated broker restarts
- **THEN** a fresh consumer receives the same message again and can acknowledge it

#### Scenario: Independent command configuration
- **WHEN** worker configuration is missing or not local/test
- **THEN** startup fails without echoing secrets and without changing the database

#### Scenario: Safe retry diagnostics
- **WHEN** broker setup, message consumption, delivery settlement or outbox recovery fails
- **THEN** the worker reports a fixed failure-stage label for diagnosis without printing raw dependency errors or credentials

#### Scenario: Reconcile an in-flight original
- **WHEN** an original belongs to a pending or failed extraction task before a source document exists
- **THEN** reconciliation includes its persisted hash and size and does not classify it as unreferenced or delete it

### Requirement: Real MySQL transaction and migration recovery evidence
The extraction store SHALL preserve the task, lease and review-result invariants under real MySQL transactions. Additive migration retry SHALL preserve records from the prior schema and record each version only after its statements succeed.

#### Scenario: Restore an isolated prior-schema backup and retry migration
- **GIVEN** an isolated database at schema version 006 contains synthetic teacher and reviewed-document rows
- **WHEN** that database is backed up and restored into a fresh isolated database, migration 007 partially creates its additive tables but fails before its version receipt, then migration is retried
- **THEN** the retry succeeds, version 007 is recorded once, task/outbox tables exist, and the restored teacher/review/publication records remain unchanged

#### Scenario: Concurrent claim of an expired lease
- **GIVEN** a processing task has an expired lease and retry time is due
- **WHEN** multiple workers concurrently try to claim that task
- **THEN** exactly one receives the new lease, attempts increases once, and all other workers report busy without changing the new lease

#### Scenario: Completion transaction rolls back on task-state failure
- **GIVEN** a valid processing lease
- **WHEN** the pending-review document insert succeeds but the task completion update fails
- **THEN** neither the document insert nor the succeeded state is committed and the lease remains recoverable

#### Scenario: Retry transaction rolls back when outbox insertion fails
- **GIVEN** a valid processing lease and a retryable extraction failure
- **WHEN** the task is changed toward pending but the retry outbox insert fails
- **THEN** the task remains processing with its lease and no retry outbox is committed

#### Scenario: Permanent failure does not schedule retry
- **GIVEN** a valid processing lease and a permanent failure
- **WHEN** failure is stored
- **THEN** the task becomes failed, the lease is cleared, and no retry outbox is inserted

### Requirement: Authorized asynchronous submission and status
The API SHALL persist an original and task/outbox before accepting work, SHALL restrict status to the authenticated owning teacher, and SHALL preserve originals on uncertain commits. It SHALL remain disabled unless explicitly configured.

#### Scenario: New or replayed upload
- **WHEN** an active teacher submits a valid original with an idempotency key
- **THEN** the API returns202/ACCEPTED after durable insertion or verified replay without doing OCR or broker I/O

#### Scenario: Cross-mode key conflict
- **WHEN** synchronous and asynchronous requests reuse one teacher/key
- **THEN** only one mode may reserve that key and the other receives409 without overwriting originals

#### Scenario: Unknown commit
- **WHEN** task persistence fails or its outcome is unknown
- **THEN** the original remains and acceptance requires a matching persisted task with an intact original, otherwise503

#### Scenario: Status ownership and privacy
- **WHEN** a teacher requests another teacher's task or a missing task
- **THEN** both return404 and no private task metadata is disclosed

#### Scenario: Disabled mode
- **WHEN** async mode is absent or false
- **THEN** the new routes are not registered and synchronous upload behavior is retained

### Requirement: Teacher page follows asynchronous task lifecycle
The teacher page SHALL upload to extraction-tasks, display queued/processing/failure states and open review only after a valid succeeded task. It SHALL preserve the key on uncertain upload retries, create a new key only for explicit terminal-failure resubmission or changed input, and stop stale polling on identity/input/task changes or unmount.

#### Scenario: Waiting and status connection failure
- **WHEN** an accepted task is pending or processing
- **THEN** the page polls no faster than every2seconds, pauses after60polls or a status request failure, and offers status retry without uploading again

#### Scenario: Extraction failure and retry
- **WHEN** a task reaches failed
- **THEN** the page displays a safe explanation and offers explicit new-task resubmission only if the original selection remains available, without automatic retry loops

#### Scenario: Success and review-load retry
- **WHEN** a valid task reports succeeded
- **THEN** the page loads its document for review; review-read failure offers reading again without reposting the file

#### Scenario: Stale response or expired login
- **WHEN** the user changes input/task, unmounts, or receives401/403
- **THEN** old responses cannot restore private task/review content and active polling stops


#### Scenario: Independent worker crashes after claiming a task
- **GIVEN** a durable extraction delivery and original are persisted and an independent worker has acquired a lease
- **WHEN** the worker process is forcibly terminated before it persists a terminal result or acknowledges the delivery
- **THEN** RabbitMQ redelivers the same message; after the lease expires, a replacement worker claims it with a new lease, verifies the intact original, and persists exactly one result before acknowledgement

#### Scenario: Asynchronous submit loses commit confirmation
- **GIVEN** a teacher original is staged and the task/outbox transaction is sent to the isolated MySQL service
- **WHEN** the COMMIT request is dropped before reaching MySQL
- **THEN** the API does not accept work, the task and outbox are absent, and the staged original remains available for later reconciliation

#### Scenario: Asynchronous submit commit succeeds but confirmation is lost
- **GIVEN** the original, task and outbox are committed together and the original bytes match the task metadata
- **WHEN** the server commits but the connection closes before the client receives the COMMIT response
- **THEN** the API resolves the idempotency key from durable MySQL state, returns the same accepted task without a duplicate task/outbox, and preserves the original
