# Design

## Scope
This change defines public information discovery and teacher curation: anonymous visitors and students can search/read published information; teachers can review synthetic candidates and explicitly publish approved revisions. The T2 slice is design-only and uses synthetic source fixtures. It does not fetch real websites, connect an authentication provider, or implement code. Student profiles and teacher workspaces remain protected. Positioning and simulation notes below are future design alignment only; no implementation is claimed.

## Roles and access
- **Anonymous:** read only currently published public-information list/detail. No upload, profile, personal result, consultation, teacher management or internal-knowledge access.
- **Student:** same public information reads, plus only their own private submissions/results after authentication. No teacher management or internal knowledge.
- **Teacher:** authenticated management of information and authorized access to student records/internal knowledge according to separately defined permissions.

Identity and role are resolved server-side. Public reads do not require a session. Private endpoints without an identity return 401 UNAUTHORIZED; an authenticated but disallowed role returns 403 FORBIDDEN; another student's resource returns 404 NOT_FOUND. Every handler checks authorization before reading/writing protected storage. Client-side visibility is not an access control. Login protocol, enrollment and password recovery are outside this change.

## Proposed record contract
These are explicit design recommendations for the first implementation, not claims that the owner has confirmed every value or constraint. Category taxonomy, whether a source URL must be mandatory, field limits and similarity rules remain review items. Empty scope arrays mean broad coverage; this avoids fabricating specific college/program values.

| Field | Type and rule | Required / visibility |
|---|---|---|
| `id` | UUID | System generated; public for published records |
| `institution_name` | trimmed UTF-8 string, 1–160 Unicode code points | Required; public |
| `college_names` | array of 0–20 trimmed UTF-8 strings, each 1–160 code points | Required array; empty means institution-wide information; public |
| `program_names` | array of 0–20 trimmed UTF-8 strings, each 1–120 code points | Required array; empty means no program restriction; public |
| `direction_names` | array of 0–20 trimmed UTF-8 strings, each 1–120 code points | Required array; empty means no narrower direction label; public |
| `college_aliases`, `direction_aliases` | arrays of 0–50 trimmed UTF-8 strings, each 1–120 code points | Optional; public search index only after review |
| `category` | enum, 1–32 ASCII chars; proposed values `program_overview`, `application`, `assessment`, `result`, `other` | Required; public; proposed taxonomy needs owner confirmation |
| `title` | trimmed UTF-8 string, 1–160 Unicode code points | Required; public |
| `body` | plain text, 1–20,000 Unicode code points; no raw HTML | Required; public |
| `source_title` | trimmed UTF-8 string, 1–200 code points | Optional; public when present |
| `source_url` | absolute HTTPS URL, 1–2,048 chars; reject credentials and unsupported schemes | Proposed required field; owner confirmation pending |
| `public_match_summary` | trimmed UTF-8 string, 1–240 code points | Optional; public-facing short match explanation, only published after review |
| `source_published_on` | Gregorian date `YYYY-MM-DD` | Nullable; date the source says the information was published |
| `application_deadline_on` | Gregorian date `YYYY-MM-DD` | Nullable; deadline date, not publication date |
| `event_start_on`, `event_end_on` | Gregorian dates `YYYY-MM-DD` | Independently nullable; when both are present, start must be <= end |
| `status` | `draft` / `published` / `withdrawn` | System controlled; public output only ever implies `published`, management-only otherwise |
| `revision` | positive integer, starts at 1, monotonic per record | System controlled; public detail may expose revision |
| `published_at` | UTC RFC3339 timestamp | System assigned on each successful publish; public |
| `withdrawn_at` | UTC RFC3339 timestamp or null | System assigned at withdrawal; management-only |
| `internal_note` | trimmed UTF-8 string, 0–4,000 code points | Optional; teacher-only, never in public DTO/log |
| `created_by`, `published_by`, `withdrawn_by` | authenticated teacher UUID, nullable only before the corresponding action | Management/audit-only; never public |
| `created_at`, `updated_at` | UTC RFC3339 timestamps | System assigned; `updated_at` management-only |

All string lengths count Unicode code points after trimming. Reject malformed UTF-8, empty required values, unsupported enum values, overlong fields, invalid calendar dates, reversed event intervals before persistence. No implicit timezone conversion applies to date-only fields. Timestamps are UTC and serialize with `Z`.

