# student-functional-foundation Specification

## Purpose
Provide a coherent student-facing path for admissions information search, background positioning, and graduate recommendation volunteer simulation, with teacher-controlled evidence and bounded AI components.

## ADDED Requirements

### Requirement: Three student areas
The system SHALL present exactly three student primary areas: information search, background positioning, and graduate recommendation volunteer simulation. Profile entry and personal reports SHALL be part of positioning rather than a separate primary area.

#### Scenario: Student navigation
- **WHEN** a visitor or student opens the student portal
- **THEN** the primary navigation contains information search, background positioning, and volunteer simulation only

#### Scenario: Manual profile entry
- **WHEN** a student submits background information
- **THEN** the student manually enters a bounded institution, grade, major, achievement/rank summary, and optional experience/preference text in the platform; the system does not accept resume PDF/DOCX import

The initial profile field bounds SHALL be institution 1–120 characters, grade 1–8, major 1–120, achievement/rank summary 1–300, up to eight experience entries of 1–300 each, and up to eight preference entries of 1–120 each. The profile request body SHALL be limited to 16 KiB.

#### Scenario: Restore the student's latest positioning
- **GIVEN** an authenticated student has previously submitted a profile and positioning report
- **WHEN** the student requests to restore their latest positioning state
- **THEN** the system returns only that student's latest profile and latest report summary with its estimate caveat; teacher-only evidence status and mappings are omitted
- **AND** a student with no saved profile receives a non-disclosing not-found response

#### Scenario: Retry positioning after a saved profile
- **GIVEN** a student's profile save succeeded but report generation failed
- **WHEN** the student retries positioning
- **THEN** the system generates a report from the already saved latest profile without submitting another profile version
- **AND** the page states that the profile is saved and positions the retry as report generation

#### Scenario: Clear private student state when identity changes
- **GIVEN** a student has loaded a private profile or positioning result in the browser
- **WHEN** the account logs out, is deleted, changes password, or a different identity signs in
- **THEN** the previous profile, result, pending report key, and stale request responses are cleared from the page
- **AND** no earlier response can restore the previous student's private content

### Requirement: Evidence-backed positioning
The system SHALL produce institution/program and mentor matches from the student's submitted profile, the user-provided internal outcomes database when available, approved program facts, and attributed external retrieval evidence. It SHALL label “冲 / 稳 / 保” as an estimate with the exact user-approved caveat: “仅代表大体区间，具体去向还需考量个人能力等其他因素，仅作参考”.

#### Scenario: Supported estimated range
- **GIVEN** the profile and approved comparison evidence satisfy the versioned matching contract
- **WHEN** positioning is generated
- **THEN** the result shows the estimated range, matched institution/program or mentor, evidence references, and the caveat

#### Scenario: Limited comparison evidence
- **GIVEN** the evidence has low coverage or few comparable cases
- **WHEN** positioning is generated
- **THEN** the student still receives a broad, clearly caveated estimate while the teacher view records coverage, sources, and the reason confidence is limited

#### Scenario: Evidence source types
- **WHEN** positioning combines the internal outcomes database with external search results
- **THEN** each evidence item retains its source type and provenance; official school pages support official program facts, while personal public-account cases and organization promotions remain attributed anecdotal outcome signals

### Requirement: Bounded positioning tools and workflows
The system SHALL use positioning Skills and a positioning Agent only within the positioning flow. MCP tools SHALL expose bounded business operations and enforce server-side identity, role, ownership, and query limits; they SHALL NOT provide arbitrary SQL or publication side effects.

#### Scenario: Positioning tool authorization
- **WHEN** a student Agent requests profile, approved program, mentor, or evidence data
- **THEN** the server returns only the current student's profile and approved public evidence allowed for that student

#### Scenario: Tool cannot publish
- **WHEN** a positioning Agent attempts to publish, withdraw, edit, or delete teacher-managed data
- **THEN** the tool is unavailable or rejected and no mutation occurs

#### Scenario: Model configuration missing
- **GIVEN** provider/model version, input policy, timeout/retry limits, and budget caps are not configured
- **WHEN** a positioning flow is requested
- **THEN** the system does not call an external model and returns the configured unavailable or evidence-only result

### Requirement: Published information search
Student information search SHALL read only teacher-approved published records and preserve a direct source link and source locator for each result. The retrieval workflow SHALL not require an Agent or MCP call.

#### Scenario: Search published notice
- **WHEN** a student searches by school, department, program, or date
- **THEN** results include only published records with source details and exclude drafts, withdrawn revisions, and restricted source content

### Requirement: Teacher-managed evidence
Teachers SHALL maintain institution, college, program, mentor, notice, and knowledge records; verify source evidence; edit candidate copy; and explicitly approve, publish, or withdraw revisions. Authorized teachers SHALL also be able to inspect positioning evidence coverage and the student's related interaction history. A collection or extraction result SHALL NOT publish itself.

#### Scenario: Review before publication
- **WHEN** a source candidate or extracted document is submitted for review
- **THEN** it remains invisible to students until a teacher approves and explicitly publishes a revision

