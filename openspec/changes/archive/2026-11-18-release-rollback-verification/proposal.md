# Release rollback verification

Make the documented previous→current→previous release check prove that it uses two distinct revisions, records each healthy start and duration, and cleans up its own Compose project on success or failure. Add repeatable no-Docker tests and run the real isolated Compose sequence in CI.
