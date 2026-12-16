# ColorSwatch

An RGBA color field whose swatch opens a color picker.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `label` | `string` | Visible label. |
| `value` | `ui.Color` | Initial RGBA color; `ui.Color3(r, g, b)` creates opaque RGB. |
| `options` | `SwatchOpts` | Optional picker and shared widget settings. |
| `Picker` | `string` | `"circle"` by default or `"square"`. |
| `NoAlpha` | `bool` | Hides alpha controls. |
| `OnChange` | `func(ui.Color)` | Called when the color changes. |
| `Desc` | `string` | Shared tooltip description. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Shared layout sizing controls. |
| `Disabled`, `Hidden` | `bool`, `bool` | Shared initial interaction and visibility controls. |

## Examples

### Basic tint swatch

Opens the default circular picker.

::: example color-swatch
:::

### Square accent swatch

Uses the square picker and hides alpha controls.

::: example color-swatch alternate
:::
