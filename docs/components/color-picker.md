# ColorPicker

A color swatch that opens Blender’s full color picker popup.

`colorpicker.New(swatch)` builds a popup for an existing swatch. To open it on click, construct the swatch with `swatch.New(label, value, opt)` as shown below.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `label` | `string` | Visible label. |
| `value` | `kit.Color` | Initial RGBA color; `kit.Color3(r, g, b)` creates opaque RGB. |
| `opt` | `swatch.Opt` | Picker settings and shared widget options. |
| `Picker` | `string` | `"circle"` by default or `"square"`. |
| `NoAlpha` | `bool` | Hides alpha controls. |
| `OnChange` | `func(kit.Color)` | Called when the color changes. |
| `Desc` | `string` | Shared tooltip description. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Shared layout sizing controls. |
| `Disabled`, `Hidden` | `bool`, `bool` | Shared initial interaction and visibility controls. |

## Examples

### Basic color picker

Opens the default circular color picker.

::: example color-picker
:::

### Square accent picker

Uses square controls and hides alpha controls.

::: example color-picker alternate
:::
