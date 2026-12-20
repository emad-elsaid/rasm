# Menu button

Creates a labeled pulldown menu.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `menubutton.New(text, items, opt)` | `string, []MenuItem, menubutton.Opt` | Creates a pulldown. |
| `Icon` | `string` | Optional icon name. |
| `Opt` | `rasm.Opt` | Supports `Desc`, `Weight`, `Fixed`, `Fill`, `Disabled`, `Hidden`, `Events`, `ViewEvents`, `Initial`, `Animate`, and `Transition`. |
| `MenuItem.Text` | `string` | Item label; `"-"` creates a separator. |
| `MenuItem.Icon` | `string` | Item icon name. |
| `MenuItem.Shortcut` | `string` | Shortcut label. |
| `MenuItem.Description` | `string` | Description retained on the Go side. |
| `MenuItem.Checked` | `*bool` | Nil omits a checkbox; otherwise shows its value. |
| `MenuItem.Disabled` | `bool` | Disables the item. |
| `MenuItem.OnClick` | `func()` | Callback for selecting the item. |
| `MenuItem.Sub` | `[]MenuItem` | Nested submenu items. |
| `MenuItem.Data`, `Ref` | `any` | Popup-pick or event-call payload. |

## Examples

### Basic edit menu

Shows a callback-bearing Undo command and a disabled Redo command.

::: example menu-button
:::

### File menu with submenu

Adds an icon and nested export choices.

::: example menu-button alternate
:::
