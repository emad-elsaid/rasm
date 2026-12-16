# Images and Video

Component references and runnable examples:

- [Image](/components/image)
- [Video](/components/video)

Set `FS` on `media.ImageOpts` or `media.VideoOpts` to read from an `fs.FS`
such as `embed.FS` or `os.DirFS`. Use paths relative to its root.
Omit `FS` to use ordinary OS paths. Video posters use the video’s filesystem.
This replaces the global `kit.SetImageReader` hook.

`kit.IconImage` rasterizes an icon for drawing; ordinary widgets accept icon names directly.

For in-memory pixels, `node.SetImage` and `node.SetImBuf` attach image
data to an existing node. Image dimensions become available after the source
header is read. Video control accessors include `VideoPlay`, `VideoPause`,
`VideoSeek`, `VideoState`, and getters for mute, loop, volume, controls,
autoplay, poster, fit, and audio effects. H.264 MP4 playback is silent.
Use `node.Video().SetRate(rate)` to change the speed.
