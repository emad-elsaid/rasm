# panel.NewPanel

Creates a collapsible titled panel; children are placed in its body.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `NewPanel(title, children...)` | `string, ...kit.Widget` | Default setup. |
| `NewPanelWith` | `string, PanelOpts, ...kit.Widget` | Panel with options. |
| `PanelOpts.Opts` | `Opts` | Shared component and motion options. |
| `PanelOpts.Icon` | `string` | Icon name for the panel header. |
| `PanelOpts.Collapsed` | `bool` | Starts the panel collapsed. |
| `PanelOpts.Category` | `string` | Sidebar tab where the panel appears. |
| `PanelOpts.Pinned` | `bool` | Shows the panel under every sidebar tab. |
| `PanelOpts.Header` | `[]kit.Widget` | Header widgets placed before the title. |
| `PanelOpts.OnToggle` | `func(bool)` | Called when the panel opens or closes. |
| `PanelOpts.OnPin` | `func(bool)` | Called when pin state changes. |
| `PanelOpts.OnMove` | `func(int, int)` | Called with old and new indices. |

## Examples

### Default panel

The panel displays its child labels in the body.

::: example panel
:::

### Collapsed icon panel

The options add an icon and start the panel collapsed.

::: example panel alternate
:::
