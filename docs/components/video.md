# Video

`video.New` draws silent H.264 video from a non-fragmented MP4. The widget
renders only the picture. Put playback buttons or a timeline outside the
video and call `view.Video().Play()`, `Pause()` or `Seek(t)` from their callbacks.

## Sources and seeking

Pass an `io.ReadSeeker` such as an open `*os.File`, a `*bytes.Reader`, or a
seekable remote reader. The player checks the size with `Seek(0, io.SeekEnd)`,
rewinds, and seeks to individual samples during playback. Give each player
its own cursor. Keep the source open until playback ends and close it yourself.

```go
file, err := os.Open("movie.mp4")
if err != nil {
    return err
}
defer file.Close()
view := video.New(file, video.Opt{Loop: true})
a := app.New()
a.NewWindow("Video", view)
defer a.Close()
return a.Run()
```

Loading and playback read synchronously. For a URL, download the clip before
displaying it or provide a cached reader that supports seeking. A plain HTTP
response body can't seek. The source limit is 256 MiB. Check
`view.Video().Err()` for load failures.

After loading, `Seek(t)` queues a position for the next draw. A new request
replaces any pending seek. `Time()` reports the requested position while
the player decodes from a keyframe across one or more draws. The previous
frame stays visible until the target frame is ready. If you use `Texture`
directly, keep calling it to advance the seek, even while paused.

## Sharing a player

`github.com/emad-elsaid/rasm/widgets/video` includes the MP4 decoder and
`video.Player`. Use `video.Open(path)` for disk files,
`video.OpenFS(fsys, path)` for an `fs.FS`, or `video.OpenReader(src)`
for a borrowed reader. Attach the same player to multiple views on one UI
goroutine to share playback and seeking.

```go
player := video.OpenFS(files, "movie.mp4")
player.FrameBudget = 32 << 20
player.SetPoster("poster.png")
view := video.New(nil, video.Opt{})
view.SetVideo(player, rasm.FitContain)
player.Play()
```

The poster uses the player's filesystem and each view's image cache. Register
its format. For example, use `import _ "image/png"` for a `.png` poster.
`State()` reports `video.Loading`, `video.Playing`, `video.Paused`,
`video.Ended`, or `video.Error`.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `src` | `io.ReadSeeker` | Borrowed source. `nil` leaves the surface empty. |
| `Autoplay` | `*bool` | Defaults to `true` for `nil`. Set to `false` to pause after loading. |
| `Loop` | `bool` | Configure looping. |
| `Poster` | `string` | Optional fallback image on disk. |
| `Fit` | `string` | Defaults to `contain`. Other modes are `fill`, `cover`, `none`, and `scale-down`. |
| `OnState` | `func(int)` | Called when player state changes. |
| `OnEnded` | `func()` | Called when state reports ended. |

## Examples

### Embedded video

This example loops an embedded clip using a seekable in-memory reader.

::: example video
:::

### Remote video only

This example downloads [Mozilla’s `friday.mp4`](https://interactive-examples.mdn.mozilla.net/media/cc0-videos/friday.mp4)
over HTTPS, then loops the downloaded bytes from memory. If the download or
initial decoding fails, the canvas shows an error instead of playing the embedded clip.

::: example video alternate
:::

::: details Download helper
<<< @/examples/video/main.go#download
:::
