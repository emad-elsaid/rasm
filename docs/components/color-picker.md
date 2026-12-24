# Color picker {#colorpicker}

A color swatch that opens Blender’s full color picker popup.

`colorpicker.New(swatch)` builds a popup for an existing swatch. To open it on click, construct the swatch with `swatch.New(label, value, opt)` as shown below.

To share a color across `hsvcircle`, `hsvsquare`, `huestrip`, and `valuestrip`, pass the same `hsvcontrol.Picker` to each constructor. Use a `*colorpicker.ColorPicker` or implement `HSV() [3]float32` and `SetHSV(h, s, v float32)` on your own type.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `label` | `string` | Visible label. |
| `value` | `rasm.Color` | Initial red, green, blue, and alpha values. Use `rasm.Color3(r, g, b)` for an opaque color. |
| `opt` | `swatch.Opt` | Picker settings and shared widget options. |
| `Picker` | `string` | `"circle"` by default or `"square"`. |
| `NoAlpha` | `bool` | Hides alpha controls. |
| `OnChange` | `func(rasm.Color)` | Called when the color changes. |
| `Desc` | `string` | Shared tooltip description. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Shared layout sizing controls. |
| `Disabled`, `Hidden` | `bool`, `bool` | Shared initial interaction and visibility controls. |

## Examples

### Basic color picker

Click the swatch to open the circular picker. The `ColorPickerOpener` callback
shows how to build a fresh picker from the current color each time.

::: example color-picker
:::

### Square accent picker

Uses square controls and hides alpha controls.

::: example color-picker alternate
:::
