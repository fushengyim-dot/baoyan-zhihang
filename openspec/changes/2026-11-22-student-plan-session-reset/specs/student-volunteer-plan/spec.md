## ADDED Requirements

### Requirement: Student volunteer plan is cleared and reauthorized after backgrounding
The volunteer simulation page SHALL clear its previously loaded plan and revalidate the current student session whenever the page becomes visible again before loading private plan data.

#### Scenario: The account changes while the page is hidden
- **WHEN** the volunteer simulation page becomes visible after the account changed in another tab
- **THEN** it clears the prior plan and verifies the current account and student role before loading a plan
- **AND** a non-student or unauthenticated account cannot view the prior plan

#### Scenario: A plan response belongs to an earlier page session
- **WHEN** a plan read or save response finishes after revalidation has started for a newer session
- **THEN** the old response does not update the visible page or its messages
