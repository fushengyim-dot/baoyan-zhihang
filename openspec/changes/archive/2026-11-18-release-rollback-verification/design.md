# Design

- Resolve both version references before starting any Compose service; reject rollback requests that resolve to the same commit.
- Keep the existing isolated project name, generated credentials, health/page probes, report, and per-revision cleanup behavior.
- Add Python unit tests that exercise successful previous→current→previous order, identical-revision rejection, and failure cleanup/redaction without requiring Docker.
- Run the actual rollback sequence in a dedicated CI job with the existing verified foundation tag and the exact checked-out revision. Keep the Git checkout complete so both revisions are available.
- Do not delete verification volumes, modify local Docker state, or alter application data. Retain the generated release receipt as workflow evidence.
