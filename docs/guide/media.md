# Images and video

Component references and runnable examples:

- [Image](/components/image)
- [Video](/components/video)

## Choose image formats

Import the decoders your app needs in `main`. For example, to load
`.png` and `.jpg` files:

```go
import (
    _ "image/jpeg"
    _ "image/png"
)
```

Rasm uses Go's `image` registry for still images, including embedded files
and video posters. A normal import also registers the decoder, so if you
already use `png.Encode`, you need no extra import. For `.bmp` or `.tiff` files, import
`golang.org/x/image/bmp` or `golang.org/x/image/tiff`.

Choose specialized decoders for each image cache. For example, to play
animated `.gif` and `.webp` files, import `github.com/emad-elsaid/rasm/gpu/imbuf/gif`
and `github.com/emad-elsaid/rasm/gpu/imbuf/webp`:

```go
images := rasm.NewImageCache(gif.Decoder(), webp.Decoder())
opts := app.Opts{Images: images}
```

For an existing context, call `ctx.SetImageCache(images)`. Other caches
can still read the first frame through Go's `image/gif` package.
The same Rasm package prefix provides `hdr`, `pnm`, `qoi`, `svg` and `tga`.
For every format, import `github.com/emad-elsaid/rasm/gpu/imbuf/all`
and call `rasm.NewImageCache(all.Decoders()...)`.
Built-in icons and raw pixels need no decoder. Use `svg` for SVG files
supplied at runtime.

Set `FS` on `image.Image` to read from an `fs.FS`
such as `embed.FS` or `os.DirFS`. Use paths relative to its root.
Omit `FS` to use ordinary OS paths.
For in-memory pixels, `node.SetImage` and `node.SetImBuf` attach image
data to an existing node.

## Built-in icons

`icons.Play().SVGBitmapWithBorder(size, tint, 0)` rasterizes SVG artwork without a border.
Ordinary widgets accept `icons.Icon` directly.
Built-in icons use precompiled vector paths, rasterized at the requested size.
After editing the SVG catalog in `cmd/iconbuild/svg_data.go`, run `go generate ./icons`
from the repository root and include both `icons/artwork.go` and `icons/artwork_test.go`.
Only tests compile the full SVG list.

## Video

Pass an `io.ReadSeeker` to `video.Video`, for example an open file or
`bytes.NewReader(data)` for a downloaded clip. The player borrows the source
and seeks during playback. Keep the source open for the player's lifetime,
including when you stop and restart playback. The player never closes it for you.

Use `player := node.Video()` to access playback.
Call `player.Play()`, `player.Pause()`, `player.Seek(2*time.Second)` or
`player.SetRate(rate)`. Read `player.State()` for the current playback state.
H.264 MP4 playback is silent.
