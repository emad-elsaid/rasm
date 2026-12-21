# Debug an interaction

1. Find the owning widget and its input handler. Inspect fixture bounds with `scripts/ui inspect button` (replace `button` with the widget package).
2. Reproduce the original gesture before fixing it. See `coretest/session_test.go` and `coretest/recording_test.go`. Use a fresh detached root, virtual `Advance` and explicit `Frame` calls. Close each session.
3. Start a recording with `resize`. Replay on the same fixture with `scripts/ui replay button gesture.json .artifacts/repro`. Inspect final focus, hover and grab state. Assert callback order in the test itself. See `docs/guide/contributing.md`.
4. Assert the failing behavior in the owner's matching test. Fix locally, rerun that test, then `scripts/test --changed`. Check cancellation and cleanup as well as the successful gesture.