## Date search contract
`date_field` is required whenever `date_from` or `date_to` is supplied. Allowed fields are `source_published_on`, `application_deadline_on`, `event_start_on`, and `event_end_on`. Bounds use inclusive calendar-day comparison (`>= date_from`, `<= date_to`); a missing bound is unbounded. Missing/null values do not match a date-filtered query. If both bounds exist and `date_from > date_to`, return 400. The filter never silently switches between deadline, event and source publication dates. `published_at` is an audit timestamp and is not the default business-date filter.

## Query, order and pagination
- `institution`, `college`, `program` and `direction` are optional query terms after trimming and Unicode NFC normalization. Student public search accepts fuzzy terms against institution/college/program/direction names, reviewed aliases, title and body, with best-match sorting; a school-wide record can match a program query if its scope is broad. `keyword` is optional, 1–80 Unicode code points after trimming and searched as a literal term. Matching order (proposed) is normalized exact name, reviewed exact alias, prefix/token match, then fuzzy similarity. Similarity threshold is not fixed until representative sample review. Public results expose matched public terms and a short approved summary only. Results do not claim exhaustive institutional coverage. No filter means all currently published records, never all statuses.
- Date parameters: `date_field`, optional `date_from`, optional `date_to`; invalid combinations fail with 400.
- Sort allowlist: `relevance` (default when a search term exists, then `published_at desc`, then `id asc`), `published_at_desc` (default without a term, then `id asc`), `published_at_asc`, `title_asc` (then `id asc`). No arbitrary SQL/order expression.
- Cursor pagination only: default page size 20, allowed 1–100. The opaque cursor binds normalized filters, sort, last sort key and a 15-minute expiry; changing filters/sort with an old cursor returns 400. New publications after a page cursor are not inserted into later pages of that traversal; withdrawn records are excluded on every page. Refreshing the search starts a new traversal. This avoids offset drift while keeping withdrawals effective.
- Empty results return 200 with an empty array and no cursor. Student and anonymous list responses share the same explicit public DTO.


## Faculty search and evidence model

Student public search is faculty-oriented and fuzzy. Index fields are institution, college, program, direction, reviewed aliases, published title and public body. The proposed ranking is name exact → reviewed alias exact → prefix/token overlap → fuzzy similarity, with publication time and ID tie-breakers. The exact algorithm and threshold remain recommendations pending representative evaluation; no result implies that every relevant faculty has been indexed. Student fields include institution/college/direction, public information, matched public term, approved short explanation and public source link.

Teacher search may cross institutions and disciplines. A result is a candidate association with a typed relation (`direct` or `cross-disciplinary`), query term, matched name/alias, rationale (1–1,000 code points), source references, evidence excerpt/locator, source timestamps, conflict state, review state and reviewer. A proposed logical association record has UUID, institution, college, subject terms (1–30), aliases (0–100), relation type, rationale, 1–20 source references, status (`candidate`, `reviewed`, `published`, `withdrawn`) and verification actor/time. Evidence excerpt is limited to 1,000 code points and retains a locator into the source snapshot. Do not assign a numerical confidence unless it is empirically calibrated; show evidence and review state instead. Missing evidence means no asserted cross-disciplinary relationship. Teacher results are candidates and do not claim exhaustive coverage.

## Network source intake and curation

The platform's own source-intake workflow is scheduled collection → official-page verification → source snapshot and metadata → concise candidate draft → duplicate, correction and conflict checks → teacher review → explicit publish or withdraw. One source may produce multiple candidate items/categories; each derived field/claim keeps an official source reference and source-text locator. Third-party pages may only suggest a lead, never support a student-facing fact. Exact duplicates are flagged rather than silently merged; conflicting dates or claims remain visible for review. Refreshing a source creates a new snapshot and candidate revision; the currently published record remains visible until a teacher publishes the reviewed replacement. A failed update leaves the current published revision unchanged.

