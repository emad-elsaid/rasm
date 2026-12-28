# Int

A numeric field initialized in integer mode with `number.Number{Integer: true}`. Integer mode
defaults to step 1 and precision 0.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Label` | `text.Text` | Field label. |
| `Value` | `float64` | Initial integer value. |
| `Vmin`, `Vmax` | `float64` | Numeric bounds. Set `HasMin` or `HasMax` for a bound of zero. |
| `Step` | `float64` | Keyboard increment. Use `number.NoStep` to turn off stepping. |
| `Precision` | `int` | Decimal places. Use `number.NoDecimals` to show none. |
| `Integer` | `bool` | Integer mode. This example uses `true`. |
| `Defval` | `float64` | Set `DefaultSet` to use this reset value. Otherwise, reset restores the initial value. |
| `Suffix` | `string` | Text displayed after the value. |
| `OnChange` | `func(float64)` | Called with the changed value. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled` | `bool` | Block interaction with the field at startup. |
| `Hidden` | `bool` | start hidden. |
| `Events` | `bool` | forward raw input events. |
| `ViewEvents` | `bool` | report view changes. |

## Examples

### Basic integer field

An integer field with no additional constraints.

::: example int
:::

### Bounded copy count

Constrain the count and append a descriptive suffix.

::: example int alternate
:::
