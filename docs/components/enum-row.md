# Enum row {#enumrow}

An inline row of joined buttons for choosing one enum item.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `label` | `string` | Visible label. |
| `items` | `[]string` | Available item names. |
| `value` | `string` | Initial selection. Use a value from `items`. |
| `opt` | `enum.Opt` | Optional row and shared widget settings. |
| `Icons` | `[]icons.Icon` | Optional icons in the same order as `items`. Use `icons.Icon{}` to omit an item's icon. |
| `Vertical` | `bool` | Stacks the choices vertically. |
| `IconOnly` | `bool` | Shows icons without item text. |
| `OnChange` | `func(string)` | Called with the selected item. |
| `Desc` | `string` | Shared tooltip description. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Shared layout sizing controls. |
| `Disabled`, `Hidden` | `bool`, `bool` | Shared initial interaction and visibility controls. |

## Examples

### Basic axis selector

Presents the three choices in a joined horizontal row.

::: example enum-row
:::

### Vertical axis selector

Stacks the same choices vertically and selects Y.

::: example enum-row alternate
:::
