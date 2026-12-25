# Int

A numeric field initialized in integer mode with `number.Opt{Integer: true}`. Integer mode
defaults to step 1 and precision 0.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `label` | `string` | Field label. |
| `value` | `float64` | Initial integer value. |
| `Min`, `Max` | `*float64` | Optional numeric bounds. |
| `Step` | `*float64` | Drag and keyboard increment. |
| `Precision` | `*int` | Decimal places displayed. |
| `Integer` | `bool` | Integer mode. This example uses `true`. |
| `Default` | `*float64` | Value restored by reset. |
| `Suffix` | `string` | Text displayed after the value. |
| `OnChange` | `func(float64)` | Called with the changed value. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled` | `bool` | Block interaction with the field at startup. |
| `Hidden` | `bool` | Shared option: start hidden. |
| `Events` | `bool` | Shared option: forward raw input events. |
| `ViewEvents` | `bool` | Shared option: report view changes. |

## Examples

### Basic integer field

An integer field with no additional constraints.

::: example int
:::

### Bounded copy count

Constrain the count and append a descriptive suffix.

::: example int alternate
:::
