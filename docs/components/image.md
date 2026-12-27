# Image

`Image` loads a local image source and fits it into its node rectangle.
Animated sources play unless `Frame` selects a still frame.
Import a [decoder for each file format](/guide/media#choose-image-formats)
in your app. The examples use `import _ "image/png"`.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Source` | `string` | Local image source path. |
| `FS` | `fs.FS` | Filesystem for this image. Nil reads from disk. |
| `Fit` | `string` | Choose `fill`, `contain`, `cover`, `none`, or `scale-down`. The default is `contain`. |
| `ImageFrame` | `int` | Use zero for playback or the frame index plus one to hold a frame. |

## Examples

Both examples embed `sample.png` in an `embed.FS` named `assets`.
`image.SetSource(path)` changes the path within the same filesystem.

### Contain

The widget displays the entire sample image and preserves its aspect ratio.

::: example image
:::

### Cover

The alternate fills the node rectangle and may crop the image.

::: example image alternate
:::