The intended pilot covers ten schools: Harbin Institute of Technology, Peking University, Tsinghua University, Fudan University, Shanghai Jiao Tong University, Zhejiang University, Wuhan University, Sun Yat-sen University, Sichuan University, and Xi'an Jiaotong University. Target cadence is daily at 12:00 Asia/Shanghai, with 2026-11-20 as the requested start date. This is a requirement only; no scheduler has run. Exact official URLs, permitted access basis, reuse/licensing treatment, and snapshot retention must be approved per source before enabling collection. If gates are incomplete at the requested start date, begin at the next approved scheduled noon; do not backfill missed runs.

Logical source record contract (design proposal): `source_id` UUID; `canonical_url` absolute HTTPS URL (1–2,048 chars); `title` 1–200 chars; `publisher` 1–160 chars; `fetched_at` UTC RFC3339; nullable `source_published_on` date; `content_hash` lowercase SHA-256 hex; `excerpt` 1–1,000 code points; `locator` 1–300 chars; `access_state` (`available`, `restricted`, `failed`); `snapshot_ref` points to controlled local source storage, never Git. Collection only addresses permitted public pages; restricted/authenticated content is not bypassed. The site list, schedule, adapter, raw-snapshot retention and licensing rules remain to be settled before implementation.

MCP may provide a tool interface for retrieving pages or passing source text, but its response is untrusted input and is not a quality or provenance guarantee. Store original URL, retrieval time, version/hash and evidence location independently; teacher review remains required. This change does not select a production collection connector or source schedule.

## T2 design: synthetic teacher review and publication

### Boundary
- The first T2 implementation candidate starts from a fixed set of clearly fictional source fixtures and information candidates. It does not perform network requests, import real admissions content, or treat `.invalid` links as usable sources.
- The initial fixture maps one synthetic candidate to one information record. A teacher may inspect its synthetic source metadata and excerpt, correct the public information fields, save a draft revision, preview the public representation, then explicitly publish or withdraw it. Splitting one source into multiple records remains a later source-intake decision.
- Candidate extraction, crawler scheduling, source-site allowlists, raw real-source snapshots, and their retention/licensing rules belong to a later source-intake decision. The current T2 slice does not implement those capabilities.
- The student-facing primary navigation has three sections: information search, background positioning, and graduate recommendation volunteer simulation. Profile entry and personal records belong inside positioning; teacher management remains a separate workspace.

### Record and revision model
Use a stable `information_record` identity with a nullable `draft_revision_id` and nullable `published_revision_id`. A withdrawal clears the public pointer atomically and records the withdrawal actor/time; revision history remains teacher-visible. A record is publicly available only while it has a published pointer.

The management `status` is derived as follows: `draft` when no revision has ever been published and no published pointer exists; `published` while a published pointer exists, including when a newer private draft is also present; `withdrawn` after an explicit withdrawal has cleared the pointer. A withdrawn record may have a new draft, but it stays unavailable publicly until that draft is explicitly published.

Each `information_revision` is an immutable full snapshot with `record_id`, positive monotonic `revision_number`, the public information fields, source-evidence references, creator identity, and UTC creation time. It reuses the current fields `institution_name`, `college_names`, `title`, `body`, `source_title`, `source_published_on`, `expected_publication_on`, and `registration_url`. The institution and college values must come from the current synthetic directory fixture set; T2 does not create institutions. `expected_publication_on` remains a nullable estimate, distinct from `source_published_on` and event dates. The source evidence URL and student-facing registration URL are separate fields and are fictional `.invalid` values in this slice. Exact requiredness and length limits remain owner decisions listed below.

Saving edits creates a new draft snapshot and advances `draft_revision_id`; it does not mutate an earlier snapshot. Snapshot creation, pointer advancement and the audit event are atomic. Publishing selects the current valid draft snapshot as the published pointer and records publisher identity/time. Pointer switch and publication event are atomic. If a published record is edited, the old published pointer stays active until the new draft is explicitly published. Publishing the same revision again is idempotent. A stale expected revision returns 409. There is at most one current draft and one current published pointer per record.

Each synthetic candidate has a `candidate_review` state (`pending`, `rejected`, `converted`), plus the decision actor/time and, when converted, its record ID. Reject and conversion are mutually exclusive; candidate conversion and draft creation are atomic. A rejected candidate cannot be converted in this slice. A candidate can create only one record; a valid idempotent replay returns that same record. Candidate transitions compare-and-set `pending`, so concurrent reject/convert attempts have one winner and the other returns 409.

