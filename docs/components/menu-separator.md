# Menu separator

Separates related command groups in a menu.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `menu.Separator()` | `menu.Item` | Returns a separator with `Text: "-"`. |
| `menu.Item{Text: "-"}` | `menu.Item` | Equivalent inline separator form. |

## Examples

### File command groups

Separates file creation and opening commands from Quit.

::: example menu-separator
:::

### Edit command groups

Separates clipboard commands from selection commands.

::: example menu-separator alternate
:::
