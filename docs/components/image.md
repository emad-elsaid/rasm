# Image

`Image` loads a local image source and fits it into its node rectangle.
Animated sources play unless `ImageFrame` selects a still frame.
Import a [decoder for each file format](/guide/media#choose-image-formats)
in your app. The examples use `import _ "image/png"`.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Source` | `string` | Initial image path. |
| `FS` | `fs.FS` | Initial filesystem. Nil reads from disk. |
| `Fit` | `string` | Choose `fill`, `contain`, `cover`, `none`, or `scale-down`. The default is `contain`. |
| `ImageFrame` | `int` | Use zero for playback or the frame index plus one to hold a frame. |

`Init` transfers `Source` and `FS` to the image data and clears both fields.
Use `picture.SetSource(path)` to keep the current filesystem and fit.
Use `picture.SetImageSourceFS(files, path, rasm.FitCover)` to change all three.
You can change `Fit` independently of the source.

## Examples

Both examples embed `sample.png` in an `embed.FS` named `assets`.

### Contain

The widget displays the entire sample image and preserves its aspect ratio.

::: example image
:::

### Cover

The alternate fills the node rectangle and may crop the image.

::: example image alternate
:::
