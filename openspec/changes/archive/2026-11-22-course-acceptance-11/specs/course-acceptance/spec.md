## ADDED Requirements

### Requirement: Provide matching course verification gates
The repository SHALL provide `make check` and `make check-security` as stable, documented entry points. `make check` SHALL run the same containerized test/build gate used by continuous integration. `make check-security` SHALL run the full-history secret scan, mutation checks for security and architecture guards, and the frontend dependency audit; any failure SHALL return a nonzero status. Continuous integration SHALL invoke these same entry points so local and remote checks do not drift.

#### Scenario: Run the functional gate
- **GIVEN** Docker and the repository dependencies are available
- **WHEN** a developer runs `make check`
- **THEN** the isolated test and build service runs and returns its actual exit status

#### Scenario: Reject a security regression
- **GIVEN** a secret, an undetected authorization/architecture regression, or a high-severity frontend dependency is present
- **WHEN** a developer or CI runs `make check-security`
- **THEN** the command exits nonzero and identifies the failing check

#### Scenario: Keep CI aligned with the local gate
- **GIVEN** the verification workflow runs for a commit
- **WHEN** it executes functional and security checks
- **THEN** it invokes `make check` and `make check-security` from the same repository revision

### Requirement: Track the complete lesson 1–11 delivery
The course acceptance receipt SHALL track the user's complete lesson 1–11 objective: student and teacher functional foundation, lesson 8 asynchronous workflow, security foundation, reproducible delivery/runtime automation, and the lesson 11 project report. The local non-Docker runner SHALL report `INCOMPLETE` and exit nonzero whenever a required instructor source, exact-revision check, runtime acceptance, or report requirement remains pending or failed.

#### Scenario: Missing lesson rubric or report format
- **GIVEN** an original teacher requirement or lesson 11 presentation/report instruction has not been located and mapped
- **WHEN** the local acceptance runner creates a receipt
- **THEN** that requirement remains pending and the overall result is `INCOMPLETE`

#### Scenario: Prior revision evidence
- **GIVEN** integration evidence exists for an earlier committed revision but current changes are uncommitted or have a different revision
- **WHEN** the acceptance runner reports local results
- **THEN** prior integration evidence is not described as verification of the current changes

#### Scenario: Full delivery gates closed
- **GIVEN** all lesson 1–11 requirements, functional/security behavior, asynchronous workflow, reproducible runtime checks, and report requirements have evidence for the selected delivery revision
- **WHEN** the acceptance receipt is produced
- **THEN** no required gate remains pending and the result may be marked complete
