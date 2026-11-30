## ADDED Requirements

### Requirement: Teacher document workspace is cleared and reauthorized after backgrounding
The teacher document workspace SHALL clear browser-held source files, extraction state, review drafts, and search results and revalidate the current account whenever the page becomes visible again.

#### Scenario: Teacher returns after changing account elsewhere
- **WHEN** the page becomes visible after the account changed in another tab
- **THEN** the prior file, extraction result, review draft, and search result are cleared
- **AND** teacher-only controls remain unavailable until the current account is confirmed as a teacher

#### Scenario: A private document request belongs to an earlier session
- **WHEN** a document or review response arrives after revalidation began for a newer page session
- **THEN** the earlier response does not repopulate the visible page
