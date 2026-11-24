## ADDED Requirements

### Requirement: Scan runtime image vulnerabilities during isolated verification
The project SHALL scan the application and service images used by isolated verification for operating-system and application-library vulnerabilities. A HIGH or CRITICAL finding SHALL fail verification, and scanner or vulnerability-database errors SHALL remain failures rather than being recorded as a clean scan.

#### Scenario: Scan the runtime image set
- **WHEN** isolated Compose verification builds the application images and starts its pinned service images
- **THEN** the API, Web, MySQL, Qdrant and RabbitMQ images are scanned, and the run records the exact references and scan outcome

#### Scenario: Block a high-severity finding or unavailable scan
- **WHEN** a scan finds a HIGH/CRITICAL vulnerability or cannot complete because the scanner/database is unavailable
- **THEN** Verify fails and the result is not reported as a passing image scan
