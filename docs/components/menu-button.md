# Menu button

Creates a labeled pulldown menu.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Tooltip` | `rasm.Widget` | Hint to show on hover. Use `tooltip.Text("…")` for text. |
| `menubutton.New(text, items, opt)` | `string, []menu.Item, menubutton.Opt` | Creates a pulldown. |
| `Icon` | `icons.Icon` | Optional icon. |
| `Opt` | `rasm.Opt` | Supports `Disabled`, `Hidden`, `Events`, and `ViewEvents`. |
| `menu.Item.Text` | `string` | Item label. `"-"` creates a separator. |
| `menu.Item.Icon` | `icons.Icon` | Item icon. |
| `menu.Item.Shortcut` | `string` | Shortcut label. |
| `menu.Item.Description` | `string` | Description retained on the Go side. |
| `menu.Item.Checked` | `*bool` | Pass `nil` to omit the checkbox or a pointer to show its value. |
| `menu.Item.Disabled` | `bool` | Disables the item. |
| `menu.Item.OnClick` | `func()` | Callback for selecting the item. |
| `menu.Item.Sub` | `[]menu.Item` | Nested submenu items. |
| `menu.Item.Data`, `Ref` | `any` | Popup-pick or event-call payload. |

## Examples

### Basic edit menu

The **Undo** command runs a callback. **Redo** is unavailable.

::: example menu-button
:::

### File menu with submenu

Adds an icon and nested export choices.

::: example menu-button alternate
:::
