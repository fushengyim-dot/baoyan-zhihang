## ADDED Requirements

### Requirement: Distinct rollback revisions
The release verifier SHALL reject a rollback request when its previous and current references resolve to the same commit, before starting any service.

#### Scenario: Same revision supplied twice
- **GIVEN** the previous and current references resolve to one commit
- **WHEN** rollback verification runs
- **THEN** it exits nonzero, records the invalid request without credentials, and starts no Compose service

### Requirement: Rollback sequence evidence
The release verifier SHALL verify previous, current, and previous revisions in order, recording each resolved commit, health result, elapsed time, and whether its isolated services stopped successfully.

#### Scenario: All rollback starts succeed
- **GIVEN** distinct previous and current revisions
- **WHEN** rollback verification runs
- **THEN** both revisions become healthy in previous→current→previous order, each run is recorded, and only the verifier's Compose project is stopped after each run

#### Scenario: A rollback start fails
- **GIVEN** any revision fails to build or become healthy
- **WHEN** rollback verification ends
- **THEN** it exits nonzero, records failure without passwords, and attempts to stop only the verifier's Compose project
