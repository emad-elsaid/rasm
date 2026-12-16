# NumberField

A scrubbable floating-point field. Drag to adjust it, or activate it to enter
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
| `OnChange` | `func(float64)` | Called with the changed value. |
| `Desc` | `string` | Shared option: tooltip description. |
| `Weight` | `float64` | Shared option: row share; zero keeps default. |
| `Fixed` | `bool` | Shared option: use natural row width. |
| `Fill` | `bool` | Shared option: grow into spare column height. |
| `Disabled` | `bool` | Shared option: start disabled. |
| `Hidden` | `bool` | Shared option: start hidden. |
| `Events` | `bool` | Shared option: forward raw input events. |
| `ViewEvents` | `bool` | Shared option: report view changes. |
| `Initial` | `map[string]any` | Shared option: initial motion values. |
| `Animate` | `map[string]any` | Shared option: target motion values. |
| `Transition` | `map[string]any` | Shared option: motion transition settings. |

## Examples

### Basic floating-point field

A minimal field with its default formatting.

::: example number-field
:::

### Bounded scale field

Use bounds, fractional steps, precision, and a unit suffix.

::: example number-field alternate
:::
