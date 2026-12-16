# Video

`Video` exposes playback controls and state. This build has no video
decoder: the player reports `kit.VideoError` and draws the poster or
nothing. Playback controls do not produce decoded frames.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `src` | `string` | Video source path. |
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

### Poster and player state

Both examples embed `poster.png` with Go's `embed.FS` and call
`kit.SetImageReader(assets.ReadFile)` before creating the widget.
The poster stays visible when you press Play because this build has no decoder.

::: example video
:::

### Alternate poster fit

This changes the poster fit and control options. Decoded video
remains unavailable in this build.

::: example video alternate
:::
