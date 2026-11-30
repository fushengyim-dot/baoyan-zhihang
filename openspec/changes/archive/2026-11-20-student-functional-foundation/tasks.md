## 1. Product contract and evidence
- [ ] 1.1 Map teacher's first-six-lesson requirements to the three student areas and teacher management; original lesson-by-lesson requirements remain pending.
- [ ] 1.2 Confirm simulation fields and tier calibration method from original course material and the user-provided internal outcomes database once available.
- [x] 1.3 Define profile, institution/program/mentor, notice, plan, report, and initial teacher-visible interaction-event data contracts before adding migrations.
- [ ] 1.4 Approve model provider/version, input allowlist, timeouts, retries, cost caps, and failure behavior before enabling external model calls.
- [ ] 1.5 Verify official URLs, access basis, reuse treatment, and snapshot retention before enabling any collection source.
- [x] 1.6 Align the earlier synthetic positioning contract with the approved student/teacher evidence boundary: keep evidence status for teachers and show students the broad estimate copy plus the exact caveat.

## 2. Student and teacher workflows
- [x] 2.1 Change student primary navigation to information search, background positioning, and volunteer simulation; remove the separate personal-center primary area.
- [x] 2.2a Keep profile entry as bounded manual text/number fields; do not add resume import.
- [ ] 2.2b Enter experiences and preferences one per line; preserve over-limit input and explain bounds before submission. (Implementation and regression test added; execution pending.)
- [ ] 2.2c Let a student manually restore only their latest submitted profile and sanitized positioning summary after returning to the page. (API, role checks, student projection, and explicit page action added; regression execution pending.)
- [ ] 2.2d Preserve a successful profile save when report generation fails, and let the student retry report generation without saving a duplicate profile version. (UI state handling and an idempotency-key regression case added; execution pending.)
- [ ] 2.2 Add institution/program and mentor positioning using internal outcomes plus attributed external retrieval, with the exact estimate caveat and teacher-only evidence coverage.
- [ ] 2.3 Implement private volunteer-plan create/edit/reorder/check flow against internal outcomes, approved official requirements, and attributed external signals.
- [ ] 2.3b Reuse the same client idempotency key when retrying an unchanged plan after an uncertain response; issue a new key when plan contents change. (Implementation and regression case added; React execution pending.)
- [ ] 2.4 Add bounded MCP tools and positioning Skills/Agent orchestration; deny arbitrary SQL and all publishing mutations. Current code now has a versioned local `background-evidence` Skill coordinated by `PositioningAgent`; its behavior tests are added but unexecuted. MCP transport/tool registry, real outcomes evidence, and calibrated matching are not implemented.
- [ ] 2.5 Implement teacher catalog and candidate review/publish workflow for institution/program/mentor/notice/knowledge records.
- [ ] 2.6 Implement the platform's own daily official-source collector only after each source gate passes; default disabled.
- [x] 2.3a Persist an ordered student plan with versioning, ownership checks, bounded fields, idempotent replay, and a teacher-only latest-plan list.
- [x] 2.7a Define the initial event set and disclose saved records/action metadata to students before submission.
- [x] 2.7 Add the initial teacher-visible action history for profile saves, positioning reports, and plan saves, with role checks and bounded reads.
- [ ] 2.7b Record only authenticated students' successful direct-search timestamps and returned-page counts; disclose it, omit query/filter text, and keep anonymous search untracked. (Implementation added; verification pending.)
- [ ] 2.8 Add teacher-visible positioning evidence coverage, provenance, and internal-dataset diagnostics.
- [ ] 2.8a Add a teacher-only page section for bounded submitted profiles and their existing positioning report/evidence references; label current fixture evidence as synthetic and do not present a real coverage rate or tier.

## 3. Persistence, security, and verification
- [x] 3.1 Reconcile `docs/standards/data.md` with existing account, profile, report, document-review, and extraction migrations.
- [x] 3.2 Add additive migration 009 after defining event data, ownership, and account-deletion semantics.
- [ ] 3.2b Extend the not-yet-applied migration 009 contract for idempotent search-event metadata; keep search-only fields nullable and preserve the account-delete cascade. (Migration and service wiring added; verification pending.)
- [ ] 3.3 Verify authenticated ownership, teacher/student role boundaries, idempotency, publication visibility, evidence lineage, and model/tool failure paths.
- [ ] 3.4 Run applicable project verification on the exact implementation revision and record what could not run.
- [ ] 3.5 Review student and teacher pages, narrow layouts, keyboard operation, loading, empty, error, and recovery states.
- [ ] 3.5a Cover the teacher positioning-detail loading, empty, failure, and role-denial states with UI checks.
- [ ] 3.6 Clear browser-held student profile/report state and reject stale responses on logout, account deletion, password revocation, or identity switch. (UI reset/version guards and regression cases added; React-dependent execution pending.)
