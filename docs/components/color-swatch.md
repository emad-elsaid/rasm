# Color swatch {#colorswatch}

Click the swatch to open a color picker and adjust the color and opacity.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `label` | `string` | Visible label. |
| `value` | `rasm.Color` | Initial red, green, blue, and alpha values. Use `rasm.Color3(r, g, b)` for an opaque color. |
| `opt` | `swatch.Opt` | Optional picker and shared widget settings. |
| `Picker` | `string` | `"circle"` by default or `"square"`. |
| `NoAlpha` | `bool` | Hides alpha controls. |
| `OnChange` | `func(rasm.Color)` | Called when the color changes. |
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
