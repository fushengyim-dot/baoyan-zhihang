# positioning-mcp Specification

## Purpose
Provide a protocol-based, least-privilege data tool boundary for the background-positioning Agent without adding a public network service or weakening account ownership.

## ADDED Requirements

### Requirement: Positioning-only MCP boundary
The system SHALL create an MCP client/server tool path only within background positioning. It SHALL use bounded business repository interfaces and SHALL NOT expose arbitrary SQL, shell, filesystem, arbitrary URLs, or teacher publication mutations.

#### Scenario: Discover positioning tools
- **WHEN** the positioning Agent discovers available tools
- **THEN** it receives only the deterministic allowlist for reading the current student's profile, published catalog entries, and approved positioning evidence

#### Scenario: Search published catalog
- **GIVEN** a signed-in student is running positioning
- **WHEN** the Agent searches catalog records
- **THEN** it receives at most 20 currently published, non-internal records with source references and versions
- **AND** draft, withdrawn, and internal raw outcome records are not returned

#### Scenario: Reject mutation tools
- **WHEN** a client requests any unregistered write, publication, SQL, path, or arbitrary URL tool
- **THEN** the MCP server rejects the call and no data changes or external requests occur

### Requirement: Session-bound tool identity
The server SHALL resolve the actor from the authenticated account session for each positioning run. Tool inputs SHALL NOT accept an actor or account identifier. Only an authenticated student may invoke student-positioning tools.

#### Scenario: Read own profile
- **GIVEN** an authenticated student has a saved profile
- **WHEN** the Agent calls `get_own_profile`
- **THEN** only the current student's profile is returned

#### Scenario: Teacher, anonymous, or forged owner
- **WHEN** an unauthenticated caller, teacher, or tool input attempts to invoke student profile tools or specify another owner
- **THEN** access is denied without disclosing whether another student's profile exists

### Requirement: Isolated protocol session
Each positioning run SHALL establish a new MCP client/server session using the in-process transport and SHALL close it after the run. No client session, authenticated identity, profile content, or tool result SHALL be reused across requests or accounts. The implementation SHALL NOT create a listening network port.

#### Scenario: Two students in sequence
- **WHEN** two students run positioning sequentially in the same server process
- **THEN** each MCP tool sees only the actor and profile for its own request

#### Scenario: Request cancellation or tool failure
- **WHEN** an MCP request is cancelled or a tool fails
- **THEN** the session is closed, no partial report is persisted, and the caller receives a bounded dependency failure without raw data or internal errors

### Requirement: Provenance and data minimization
Every tool result used by a Skill SHALL retain source type, record/version reference, and synthetic status where applicable. Logs SHALL NOT record profile fields, tool arguments, evidence excerpts, cookies, or model context.

#### Scenario: Synthetic evidence
- **GIVEN** only a fictional local fixture is available
- **WHEN** positioning consumes it
- **THEN** teacher-facing evidence retains its synthetic marker and the system does not describe it as a real outcome or calibrated estimate
