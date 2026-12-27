# Color swatch {#colorswatch}

Click the swatch to open a color picker and adjust the color and opacity.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Label` | `string` | Visible label. |
| `Color` | `colors.Color` | Initial red, green, blue, and alpha values. Use `colors.Color3(r, g, b)` for an opaque color. |
| `Square` | `bool` | Use a square picker instead of the wheel. |
| `NoAlpha` | `bool` | Hides alpha controls. |
| `OnChange` | `func(colors.Color)` | Called when the color changes. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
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