#### Scenario: Teacher inspects positioning details
- **WHEN** an authorized teacher opens a student's positioning record
- **THEN** the teacher can inspect the input profile, internal and external evidence references, coverage details, and related interaction history; another student's data remains inaccessible

#### Scenario: Student cannot read teacher interaction history
- **WHEN** a student or anonymous caller requests teacher interaction history
- **THEN** the system denies the request and returns no interaction data

#### Scenario: Teacher reviews saved plans
- **WHEN** an authorized teacher lists student volunteer plans
- **THEN** the service returns at most 20 latest plan versions in a stable order; students and anonymous callers cannot read the teacher list

#### Scenario: Daily official-source target remains gated
- **GIVEN** the intended schedule is daily at 12:00 Asia/Shanghai
- **AND** an exact source URL or its access, reuse, or retention policy is not approved
- **WHEN** the schedule is due
- **THEN** that source is skipped and no collection success is claimed

### Requirement: Student interaction history record
The initial interaction history SHALL record successful creation of a profile version, positioning report, or volunteer-plan version, and successful direct information searches by authenticated students. Profile/report/plan events SHALL contain the owning student, event type, related record identifier, version, and server timestamp, and SHALL share a transaction with the business record.

#### Scenario: Teacher reads bounded interaction history
- **GIVEN** a teacher is authenticated
- **WHEN** the teacher requests recent history or the history for one student
- **THEN** the system returns at most the latest 100 profile-save, positioning-generation, plan-save, and authenticated direct-search events in stable time order, without raw user content

#### Scenario: Interaction history follows account lifecycle
- **GIVEN** a student account and associated interaction events exist
- **WHEN** the student account is deleted
- **THEN** associated event rows are deleted through the account foreign key

### Requirement: Search event privacy
Search events SHALL contain only the owning student, event type, server timestamp, and current-page result count from 0 to 20; they SHALL require an idempotency key and SHALL NOT store the query, filters, result text, clicked items, or external retrieval query. Search events SHALL NOT have a business record identifier or version. Anonymous searches SHALL remain available without student attribution. Account deletion SHALL cascade to these events.

#### Scenario: Authenticated direct-search metadata
- **GIVEN** an authenticated student completes a direct information search
- **WHEN** the search result page is returned
- **THEN** the system records the server timestamp and current-page result count for the student, while omitting query and filter content

#### Scenario: Anonymous direct search
- **GIVEN** a visitor is not authenticated as a student
- **WHEN** the visitor completes a direct information search
- **THEN** the search results remain available and no student interaction event is created

### Requirement: Pre-submission access disclosure
The student pages that collect these actions SHALL disclose before submission which saved records and event metadata authorized teachers can inspect.

#### Scenario: Student sees teacher-access notice
- **WHEN** a student opens information search, background positioning, or volunteer simulation before submitting an action
- **THEN** the page explains that authorized teachers can inspect submitted profile, positioning results, saved volunteer plans, and the time/type/version of saved actions; for authenticated direct search, it also explains that the time and current-page result count are recorded, query/filter text is not saved, and deleting the account deletes associated history

### Requirement: Volunteer plan editing
Students SHALL be able to create, read, and revise an ordered volunteer plan containing 1–8 choices with institution (1–80 characters), optional college (0–80), and program (1–120). The latest plan version SHALL be private to its owning student, versioned in MySQL, and idempotent by student and request key.

#### Scenario: Build and inspect a volunteer plan
- **WHEN** a student adds, reorders, or removes program choices and requests a check
- **THEN** the system saves or displays the plan under that student and returns per-choice checks linked to the approved program evidence

#### Scenario: Save and replay a plan
- **GIVEN** a student submits a valid plan with an idempotency key
- **WHEN** the same key and content is repeated
- **THEN** the original plan version is returned; reusing the key with different content returns HTTP 409 and creates no version

#### Scenario: Retry a plan save after an uncertain response
- **GIVEN** a student submits a valid plan and the response is lost or the network fails before the client can confirm the result
- **WHEN** the student retries without changing the plan
- **THEN** the client reuses the same idempotency key so the server returns the original version without creating a duplicate
- **AND** changing any plan content before retrying uses a new idempotency key

#### Scenario: Plan ownership
- **WHEN** a student reads another student's plan or a teacher calls the student plan endpoint
- **THEN** the system returns a non-disclosing not-found response for a foreign plan or forbids the wrong role, without returning plan content

### Requirement: Volunteer choice checks
Each choice check SHALL use available internal outcome data, approved official program facts, and attributed external outcome signals. Its estimate SHALL follow the evidence and caveat requirements of the positioning capability.

#### Scenario: Plan comparison has sparse evidence
- **GIVEN** a choice has sparse official requirements or comparable outcomes
- **WHEN** the plan is checked
- **THEN** the student sees a broad caveated estimate and the teacher view shows the source coverage and review details

### Requirement: Data source of truth
MySQL SHALL remain authoritative for structured accounts, profiles, institution/program/mentor records, notices, plans, and report versions. Any Qdrant vectors SHALL be derived only from approved content and rechecked against MySQL publication status and source records before display.

#### Scenario: Vector result revalidation
- **WHEN** a vector search returns a candidate excerpt
- **THEN** the system verifies that its source revision remains approved and published before exposing it to a student
