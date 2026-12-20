# Images and Video

Component references and runnable examples:

- [Image](/components/image)
- [Video](/components/video)

Set `FS` on `image.Opt` to read from an `fs.FS`
such as `embed.FS` or `os.DirFS`. Use paths relative to its root.
Omit `FS` to use ordinary OS paths.

Pass an `io.ReadSeeker` to `video.New`, for example an open file or
`bytes.NewReader(data)` for a downloaded clip. The player borrows the source
and seeks during playback. Close it after the player is finished.

`rasm.IconImage` rasterizes an icon for drawing; ordinary widgets accept icon names directly.

For in-memory pixels, `node.SetImage` and `node.SetImBuf` attach image
data to an existing node. Image dimensions become available after the source
header is read. For video, use `player := node.Video()` to access playback.
Call `player.Play()`, `player.Pause()`, `player.Seek(2*time.Second)` or
`player.SetRate(rate)`. Read `player.State()` for the current playback state.
H.264 MP4 playback is silent.
