# Number slider {#numberslider}

Use `slider.Slider` to show a numeric value as a filled track.
The default range runs from 0 to 1.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Label` | `text.Text` | Field label. |
| `Value` | `float64` | Initial value. |
| `Vmin`, `Vmax` | `float64` | Numeric bounds. Set `HasMin` or `HasMax` for a bound of zero. |
| `Step` | `float64` | Keyboard increment. Use `number.NoStep` to turn off stepping. |
| `Precision` | `int` | Decimal places. Use `number.NoDecimals` to show none. |
| `Integer` | `bool` | Use integer formatting and behavior. |
| `Defval` | `float64` | Set `DefaultSet` to use this reset value. Otherwise, reset restores the initial value. |
| `Suffix` | `string` | Text displayed after the value. |
| `OnChange` | `func(float64)` | Called with the changed value. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled` | `bool` | start with input turned off. |
| `Hidden` | `bool` | start hidden. |
| `Events` | `bool` | forward raw input events. |
| `ViewEvents` | `bool` | report view changes. |

## Examples

### Default-range slider

A fractional value in the default 0..1 range.

::: example number-slider
:::

### Signed angle slider

Set a signed range and show the unit after the value.

::: example number-slider alternate
:::
