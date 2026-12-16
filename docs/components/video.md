# Video

`Video` plays H.264 video in non-fragmented MP4 files using a pure-Go decoder.
Playback is silent. With controls enabled, press Space to play or pause
and drag the timeline to seek. A failed load shows the poster if provided.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `src` | `string` | Video source path. |
| `FS` | `fs.FS` | Filesystem for this video and its poster. Nil reads from disk. |
| `Autoplay` | `*bool` | Nil defaults to true; false pauses after load. |
| `Loop` | `bool` | Configure looping. |
| `Muted` | `bool` | Configure muted audio. |
| `Volume` | `*float64` | Volume; nil defaults to 1. |
| `AudioEffects` | `bool` | Configure audio effects. |
| `Controls` | `bool` | Configure player controls. |
| `Poster` | `string` | Poster image path. |
| `Fit` | `string` | `fill`, `contain` (default), `cover`, `none`, `scale-down`. |
| `OnState` | `func(int)` | Called when player state changes. |
| `OnEnded` | `func()` | Called when state reports ended. |

## Examples

### Playback and controls

This example loops an embedded clip. `videoclip.Files` is an `embed.FS`
containing `sample.mp4`. By default, the player reads files from disk (up to 256 MiB).

::: example video
:::

### Remote video

Press Play to watch [MDN’s CC0 sample](https://interactive-examples.mdn.mozilla.net/media/cc0-videos/friday.mp4).
The example downloads the MP4 into an in-memory filesystem before playback
and falls back to the embedded clip if the download fails. It starts paused with `Fit: "cover"`.

::: example video alternate
:::
