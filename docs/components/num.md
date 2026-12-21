# Num

Use `number.New` for both integer and floating-point fields. Set `Integer` to enable integer mode.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `label` | `string` | Field label. |
| `value` | `float64` | Initial value. |
| `Min`, `Max` | `*float64` | Optional numeric bounds. |
| `Step` | `*float64` | Drag and keyboard increment. |
| `Precision` | `*int` | Decimal places displayed. |
| `Integer` | `bool` | Explicitly request integer mode. |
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

### Floating-point sample count

A floating-point value starts with fractional number behavior.

::: example num
:::

### Integer sample count

Setting `Integer: true` selects integer mode. You can still set the bounds.

::: example num alternate
:::
