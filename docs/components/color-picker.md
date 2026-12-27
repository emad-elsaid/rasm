# Color picker {#colorpicker}

A color swatch that opens Blender’s full color picker popup.

`colorpicker.New(swatch)` builds a popup for an existing swatch. To open it on click, construct the swatch with `swatch.New(label, value, opt)` as shown below.

To configure the picker directly, pass `&colorpicker.ColorPicker{Swatch: swatch}` to `ctx.Popups.Open` with the swatch as the anchor.
The picker shares its color with two fixed controls, `Area` and `Strip`. The square uses a hue strip, and the wheel uses a value strip.
`AlphaSlider` is `nil` when the swatch hides the alpha channel. Closing the popup releases the picker and ends any active color sampling.

To link [color controls](/components/hsv-control), pass the same `hsvcontrol.Picker` to each call to `hsvcontrol.New`. Use a `*colorpicker.ColorPicker` or implement `HSV() [3]float32` and `SetHSV(h, s, v float32)` on your own type.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `label` | `string` | Visible label. |
| `value` | `colors.Color` | Initial red, green, blue, and alpha values. Use `colors.Color3(r, g, b)` for an opaque color. |
| `opt` | `swatch.Opt` | Picker settings and shared widget options. |
| `Picker` | `string` | `"circle"` by default or `"square"`. |
| `NoAlpha` | `bool` | Hides alpha controls. |
| `OnChange` | `func(colors.Color)` | Called when the color changes. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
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
