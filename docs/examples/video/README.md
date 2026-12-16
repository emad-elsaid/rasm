# Native video example setup

Run `go run ./docs/examples/video` from the repository root. The example embeds `poster.png` and uses `sample.mp4` as a placeholder. No local MP4 is needed. Both browser and native builds lack a video decoder, so the player reports `kit.VideoError` and displays the poster.
