## 1. Contract approval and data boundary
- [ ] 1.1 Confirm category values, source URL requirement, school/college/program/direction scope fields, aliases and maximum lengths with the product owner.
- [ ] 1.2 Freeze fuzzy-match strategy using representative examples; define evaluation set and evidence quality review without claiming exhaustive coverage.
- [ ] 1.3 Freeze the source record, snapshot retention, permissions, source allowlist, date semantics, sort/cursor and version contracts; retain the confirmed daily 12:00 Asia/Shanghai target cadence.
- [ ] 1.3a Verify each exact official URL for the ten-school pilot; keep unverified entries disabled. Third-party sources are discovery leads only.
- [ ] 1.3b Approve the permitted access basis, reuse/licensing treatment, and raw-snapshot retention duration before enabling collection.
- [ ] 1.4 Select the server-side identity source and complete the single privacy notice/lifecycle rules before real private data is introduced.

## 2. Source intake and teacher curation
- [ ] 2.1 Implement the platform's own daily collection adapter and scheduler only after each source URL, access basis, reuse treatment and retention rule is approved. Target cadence is 12:00 Asia/Shanghai; the requested 2026-11-20 start date does not assert an active task.
- [ ] 2.2 Store provenance snapshots, content fingerprints, retrieval times and excerpt locators; test restricted and failed sources without bypassing controls.
- [ ] 2.3 Extract multiple candidate items while preserving source lineage; surface duplicates, stale items and conflicts for review.
- [ ] 2.4 Implement teacher edit/reject/approve, immutable revisions, explicit publish/withdraw and atomic public pointer changes.
- [ ] 2.5 Test stale revisions, idempotent replay, failed refresh preserving the public revision and cross-role denial.

- [ ] 2.6 Integrate authenticated teacher PDF/DOCX upload, private storage and provenance.
- [ ] 2.7 Integrate extraction, review and publication while preventing unreviewed public access.
- [ ] 2.8 Verify local OCR limits, authorization, failure recovery and source-document deletion.

## 3. Public and teacher search
- [ ] 3.1 Implement anonymous public home/list/detail and faculty-level fuzzy search over approved public names, aliases and information text.
- [ ] 3.2 Keep student/public response fields separate from teacher evidence candidates and internal source metadata.
- [ ] 3.3 Implement teacher cross-institution direct and cross-disciplinary candidate search with rationale, provenance and review/conflict state.
- [ ] 3.4 Implement typed inclusive date filters, deterministic relevance/date sort and cursor pagination.
- [ ] 3.5 Test anonymous success, unpublished invisibility, invalid queries, null dates, empty results, public storage failure, source link failure and non-exhaustive-result wording.

## 4. Follow-on UI and verification
- [ ] 4.1 Implement evidence-backed positioning estimates and the exact student caveat specified in `2026-11-20-student-functional-foundation`; no unsupported tier assignment.
- [ ] 4.2 Deferred until all other product work and course acceptance tasks are complete; then review consultation scope and privacy before implementation.
- [ ] 4.3 Implement one discoverable privacy notice and teacher access to submitted student files without per-submission approval UI.
- [ ] 4.4 Implement volunteer simulation from approved program records; confirm any original course reference flow before finalizing tier-calculation behavior.
- [ ] 4.5 Run applicable project verification, browser checks and public/internal boundary review on the same revision before archiving.

## Initial S1 implementation slice (does not close the remaining capability work)
- [x] Owner selected the existing web client, synthetic records, and one-character typo tolerance calibrated with synthetic examples. R26 supersedes the initial student filter set/date choice below.
- [x] Add the anonymous information page at `/information` while preserving the two status routes.
- [x] Add read-only public list/detail handlers backed only by a synthetic in-memory repository; leave teacher writes and all real-source ingestion out of this slice.
- [x] Implement field filters, inclusive source-publication-date bounds, stable relevance ordering, cursor pagination, loading/empty/error/detail states and clear/back navigation.
- [x] Add automated cases for exact, alias, substring, one-edit typo and negative queries; date boundaries, invalid input, repository failure, pagination and read endpoint access/default deny.
- [x] Run applicable project checks and record the exact revision and results; broader T2/source collection and remaining 4-field date contract stay open.

## R26 institution-first student search amendment
- [x] Confirm institution directory first, retain direct search, cascade college choices by institution, and remove program/direction/keyword from student search.
- [x] Confirm estimated admissions-information publication date range; keep it separate from source publication date and event date, mark as an estimate.
- [x] Add a synthetic public institution directory list/detail repository and read-only API, including fictional application-entry URLs.
- [x] Make the institution directory the default information-search view; add school-specific detail and retain direct search as a separate view.
- [x] Add institution suggestions and school-to-college cascading selection; remove student program/direction/keyword filters.
- [x] Replace student source-publication date filter with inclusive estimated-publication date range.
- [x] Add tests for institution list/detail, cascade filtering, aliases, estimate date bounds/null handling and direct-search compatibility; run all project checks and browser checks on the same revision.

## R27 estimated-publication calendar
- [x] Confirm the calendar uses expected publication dates, not source publication or event dates.
- [x] Add a read-only month API that groups all public information entries by expected date and includes school, college, title and registration link.
- [x] Add a month calendar view with previous/next navigation, marked dates, selected-day results and an empty-day state.
- [x] Test valid/invalid months, multiple schools on one date, missing dates, read failures and browser month/day/link behavior.
- [x] Run all project checks, strict OpenSpec validation and browser checks on the same revision; update task and handoff records.

## T2 synthetic teacher review and publication design
- [x] Limit the first T2 design to a fixed fictional candidate set; exclude real source collection, authentication-provider integration and production data.
- [x] Define immutable revision snapshots, one active draft pointer, one published pointer, atomic publish/withdraw behavior and auditable actor/time events.
- [x] Define server-side role gates, proposed management routes, response/error behavior, replay handling and public DTO isolation.
- [x] Add scenarios for synthetic candidate rejection/conversion, unpublished invisibility, teacher-only preview, invalid publish, old-public-revision continuity, stale writes, authorization, withdrawal across all public views and storage failure.
- [ ] Obtain owner decisions on second-person approval, teacher data scope, taxonomy/source field requirements and evidence retention before implementation.
- [ ] Select trusted teacher identity and account provisioning before enabling management endpoints.
- [ ] Implement the approved T2 slice, then run mapped API/UI/security checks on one revision; do not treat this design validation as implementation acceptance.