The current synthetic institution directory is the only allowed institution/college vocabulary for this slice. Public institution details and calendar entries are projections of the current published information revision, not separately edited copies; the existing static S1 fixtures are replaced by this single publication-backed source when T2 is implemented.

Audit events are append-only and contain actor ID, action (`candidate_rejected`, `candidate_converted`, `draft_created`, `draft_saved`, `published`, `withdrawn`), target candidate/revision, UTC time, and request ID. They must not contain credentials, raw request bodies, or internal free-text notes. Public responses never expose actor IDs, draft IDs, audit events, synthetic-source internals, or teacher-only notes.

### Proposed management API boundary
All routes below are design proposals and require a server-resolved teacher identity before any protected repository access. Every write requires an `Idempotency-Key` header using the existing 1–128 ASCII letter/digit/underscore/hyphen contract:
- `GET /api/v1/teacher-information/candidates?status=pending|rejected|converted` lists only fixed synthetic review fixtures; status is an allowlisted filter.
- `POST /api/v1/teacher-information/candidates/{id}/reject` rejects a pending fixture; it requires an idempotency key and records actor/time without storing a free-text reason in the initial slice.
- `GET /api/v1/teacher-information/records` and `GET /api/v1/teacher-information/records/{id}` read teacher management views, including review state, revisions and synthetic evidence.
- `GET /api/v1/teacher-information/records/{id}/preview` returns the same field projection as a public detail but only to the authorized teacher; it does not publish or change state.
- `POST /api/v1/teacher-information/records` creates a draft from a selected synthetic candidate and requires an idempotency key; replaying the same candidate creation returns the original record.
- `PUT /api/v1/teacher-information/records/{id}/draft` appends a new immutable draft revision and requires `expected_revision` plus an idempotency key.
- `POST /api/v1/teacher-information/records/{id}/publish` publishes the current valid draft atomically and requires `expected_revision` plus an idempotency key.
- `POST /api/v1/teacher-information/records/{id}/withdraw` clears the public pointer atomically and requires `expected_revision` plus an idempotency key.

Create succeeds with 201/CREATED; reads use 200/OK; malformed or invalid fields use 400/INVALID_ARGUMENT; anonymous management requests use 401/UNAUTHORIZED; authenticated non-teachers use 403/FORBIDDEN; absent or withdrawn public details use 404/NOT_FOUND; stale revisions, terminal candidate transitions or idempotency-key conflicts use 409/CONFLICT; storage failures use 503/DEPENDENCY_UNAVAILABLE. Every write has an explicit replay rule. A repeated key with the same actor, route, expected revision and payload returns the original result; reuse for a different operation or payload returns 409. Candidate reject, candidate conversion, draft-save, publish and withdraw return the same result on a valid replay; rejected validation attempts do not persist an idempotency outcome or mutate a revision/pointer.

### Authorization and review policy proposals
- The server, not the UI, resolves identity and the `teacher` role. Authorization runs before reading candidates or records and before every write. Anonymous requests receive 401; students receive 403; neither case accesses protected storage.
- No platform login or teacher-account enrollment method is chosen here. Production implementation is blocked until a trusted identity resolver and teacher provisioning/role-removal process are selected.
- Proposed initial review model: an authenticated teacher may review and publish a revision, including a revision they created; the system records the actor and explicit publish action. A distinct second-person approver is not included. This is a product proposal requiring owner confirmation before implementation.
- Proposed initial scope: any authenticated teacher may manage the shared public-information records. Institution-level assignment boundaries are not defined. If the product needs school/team-specific scopes, those must be added before real teacher accounts or real data.

### T2 acceptance path
1. Teacher opens the separate management workspace and sees pending synthetic candidates with clear fictional-source labels.
2. Teacher may reject a candidate; it stays out of all public views. Alternatively, teacher reviews its excerpt and metadata, corrects fields, and converts it to a draft; candidate decision and draft creation commit together.
3. Teacher previews the public DTO and receives field/source validation errors before publication if required data is invalid.
4. Teacher explicitly publishes. The API atomically switches the public pointer; list, detail, directory and calendar read the same published revision.
5. Teacher edits an already published record. The new draft remains private while the previous published revision stays visible. Publishing the new draft switches all public reads to the new snapshot together.
6. Teacher withdraws a record. It disappears from list, detail, institution views and calendar; its revision/audit history remains teacher-only. A later republish requires a new draft revision and a new explicit publish action.
7. UI covers loading, empty, failure and success states; controls are keyboard accessible and narrow layouts reflow without horizontal overflow.

