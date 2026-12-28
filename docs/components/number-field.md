# Number field {#numberfield}

Use `number.Number` to edit a floating-point value. Drag to adjust it, or activate the field to enter
a number or expression.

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
| `Units` | `map[string]float64` | Alternate input suffixes and positive multipliers in the displayed unit. |
| `OnChange` | `func(float64)` | Called with the changed value. |
| `OnScrubStart` | `func() func()` | Called before the first value change of a scrub. Return a rollback function for external state or `nil`. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled` | `bool` | start with input turned off. |
| `Hidden` | `bool` | start hidden. |
| `Events` | `bool` | forward raw input events. |
| `ViewEvents` | `bool` | report view changes. |

Set `field.Mixed` when the number represents differing values. The editor
starts blank and valid input triggers `OnChange` even if the result equals
the displayed value. Clear `Mixed` once the values agree. On cancellation,
the scrub rollback runs before the field restores its starting number.

## Examples

### Basic floating-point field

A minimal field with its default formatting.

::: example number-field
:::

### Length with unit conversion

Enter `250 cm` or `2 * 125cm` to set the length to `2.5 m`. The trailing
unit applies to the entire expression. Bare values use the display unit.

::: example number-field alternate
:::
