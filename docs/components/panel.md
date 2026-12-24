# `panel.New`

`panel.New` creates a collapsible panel with a title and places its children in the body.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `panel.New` | `string, panel.Opt, ...rasm.Widget` | Panel with options. |
| `panel.Opt.Opt` | `Opt` | Shared component and motion options. |
| `panel.Opt.Icon` | `icons.Icon` | Icon for the panel header. |
| `panel.Opt.Collapsed` | `bool` | Starts the panel collapsed. |
| `panel.Opt.Category` | `string` | Sidebar tab where the panel appears. |
| `panel.Opt.Pinned` | `bool` | Shows the panel under every sidebar tab. |
| `panel.Opt.Header` | `[]rasm.Widget` | Header widgets placed before the title. |
| `panel.Opt.OnToggle` | `func(bool)` | Called when the panel opens or closes. |
| `panel.Opt.OnPin` | `func(bool)` | Called when pin state changes. |
| `panel.Opt.OnMove` | `func(int, int)` | Called on drop with the old and new indices in layout order, before axis reversal. |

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

The options add an icon and start the panel collapsed.

::: example panel alternate
:::