### Decisions that remain open before implementation
- Trusted teacher identity provider and account enrollment/removal; required before any production management endpoint is enabled.
- Whether a second teacher must approve a publication; current proposal permits one teacher to publish their own draft.
- Whether teacher access is global or scoped to institutions/teams; current proposal is shared global access.
- Final category values, mandatory source fields, field limits, public source-link behavior, and policy for source excerpt/snapshot retention. Existing design values remain proposals until the owner confirms them.
- Real source allowlist, collection frequency, permitted access basis, licensing and retention. These block real data intake but do not block static synthetic-candidate design.

Public information DTOs and teacher curation DTOs are separate. Public DTOs exclude crawl logs, internal notes, conflict internals, student identity and unreviewed candidates. Teacher views expose richer evidence and review metadata. Public user-provided source links can appear on a published information detail; internal recommendation knowledge sources remain hidden from student positioning output.

## Follow-on product interface alignment (not in this capability slice)

- Positioning covers background assessment, institution/program and mentor matching, with evidence-backed “冲 / 稳 / 保” as an estimate only. Show the agreed caveat “仅代表大体区间，具体去向还需考量个人能力等其他因素，仅作参考”; never invent strengths or promise admission. Structured product Skills and the positioning Agent are app capabilities, not global Codex skills.
- Consultation is deferred until all other product work and course acceptance tasks are complete; no consultation CTA, contact capture, friend-add or outbound message is included in this change.
- Student profile input is manual. Resume PDF/DOCX import is out of scope. Teachers may view submitted materials under server-side role control; draft/unsubmitted browser input is not a teacher-visible submission.
- Volunteer simulation remains in scope as a student area. Use the internal outcomes database and attributed external evidence to estimate “冲 / 稳 / 保”; student output keeps the fixed caveat while authorized teachers see evidence coverage and review details. The calibration mapping must be versioned and checked against the actual internal data before real estimates are enabled.

## Revision and publication consistency
Each numbered revision is an immutable full snapshot. Saving a draft creates a new numbered snapshot and advances the draft pointer. Editing an already published record creates a new draft revision while the last published revision remains visible. Publish validates and atomically switches the public pointer to the selected revision and assigns `published_at`; a failed switch leaves the prior public revision unchanged. Withdrawal atomically clears the public pointer; old revisions remain teacher-visible but are not publicly addressable. Each write supplies the expected current revision; stale writes return 409 CONFLICT. Repeating the same idempotency key with the same actor, route, expected revision and payload returns the original result; reusing it for a different operation or payload returns 409. Public detail reads one revision snapshot, never a mixture of fields across revisions.

## HTTP and error contract
Public endpoints: `GET /api/v1/public-information` and `GET /api/v1/public-information/{id}`; both allow anonymous and student identities. Management endpoints are authenticated teacher-only. Student private endpoints (for example manual profile entry and personal results) require an authenticated student. Resume PDF/DOCX import is out of scope.

Responses use `{code,message,data,request_id}`. Public success is HTTP 200 / `OK`; create is 201 / `CREATED`; invalid input, filter, cursor or revision is 400 / `INVALID_ARGUMENT`; no identity on a private endpoint is 401 / `UNAUTHORIZED`; wrong role is 403 / `FORBIDDEN`; missing, withdrawn or foreign private resource is 404 / `NOT_FOUND`; stale revision or idempotency conflict is 409 / `CONFLICT`; storage unavailable is 503 / `DEPENDENCY_UNAVAILABLE`. New codes must be registered before use. Responses/logs contain no credentials, raw storage errors, internal notes, private profile data or full request bodies.

## UI and status behavior
Visitors and students see three primary sections: information search, background positioning and volunteer simulation. Students enter profiles manually within positioning. Saving/submitting personal background or reading private results requires authentication and returns to the originating section with its operation context. Private endpoints still require authentication and ownership checks; page visibility never grants access. Public list/detail retain loading, results, empty and failure states. Teacher operations and internal knowledge require teacher authorization. Consultation is deferred. All screens retain keyboard focus, visible labels, narrow-screen reflow and obvious primary actions per product.md.

