# Number slider {#numberslider}

Use `slider.New` to show a numeric value as a filled track.
The default range runs from 0 to 1.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `label` | `string` | Field label. |
| `value` | `float64` | Initial value. |
| `Min`, `Max` | `*float64` | Optional range bounds. Defaults are 0 and 1. |
| `Step` | `*float64` | Keyboard increment. Defaults to 0.01 for decimals and 1 for integers. |
| `Precision` | `*int` | Decimal places displayed. |
| `Integer` | `bool` | Use integer formatting and behavior. |
| `Default` | `*float64` | Value restored by reset. |
| `Suffix` | `string` | Text displayed after the value. |
| `OnChange` | `func(float64)` | Called with the changed value. |
| `Desc` | `string` | Shared option: tooltip description. |
| `Weight` | `float64` | Shared option: row share. Zero keeps the default. |
| `Fixed` | `bool` | Shared option: use natural row width. |
| `Fill` | `bool` | Shared option: grow into spare column height. |
| `Disabled` | `bool` | Shared option: start with input turned off. |
| `Hidden` | `bool` | Shared option: start hidden. |
| `Events` | `bool` | Shared option: forward raw input events. |
| `ViewEvents` | `bool` | Shared option: report view changes. |
| `Initial` | `map[int]any` | Shared option: initial motion values. |
| `Animate` | `map[int]any` | Shared option: target motion values. |
| `Transition` | `map[string]any` | Shared option: motion transition settings. |

## Examples

### Default-range slider

A fractional value in the default 0..1 range.

::: example number-slider
:::

### Signed angle slider

Set a signed range and show the unit after the value.

::: example number-slider alternate
:::
