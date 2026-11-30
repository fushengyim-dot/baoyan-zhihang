# traceable-knowledge-retrieval Specification

## Purpose
Define permission-scoped chunk indexing, keyword/vector/hybrid retrieval, evidence-backed answers, and traceable citations for approved source material.

## ADDED Requirements

### Requirement: Configured embedding gateway
The system SHALL use the configured course embedding gateway only from the backend. The selected model SHALL be `course-embedding` with a 2048-dimensional response unless an explicit versioned change updates the model and rebuilds the index. API credentials SHALL be read only from private runtime configuration and SHALL never be returned to clients or recorded in logs.

#### Scenario: Embedding configuration missing
- **GIVEN** embedding URL, model, dimension, credential, timeout, or daily token budget is missing or invalid
- **WHEN** indexing or vector search is requested
- **THEN** no external request is made and the operation returns a safe dependency-unavailable response

#### Scenario: Embedding response dimension mismatch
- **GIVEN** the gateway returns a missing, malformed, or non-2048-dimensional vector
- **WHEN** the backend validates the response
- **THEN** it rejects the vector, records the chunk as failed, preserves the source material, and writes no partial vector

### Requirement: Atomic daily embedding budget
The system SHALL reserve embedding tokens atomically against one shared MySQL ledger using the UTC calendar day before each gateway call. A request SHALL reserve a conservative upper bound derived from its UTF-8 input byte length; requests that exceed the configured daily budget SHALL not call the gateway.

#### Scenario: Concurrent requests cannot exceed the daily budget
- **GIVEN** multiple application instances reserve tokens for the same UTC day
- **WHEN** their combined committed and active reservations would exceed the configured budget
- **THEN** the database admits only reservations whose atomic total remains within budget and rejected requests make no gateway call

### Requirement: Embedding budget reconciliation
Successful responses SHALL replace the reservation with the reported token usage. Definitively rejected requests SHALL release the reservation; requests with an ambiguous network or server failure SHALL consume the reserved upper bound because the provider may have processed them. Expired reservations from interrupted calls SHALL be reclaimed before another reservation for the same UTC day. Reservation identifiers SHALL be opaque and SHALL NOT contain student identifiers or input text.

#### Scenario: Successful usage is reconciled
- **GIVEN** a request has reserved an upper bound and the gateway returns a valid usage count
- **WHEN** the response is accepted
- **THEN** the ledger removes the reservation and records the actual prompt tokens exactly once

#### Scenario: Definitive rejection and abandoned reservation
- **GIVEN** a request is rejected before provider processing or its process stops before completion
- **WHEN** failure handling runs or the reservation expires
- **THEN** its reserved amount is released exactly once without changing committed usage

#### Scenario: Ambiguous provider failure
- **GIVEN** the backend loses the response or receives a server failure after sending the request
- **WHEN** the request reaches its final attempt
- **THEN** the reserved upper bound is charged to the daily ledger so an uncertain provider-side charge cannot bypass the budget

### Requirement: Traceable scoped chunk indexing
The system SHALL preserve source text and chunk text in MySQL, and use Qdrant only for vectors and opaque identifiers. Every point ID, MySQL chunk ID, and payload `chunk_id` SHALL match. Only `ready` chunks may be retrieved. Public content SHALL be teacher-approved and published; private content SHALL be scoped to its owning student.

#### Scenario: Automatic chunking
- **GIVEN** an approved source with no explicit strategy
- **WHEN** the indexer processes its source text
- **THEN** it creates chunks using an 800-character maximum, 80-character overlap, and prefers blank-line, line-break, or sentence boundaries

#### Scenario: Explicit chunking strategy
- **GIVEN** a teacher requests `custom` or `hierarchy`
- **WHEN** chunks are rebuilt
- **THEN** custom bounds are 100–2000 characters with overlap 0–50 percent, and hierarchy mode preserves Markdown heading context before applying the automatic window to oversized sections

#### Scenario: Preprocessing preserves the original
- **GIVEN** link/email removal or whitespace folding is enabled for indexing
- **WHEN** the system creates chunks
- **THEN** preprocessing affects only indexed text, original source text remains unchanged, and offsets are identified as relative to the preprocessed text

