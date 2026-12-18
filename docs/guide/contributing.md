# Contributing

bui-go evolves independently. The Go API, tests and software raster are the
reference for behavior. Preserve attribution to BUI and Blender. Work entirely
in this repository, using `AGENTS.md` for project conventions.

- Organize by ownership. Classify new package dependencies in `internal/architecture`.
- Applications use `kit/app` and widgets; extension authors use `kit.Base` and capabilities.
- Review exported changes in the pull request API comparison. Prefer one canonical operation per behavior.
- Keep new state on its owner. Document any necessary new package variable with `// shared: reason`.
- Run `go vet ./...`, `golangci-lint run ./...` and the headless tests.

## Tests

- Run `scripts/test --all` for [all local correctness suites](./testing.md#run-all-local-suites).
- Run `scripts/test --headless ./...` for the display-free suite and inspect skips.
- For rendering changes, run `scripts/test --gpu` and `scripts/test --live`.
  See [Linux GPU validation](./testing.md#linux-gpu-validation) for prerequisites.
- Golden pixel tests: hash the frame buffer, keep the hash inline.
- Interaction tests: synthetic input on a context.
- Table-driven subtests with `testify/require`.
- Rendered artifacts need numeric pixel checks and a vision review.

For changes to animation, test both `go test ./...` and `go test -tags noanim ./...`.
The disabled engine exposes the same API, including cleanup callbacks.

## License

bui-go is GPL-3.0-or-later. Every source file carries the SPDX header.

## Next

- [Troubleshooting](/guide/troubleshooting)
- [Component Index](/reference/components)
