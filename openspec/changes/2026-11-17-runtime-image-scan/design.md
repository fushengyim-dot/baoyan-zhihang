# Design

- Scan only on the isolated GitHub-hosted runner; do not use or change local Docker, local image/cache state, preview services, or user data.
- Include the built API and Web images plus the exact MySQL, Qdrant and RabbitMQ service images used by the verification job.
- Use Trivy's vulnerability scanner for operating-system packages and application libraries. Fail closed on scanner/database errors and on HIGH/CRITICAL findings; do not ignore unfixed findings.
- Pin the Trivy GitHub Action to its verified immutable commit and record the corresponding release and exact image references in the release record.
- Derive the MySQL runtime image from a fixed official MySQL LTS tag. Remove the unused MySQL Shell package and rebuild the required `gosu` startup helper from its verified source commit with a current fixed Go toolchain; use the same image definition in Compose and isolated CI, and retain full database lifecycle tests.
- If a published Qdrant release still has blocking OS findings, preserve its official binary, SPDX SBOM, configuration, and static UI while placing those artifacts in an official minimal runtime base. Keep the entrypoint's opt-in OOM recovery semantics in a small standard-library wrapper, run a real service smoke check and the full service lifecycle acceptance, and scan the exact derived image; do not suppress findings or treat a version bump as remediation by itself.
- Keep the existing application test, browser and release-reproduction steps; an image scan is evidence for those images and this database snapshot only, not whole-course or production certification.
