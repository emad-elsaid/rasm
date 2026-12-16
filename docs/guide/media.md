# Images and Video

Component references and runnable examples:

- [Image](/components/image)
- [Video](/components/video)

`kit.IconImage` rasterizes an icon for drawing; ordinary widgets accept icon names directly.

For in-memory pixels, `kit.SetNodeImage` and `kit.SetNodeImBuf` attach image
data to an existing node. Image dimensions become available after the source
header is read. Video control accessors include `VideoPlay`, `VideoPause`,
`VideoSeek`, `VideoState`, and getters for mute, loop, volume, controls,
autoplay, poster, fit, and audio effects. This build has no video decoder on
native or WASM hosts; the video component demonstrates its error state and
poster fallback only.
