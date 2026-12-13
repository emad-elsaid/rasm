# Images and Video

Feature examples use `github.com/emad-elsaid/bui-go/ui/media`.

## Images

```go
img := media.Image("/path/to/scene.png", media.ImageOpts{
	Fit: "contain",
})
```

`Fit` accepts `"fill"`, `"contain"` (default), `"cover"`, `"none"` and
`"scale-down"`. The kit decodes at the drawn size and keeps animated sources
moving.

Hold one frame instead of playing:

```go
frame := 3
still := media.Image("anim.gif", media.ImageOpts{Frame: &frame})
playing := media.Image("anim.gif", media.ImageOpts{}) // nil Frame plays
```

Programmatic API:

```go
media.SetImageSource(img, "/path/to/other.png")
media.SetImageFrame(img, nil) // play
frame := media.ImageFrame(img)
w, h, ok := media.ImageSize(img)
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
video := media.Video("movie.mp4", media.VideoOpts{
	Autoplay: new(false),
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
media.VideoPlay(video)
media.VideoPause(video)
media.VideoSeek(video, 12.5)
state := media.VideoState(video) // kit.VideoLoading, Playing, Paused, Ended, Error
player := media.VideoPlayer(video)
```

Options and accessors:

```go
media.VideoMuted(video)
media.VideoLoop(video)
media.VideoVolume(video)
media.VideoControls(video)
media.VideoAutoplay(video)
media.VideoPoster(video)
media.VideoFit(video)
media.VideoAudioEffects(video)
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
