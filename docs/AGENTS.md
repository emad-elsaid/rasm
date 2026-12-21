# Documentation

- Follow [Writing documentation](guide/contributing.md#writing-documentation). From `docs/`, review each edited page with `npm run vale -- guide/first-app.md` (replace the path), then run `npm run lint:writing`. Fix every finding, including suggestions. Never add a baseline, ignore, or other linter exception without explicit user approval.
- Follow `docs/guide/contributing.md`. Reference production implementations instead of copying them. Check examples against current constructors and options.
- For a new widget, follow `docs/examples/button/main.go` and its catalog entry. Keep example regions aligned with documentation snippets.
- From `docs/`, use `npm ci` for setup and `npm run build` for the site, catalog and WebAssembly examples. For browser interactions follow `docs/guide/testing.md`.
- Keep generated players, caches and build output out of commits.
