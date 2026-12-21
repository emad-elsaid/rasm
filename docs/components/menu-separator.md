# Menu separator

Separates related command groups in a menu.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `MenuSeparator()` | `MenuItem` | Returns a separator with `Text: "-"`. |
| `MenuItem{Text: "-"}` | `MenuItem` | Equivalent inline separator form. |

## Examples

### File command groups

Separates file creation and opening commands from Quit.

::: example menu-separator
:::

### Edit command groups

Separates clipboard commands from selection commands.

::: example menu-separator alternate
:::
