## 1. Dependency and contract
- [ ] 1.1 Verify official SDK v1.8.0 license and all resolved transitive dependency licenses; update `go.mod`, `go.sum`, and `docs/dependencies.md` from the upstream module metadata.
- [ ] 1.2 Add bounded MCP server/client contracts and positioning-only tool schemas; keep actor outside tool arguments.
- [ ] 1.3 Confirm SDK/session lifecycle, request-size/result-count limits, cancellation, and privacy-safe logging.

## 2. Positioning tools and Agent
- [ ] 2.1 Implement `get_own_profile`, `search_published_catalog`, and `get_approved_positioning_evidence` using existing service/repository interfaces.
- [ ] 2.2 Make `PositioningAgent` discover and call only registered tools before running versioned Skills.
- [ ] 2.3 Return bounded errors and close each in-memory MCP session after one positioning run.

## 3. Security and verification
- [ ] 3.1 Cover deterministic discovery, role denial, cross-account isolation, forbidden tools, query bounds, provenance, cancellation, and no session reuse.
- [ ] 3.2 Run Go formatting, tests, vet, dependency/security scan, strict OpenSpec, and architecture check on the exact implementation.
- [ ] 3.3 Verify no network listener or external service was added; inspect logs for sensitive-data leakage.
- [ ] 3.4 Complete authenticated browser positioning flow when the local runtime is available.
