# Images and Video

Component references and runnable examples:

- [Image](/components/image)
- [Video](/components/video)

Set `FS` on `media.ImageOpts` or `media.VideoOpts` to read from an `fs.FS`
such as `embed.FS` or `os.DirFS`. Use paths relative to its root.
Omit `FS` to use ordinary OS paths. Video posters use the video’s filesystem.

`kit.IconImage` rasterizes an icon for drawing; ordinary widgets accept icon names directly.

For in-memory pixels, `node.SetImage` and `node.SetImBuf` attach image
data to an existing node. Image dimensions become available after the source
header is read. For video, use `player := node.Video()` to access playback.
Call `player.Play()`, `player.Pause()`, `player.Seek(seconds)` or
`player.SetRate(rate)`. Read `player.State()` for the current playback state.
H.264 MP4 playback is silent.
