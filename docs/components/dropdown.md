# Dropdown

A menu button for choosing one item from a list.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `label` | `string` | Visible label. |
| `items` | `[]string` | Available item names. |
| `value` | `string` | Initial selection. Use a value from `items`. |
| `opt` | `dropdown.Opt` | Optional menu and shared widget settings. |
| `Icons` | `[]icons.Icon` | Optional icons in the same order as `items`. Use `icons.Icon{}` to omit an item's icon. |
| `IconOnly` | `bool` | Shows icons without item text. |
| `OnChange` | `func(string)` | Called with the selected item. |
| `Desc` | `string` | Shared tooltip description. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Shared layout sizing controls. |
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
