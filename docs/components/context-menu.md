# Context menu

Open a menu from a node press handler, positioning it at the pointer.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `rasm.On(node, handlers)` | `rasm.Widget, rasm.Handlers` | Registers the press handler on the target. |
| `Press` | `func(rasm.Widget, int, int, int, int)` | Receives node, event type, button, and pointer coordinates. |
| `button` | `int` | Value `2` identifies the secondary-button press. |
| `menu.Show(ctx, owner, items, opts)` | `*rasm.Context, rasm.Widget, []menu.Item, menu.Opts` | Opens the menu. Set `At` to the pointer coordinates. |
| `Title`, `At`, `OnPick` | `string, *[2]int, func(string)` | Menu title, optional position, and plain-item callback. |

## Examples

### Object context menu

Right-click the label to open Inspect and Duplicate actions.

::: example context-menu
:::

### Canvas context menu

Right-click to open canvas actions with a meaningful selection callback.

::: example context-menu alternate
:::
