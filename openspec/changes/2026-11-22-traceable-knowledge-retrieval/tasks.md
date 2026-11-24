## 1. Contract and runtime configuration
- [x] 1.1 Record the official Lesson 4 acceptance criteria and the user's per-student ownership decision.
- [x] 1.2 Verify the course gateway's embedding model, vector dimension, endpoint shape, and one synthetic request; keep credentials out of the repository.
- [x] 1.3 Resolve which application text may be sent to the external course gateway and finalize the student-facing privacy notice.
- [x] 1.4 Add opt-in backend configuration for the gateway, model, dimension, timeout, retry ceiling, and daily token budget; missing settings must not call externally.
- [x] 1.5 Add a shared atomic daily token ledger with reservation, commit, release, expiry recovery, and concurrent-budget tests before wiring any embedding call.
- [x] 1.6 Add the backend embedding adapter and local HTTP substitute tests; do not enable private student text until its policy is approved.

## 2. Chunk data and index lifecycle
- [x] 2.1 Add an additive, replay-safe MySQL migration for normalized chunks, source revisions, owner/public scope, and index status.
- [x] 2.2 Implement auto/custom/hierarchy chunking, preprocessing, character locators, ngram full-text index, and token length 2.
- [x] 2.3 Implement validated 2048-dimensional embeddings and Qdrant cosine collection without host port exposure or text payloads.
- [x] 2.4 Connect approved teacher source revisions to chunk indexing, retry, withdrawal, and rebuild without losing originals.
- [x] 2.5 Test migration replay, indexing failure preservation, model dimension failure, and stale-vector rejection.

## 3. Scoped retrieval and answers
- [x] 3.1 Implement keyword, vector, and hybrid retrieval with threshold 0.35, RRF k=60, and honest 503 behavior.
- [x] 3.2 Derive private scope from authenticated student identity and recheck owner/publication/revision at MySQL read time.
- [ ] 3.3 Implement top-four evidence-gated answers and citations; no evidence must skip the chat gateway.
- [ ] 3.4 Add API, MySQL, Qdrant, and browser scenarios for three retrieval paths, forged identity, foreign-data invisibility, citations, and failure states.
- [x] 3.5 Record reproducible evidence in `docs/reviews/review-20261124-knowledge-retrieval.md` (MySQL/Qdrant real run, chunk and point counts, failure paths). Browser scenarios and the citation-ordered answer still belong to Lesson 5.
