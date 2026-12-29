# Image

`Image` loads a local image source and fits it into its node rectangle.
Animated sources play unless `ImageFrame` selects a still frame.
Import a [decoder for each file format](/guide/media#choose-image-formats)
in your app. The examples use `import _ "image/png"`.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Icon` | `icons.Icon` | Built-in icon to display instead of the image source. |
| `Tint` | `*color.NRGBA` | Red, green, and blue channels for icons without a built-in color. |
| `Source` | `string` | Initial image path. |
| `FS` | `fs.FS` | Initial filesystem. Nil reads from disk. |
| `ImageFit` | `int` | Zero means `rasm.FitFill`. Other choices are `rasm.FitContain`, `rasm.FitCover`, `rasm.FitNone`, and `rasm.FitScaleDown`. |
| `ImageFrame` | `int` | Use zero for playback or the frame index plus one to hold a frame. |

`Init` transfers `Source` and `FS` to the image data and clears both fields.
Use `picture.SetSource(path)` to keep the current filesystem and fit.
Use `picture.SetImageSourceFS(files, path, rasm.FitCover)` to change all three.

The default stretches the image to fill the rectangle.
Use `rasm.FitContain` to preserve the aspect ratio without cropping.
You can change `picture.ImageFit` independently of the source.
`SetTimedImage` also sets `ImageFit`.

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
