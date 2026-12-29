# `panel.Panel`

`panel.Panel` creates a collapsible panel with a title and places its children in the body.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Content` | `[]rasm.Widget` | Children in display order. |
| `Title` | `text.Text` | Header text. |
| `Icon` | `icons.Icon` | Optional header icon. |
| `Collapsed` | `bool` | Starts the panel collapsed. |
| `Category` | `string` | Sidebar tab where the panel appears. |
| `Pinned` | `bool` | Shows the panel under every sidebar tab. |
| `Header` | `[]rasm.Widget` | Header widgets placed before the title. |
| `OnToggle` | `func(bool)` | Called when the panel opens or closes. |
| `OnPin` | `func(bool)` | Called when pin state changes. |
| `OnMove` | `func(int, int)` | Called on drop with the old and new indices in layout order, before axis reversal. |

Drag the grip across another panel's midpoint to reorder the panels. If
the parent assigns different `flex.Item.Order` values, the dragged panel
joins the other panel's order group. Press Escape to restore the original
order and position.

## Examples

### Default panel

The panel displays its child labels in the body.

::: example panel
:::

### Collapsed icon panel

This panel starts collapsed and shows an icon.

::: example panel alternate
:::
