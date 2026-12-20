# Menu bar

Horizontal bar for pulldown menus.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `menubar.New(opt, items...)` | `menubar.Opt, ...rasm.Widget` | Creates a bar from left-side nodes. |
| `Right` | `[]rasm.Widget` | Adds nodes at the far right edge. |
| `Opt` | `rasm.Opt` | Supports `Desc`, `Weight`, `Fixed`, `Fill`, `Disabled`, `Hidden`, `Events`, `ViewEvents`, `Initial`, `Animate`, and `Transition`. |

## Examples

### Basic menu bar

A File menu with a right-aligned status label.

::: example menu-bar
:::

### Menu bar with utility menu

Adds an Edit menu and a distinct status label at the far edge.

::: example menu-bar alternate
:::
