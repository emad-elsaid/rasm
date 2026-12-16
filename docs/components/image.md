# Image

`Image` loads a local image source and fits it into its node rectangle.
Animated sources play unless `Frame` selects a still frame.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `src` | `string` | Local image source path. |
| `Fit` | `string` | `fill`, `contain` (default), `cover`, `none`, `scale-down`. |
| `Frame` | `*int` | Hold frame `n`; nil plays animated sources. |

## Examples

### Contain

The checked-in image is shown whole, preserving its aspect ratio.

::: example image
:::

### Cover

The alternate fills the node rectangle and may crop the image.

::: example image alternate
:::