## Verification mapping
- OpenSpec delta scenarios define public anonymous success, unpublished invisibility, private anonymous denial, role/ownership rejection, date/filter and lifecycle behavior.
- Implementation later maps these to handler/service/storage tests, UI state tests and browser checks, using synthetic data only.
- Existing runtime-foundation, extension-contract, release-verification and eight engineering standards remain in force. No existing base specification is replaced; no standards exception is proposed.




### Navigation and account entry design follow-up
The public information search remains the anonymous default entry. Student navigation has three sections: information search, background positioning, and volunteer simulation; profile entry is part of positioning. Teacher workspace has a separate entry and navigation. Registration/login provider selection remains governed by the local-account contract. Student-only simulation actions require server-side student authorization and ownership; detailed tier calculation stays pending verified evidence and calibration data.

## First S1 implementation slice
The product owner selected the existing web client with synthetic records. The UI lives at `/information`; `/` and `/status/details` remain the required runtime-foundation status pages. Information search contains two views: an institution directory, shown first, and retained direct search. The directory lists institutions and opens institution-level details with college information and an application entry. Direct search offers institution-name suggestions; selecting an institution constrains the college choices to that institution. Student direct search filters only institution and college; program, direction and keyword filters are not shown to students and are reserved for a future teacher capability. The public read API uses `GET /api/v1/public-information` and `GET /api/v1/public-information/{id}` plus institution directory list/detail reads, all backed only by a read-only in-memory synthetic repository. All institution names, application entries and information are fictional demo content; no real admission links or real source claims are introduced. This slice adds no database migration, teacher curation, real source collection, student data, model call, or authentication provider.

The student date-range filter uses the estimated publication date for the admissions information (for example, when a summer-camp or pre-recommendation notice may be issued). It does not filter the real source publication date or the camp/event date. Each record may have a nullable `expected_publication_on`; inclusive filter bounds match that estimate and records without an estimate do not match a dated query. The UI labels this value as estimated. Synthetic dates are demonstration values, not verified school forecasts. The broader capability contract for source publication, application deadlines, event dates and platform publication timestamps remains distinct and unchanged.

The institution directory uses `GET /api/v1/public-institutions` and `GET /api/v1/public-institutions/{id}`. The list supports browsing; an institution detail includes its colleges and public admission entries. Student direct search remains available with institution-name suggestions; a selected institution constrains the college options. Student filters exclude program, direction and keyword; those criteria belong to a later teacher search capability. This slice uses fictional institutions and reserved `.invalid` demonstration links. Replacing them with real admission links requires a separate approved data intake/teacher-publication slice.

The information-search views also include a month calendar backed by `GET /api/v1/public-information/calendar?month=YYYY-MM`. The calendar groups public admission entries by nullable `expected_publication_on`, and each day shows its institution, college, title and registration link. Selecting an empty day shows an empty state. Month navigation is limited to valid Gregorian months; dates and links remain synthetic in this slice. The calendar is not a schedule of actual source publication or event dates.

Search first ranks exact normalized names, exact aliases, prefixes and substrings. It then allows a one-code-point Damerau-Levenshtein edit (substitution, insertion/deletion, or adjacent transposition) against a candidate window whose length may differ by one code point, for query terms of at least four Unicode code points. Shorter queries do not receive typo tolerance. Search fields are institution, college, program, direction, aliases, title and body. Match tier determines relevance; ties use platform publication time descending and stable ID order. Normalization trims and lowercases Unicode text; no extra normalization library is introduced in this slice. A synthetic positive/negative query set calibrates obvious false matches; it does not establish real-world recall or exhaustive coverage. All records, including aliases, are fictional fixtures; source previews are clearly marked synthetic and do not claim real provenance.

## Teacher source-document supplement

Authenticated teachers may submit PDF or DOCX source documents with notice title, institution and official issuing URL. Keep original files private and preserve extraction provenance; review and explicit publication are required before public search. PDF image-only pages require local Chinese OCR. Maximum upload size is 25 MiB and PDF page count is 200. Implementation and verification remain pending.
