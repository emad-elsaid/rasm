# Menu button

Creates a labeled pulldown menu.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `menubutton.New(text, items, opt)` | `string, []MenuItem, menubutton.Opt` | Creates a pulldown. |
| `Icon` | `*icons.Icon` | Optional icon. |
| `Opt` | `rasm.Opt` | Supports `Desc`, `Weight`, `Fixed`, `Fill`, `Disabled`, `Hidden`, `Events`, `ViewEvents`, `Initial`, `Animate`, and `Transition`. |
| `MenuItem.Text` | `string` | Item label. `"-"` creates a separator. |
| `MenuItem.Icon` | `*icons.Icon` | Item icon. |
| `MenuItem.Shortcut` | `string` | Shortcut label. |
| `MenuItem.Description` | `string` | Description retained on the Go side. |
| `MenuItem.Checked` | `*bool` | Pass `nil` to omit the checkbox or a pointer to show its value. |
| `MenuItem.Disabled` | `bool` | Disables the item. |
| `MenuItem.OnClick` | `func()` | Callback for selecting the item. |
| `MenuItem.Sub` | `[]MenuItem` | Nested submenu items. |
| `MenuItem.Data`, `Ref` | `any` | Popup-pick or event-call payload. |

## Examples

### Basic edit menu

The **Undo** command runs a callback. **Redo** is unavailable.

::: example menu-button
:::

### File menu with submenu

Adds an icon and nested export choices.

::: example menu-button alternate
:::
