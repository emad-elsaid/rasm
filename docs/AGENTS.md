# Documentation

- Follow `docs/guide/contributing.md`. Reference production implementations instead of copying them. Check examples against current constructors and options.
- For a new widget, follow `docs/examples/button/main.go` and its catalog entry. Keep example regions aligned with documentation snippets.
- From `docs/`, use `npm ci` for setup and `npm run build` for the site, catalog and WebAssembly examples. For browser interactions follow `docs/guide/testing.md`.
- Keep generated players, caches and build output out of commits.
