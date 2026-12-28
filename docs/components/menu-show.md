# `menu.Menu`

Create a `menu.Menu` for each popup. Call `Open` to anchor it below a widget or
`OpenAt` to choose a point in the window. Both methods ignore a `nil` context.
The popup stack frees the menu when it closes.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Open(ctx, owner)` | `*rasm.Context, rasm.Widget` | Opens below the owner and flips to the other side if space is tight. |
| `OpenAt(ctx, owner, x, y)` | `*rasm.Context, rasm.Widget, int, int` | Opens at window coordinates. Use `(0, 0)` for the top left. |
| `Items` | `[]menu.Item` | Actions, separators, and submenus. |
| `Title` | `string` | Popup title. |
| `Current` | `string` | Label of the row to highlight when the menu opens. |
| `History` | `*menu.RecentSearches` | Share recent choices across menus or pass `nil` for private history. |
| `OnPick` | `func(text string)` | Receives the leaf label after the menu closes if the item has no `OnClick`, `Ref`, or `Data`. |

## Examples

### Positioned actions menu

Opens a titled menu at a point in the window and handles plain selections.

::: example menu-show
:::

### Owner-anchored menu

Anchors a command menu to its owner and includes a nested submenu.

::: example menu-show alternate
:::
