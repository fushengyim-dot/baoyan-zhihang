## ADDED Requirements

### Requirement: Teacher student workspace is cleared and reauthorized after backgrounding
The teacher student workspace SHALL clear previously loaded student records and revalidate the current session whenever the page becomes visible again before loading private data.

#### Scenario: Teacher returns to the page after session changes
- **WHEN** the teacher workspace becomes visible after being hidden
- **THEN** it clears previously loaded profiles, reports, volunteer plans, and interaction history
- **AND** it verifies the current authentication mode and teacher role before loading private data

#### Scenario: A delayed response belongs to an earlier page session
- **WHEN** a private data request finishes after the workspace has begun revalidating a newer session
- **THEN** the delayed response does not update the visible workspace

#### Scenario: Current role is not teacher
- **WHEN** revalidation finds an unauthenticated or non-teacher account in account mode
- **THEN** the workspace does not request or display student private data
