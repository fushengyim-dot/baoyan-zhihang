# Design

- Preserve the runner's existing deterministic non-Docker checks and local ignored receipt.
- Add documented `make check` and `make check-security` targets. The first delegates to the existing isolated Compose check service; the second runs the existing history-secret and mutation guards plus the pinned-lockfile npm audit. CI calls those same targets instead of spelling out separate commands.
- Replace stale 1–10 wording with explicit gates for lessons 1–11, including first-six student/teacher functionality, lesson 8 asynchronous measurements, security/release work, and the lesson 11 report.
- Keep prior evidence distinct from current exact-revision evidence. The runner cannot infer that a GitHub run for an earlier commit verifies today's uncommitted workspace.
- Keep external runtime and instructor-source gates pending until the exact source, evidence, or execution is checked. A missing rubric or report format is not a successful result.
- Teacher document extraction is the primary asynchronous workflow because OCR/structured extraction may take time and requires teacher review; student positioning stays interactive while its external model and retrieval calls are disabled. Revisit only after lesson 8 source requirements or measured student-path latency contradict this choice.
- The runner does not start Docker, access external services, change permissions, or edit teacher materials.
