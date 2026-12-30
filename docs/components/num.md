# Num

Use `number.Number` for both integer and floating-point fields. Set `Integer` to enable integer mode.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Label` | `text.Text` | Field label. |
| `Value` | `float64` | Initial value. |
| `Vmin`, `Vmax` | `float64` | Numeric bounds. Set `HasMin` or `HasMax` for a bound of zero. |
| `Step` | `float64` | Keyboard increment. Use `number.NoStep` to turn off stepping. |
| `Precision` | `int` | Decimal places. Use `number.NoDecimals` to show none. |
| `Integer` | `bool` | Explicitly request integer mode. |
| `Defval` | `float64` | Set `DefaultSet` to use this reset value. Otherwise, reset restores the initial value. |
| `Suffix` | `string` | Text displayed after the value. |
| `OnChange` | `func(float64)` | Called with the changed value. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled` | `bool` | start with input turned off. |
| `Hidden` | `bool` | start hidden. |
| `Events` | `bool` | forward raw input events. |
| `ViewEvents` | `bool` | report view changes. |

## Examples

### Floating-point sample count

A floating-point value starts with fractional number behavior.

::: example num
:::

### Integer sample count

Setting `Integer: true` selects integer mode. The field rounds values to the
nearest integer within the bounds. A range that contains no integer causes a panic.

::: example num alternate
:::
