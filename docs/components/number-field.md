# Number field {#numberfield}

Use `number.New` to edit a floating-point value. Drag to adjust it, or activate the field to enter
a number or expression.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `label` | `string` | Field label. |
| `value` | `float64` | Initial value. |
| `Min`, `Max` | `*float64` | Optional numeric bounds. |
| `Step` | `*float64` | Drag and keyboard increment. |
| `Precision` | `*int` | Decimal places displayed. |
| `Integer` | `bool` | Use integer formatting and behavior. |
| `Default` | `*float64` | Value restored by reset. |
| `Suffix` | `string` | Text displayed after the value. |
| `Units` | `map[string]float64` | Alternate input suffixes and positive multipliers in the displayed unit. |
| `OnChange` | `func(float64)` | Called with the changed value. |
| `OnScrubStart` | `func() func()` | Called before the first value change of a scrub. Return a rollback function for external state or `nil`. |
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
