# Context menu

Open a menu from a node press handler, positioning it at the pointer.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `rasm.On(node, handlers)` | `rasm.Widget, rasm.Handlers` | Registers the press handler on the target. |
| `Events` | `bool` | Set to `true` so the label receives pointer events. |
| `Press` | `func(rasm.Widget, int, int, int, int)` | Receives the widget, modifiers, button, and local pointer coordinates. |
| `button` | `int` | Value `3` identifies the secondary-button press. |
| `menu.Menu.OpenAt(ctx, owner, x, y)` | `*rasm.Context, rasm.Widget, int, int` | Add the target's position to the local coordinates to open the menu at the pointer. |
| `Title`, `OnPick` | `string, func(string)` | Menu title and callback for plain items. |

## Examples

### Object context menu

Right-click the label to open Inspect and Duplicate actions.

::: example context-menu
:::

### Canvas context menu

Right-click to open canvas actions with a meaningful selection callback.

::: example context-menu alternate
:::
