# Course acceptance runner

Provide one resumable command that runs all currently executable, non-Docker checks in a stable order, continues after independent failures, and reports unavailable course and real-service gates as pending. It must never report whole-course acceptance while any required gate is pending or failed.