#### Scenario: Failed embedding
- **GIVEN** a chunk embedding request times out or returns invalid data
- **WHEN** indexing records the failure
- **THEN** source and chunk text remain in MySQL, the chunk status is `failed`, and no partial vector is written

#### Scenario: Revoke or replace a published revision
- **GIVEN** a published source has ready chunks in MySQL and Qdrant
- **WHEN** a teacher withdraws or replaces that revision
- **THEN** the old revision becomes non-retrievable before it can be returned, even if Qdrant cleanup is delayed or fails

### Requirement: Separate retrieval paths
The system SHALL expose keyword, vector, and hybrid retrieval as distinct server-side paths. MySQL full-text indexing SHALL use ngram token length 2. Similarity below 0.35 SHALL be discarded. Hybrid ranking SHALL use reciprocal-rank fusion with `k=60`; a missing path contributes no score.

#### Scenario: Keyword path does not call embedding services
- **GIVEN** the exact query terms exist in a ready chunk
- **WHEN** keyword mode is requested
- **THEN** MySQL full-text results are returned without an embedding request or Qdrant access

#### Scenario: Vector path matches paraphrases
- **GIVEN** an approved ready chunk and a semantically related query
- **WHEN** vector mode is requested
- **THEN** the query is embedded, Qdrant is filtered by the authenticated scope, and returned IDs are resolved to MySQL text

#### Scenario: Hybrid ranking
- **GIVEN** keyword and vector paths return overlapping or distinct candidates
- **WHEN** hybrid mode is requested
- **THEN** each path is independently scoped and filtered before RRF ranking, and a missing path does not receive an artificial score

#### Scenario: Qdrant unavailable
- **GIVEN** Qdrant is unavailable
- **WHEN** keyword, vector, or hybrid mode is requested
- **THEN** keyword mode can return its MySQL results while vector and hybrid modes return HTTP 503 without invented similarity scores

### Requirement: Student-owned retrieval scope
The system SHALL derive private retrieval scope from the authenticated student in the server request context. The product SHALL NOT require class membership. A client-supplied student, owner, or class identifier SHALL NOT change the scope. A student's private chunks SHALL not be visible to another student; published public chunks remain available to all users according to their publication state.

#### Scenario: Ignore forged owner identifier
- **GIVEN** student A is authenticated and student B owns a private chunk
- **WHEN** A requests search while supplying B's identifier in the body or headers
- **THEN** results are scoped to A and published public content; B's private chunk is absent

#### Scenario: Qdrant and MySQL both enforce ownership
- **GIVEN** a vector candidate is returned for a private chunk
- **WHEN** the backend resolves its ID
- **THEN** Qdrant filtering and MySQL revalidation both use the authenticated owner scope and current publication/revision state

#### Scenario: Foreign search has no existence signal
- **GIVEN** only student B's private content matches a query from student A
- **WHEN** A searches
- **THEN** HTTP 200 returns an empty hit list; opening a specifically named foreign object returns 404

### Requirement: Evidence-gated answers
The system SHALL retrieve the top four hybrid chunks before generating an answer. It SHALL not call the chat gateway when no acceptable evidence exists. Answers with evidence SHALL include citations whose numbered order maps exactly to the returned source list.

#### Scenario: No evidence
- **GIVEN** no ready authorized chunk reaches the retrieval threshold
- **WHEN** an authenticated user asks a question
- **THEN** the system returns a fixed no-evidence response with an empty citation list and makes no chat request

#### Scenario: Cited answer
- **GIVEN** one or more authorized chunks are retrieved
- **WHEN** the configured chat model answers
- **THEN** only the current question and retrieved allowed excerpts are sent, and each citation number maps to its source title, URL, chunk sequence, and locator

### Requirement: Retrieval evidence
The system SHALL retain reproducible verification evidence for the three course acceptance criteria without storing API credentials or real student content.

#### Scenario: Acceptance evidence
- **GIVEN** the retrieval scenarios are executed
- **WHEN** evidence is recorded
- **THEN** it includes request/response samples, MySQL chunk and Qdrant vector counts, keyword behavior with Qdrant stopped, scope-isolation results, no-evidence chat call count, and citation ordering
