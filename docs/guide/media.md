# Images and Video

## Images

```go
img := ui.Image("/path/to/scene.png", ui.ImageOpts{
	Fit: "contain",
})
```

`Fit` accepts `"fill"`, `"contain"` (default), `"cover"`, `"none"` and
`"scale-down"`. The kit decodes at the drawn size and keeps animated sources
moving.

Hold one frame instead of playing:

```go
frame := 3
still := ui.Image("anim.gif", ui.ImageOpts{Frame: &frame})
playing := ui.Image("anim.gif", ui.ImageOpts{}) // nil Frame plays
```

Programmatic API:

```go
ui.SetImageSource(img, "/path/to/other.png")
ui.SetImageFrame(img, nil) // play
frame := ui.ImageFrame(img)
w, h, ok := ui.ImageSize(img)
```

`ImageSize` is available once the source's header has been read. The first frame
may be empty while decoding happens; animation frames damage their own rects.

For an image already in memory, use the kit node directly:

```go
kit.SetNodeImage(node, rgba, width, height)
kit.SetNodeImBuf(node, imbuf)
```

## Video

```go
video := ui.Video("movie.mp4", ui.VideoOpts{
	Autoplay: ui.Ptr(false),
	Loop:     true,
	Muted:    true,
	Controls: true,
	Poster:   "/path/to/poster.png",
	Fit:      "contain",
	OnState: func(state int) {
		fmt.Println("video state", state)
	},
	OnEnded: func() {
		fmt.Println("ended")
	},
})
```

This build has no video decoder. The player is a state machine that reports
`kit.VideoError` and draws the poster (or nothing), while the API stays the same
as the C version.

```go
ui.VideoPlay(video)
ui.VideoPause(video)
ui.VideoSeek(video, 12.5)
state := ui.VideoState(video) // kit.VideoLoading, Playing, Paused, Ended, Error
player := ui.VideoPlayer(video)
```

Options and accessors:

```go
ui.VideoMuted(video)
ui.VideoLoop(video)
ui.VideoVolume(video)
ui.VideoControls(video)
ui.VideoAutoplay(video)
ui.VideoPoster(video)
ui.VideoFit(video)
ui.VideoAudioEffects(video)
```

For a player attached to an existing node, use `kit.SetNodeVideo(node, player,
fit)`.

## Icons as images

Blender icon names are not files, but you can rasterize one:

```go
pix := kit.IconImage("MESH_DATA", 32, [4]float32{1, 1, 1, 1})
```

`IconImage` returns a `*gpu.Pixmap`, which can be drawn with `raster.DrawImage`.
Normal widgets take an icon name directly instead.

## Next

- [Theming](/guide/theming)
- [Headless Testing](/guide/testing)
