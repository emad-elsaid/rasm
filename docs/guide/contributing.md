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

- Widget and raster tests are headless. Host integration tests may use an
  available display. Run `env -u DISPLAY -u WAYLAND_DISPLAY go test ./...`
  for the display-free suite.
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
