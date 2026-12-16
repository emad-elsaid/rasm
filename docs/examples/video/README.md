# Native video example setup

Run `go run ./docs/examples/video` from the repository root. Put a local MP4 at `docs/examples/video/sample.mp4` and a PNG poster at `docs/examples/video/poster.png` to point the API at local sources. This build has no decoder, including on native hosts, so playback enters `kit.VideoError`; the example demonstrates the API state and poster fallback rather than playback.
