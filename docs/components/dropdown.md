# Dropdown

A menu button for choosing one item from a list.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Label` | `string` | Visible label. |
| `Items` | `[]string` | Available item names. |
| `Initial` | `string` | Initial selection. Use a value from `items`. |
| `ItemIcons` | `[]icons.Icon` | Optional icons in the same order as `items`. Use `icons.Icon{}` to omit an item's icon. |
| `IconOnly` | `bool` | Shows icons without item text. |
| `OnChange` | `func(string)` | Called with the selected item. |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `Disabled`, `Hidden` | `bool`, `bool` | Shared initial interaction and visibility controls. |

## Examples

### Basic mode menu

Selects an item from a text menu.

::: example dropdown
:::

### Icon mode menu

Adds item icons and starts with Sculpt selected.

::: example dropdown alternate
:::
