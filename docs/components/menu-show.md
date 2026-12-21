# `menu.Show`

Opens a popup menu in a context. A non-nil owner anchors it below that node. `At` supplies an explicit screen position.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `menu.Show(ctx, owner, items, opts)` | `*rasm.Context, rasm.Widget, []menu.Item, menu.Opts` | Opens a popup. Does nothing for a `nil` context. |
| `Title` | `string` | Popup title. |
| `At` | `*[2]int` | Optional screen position. Pass `nil` to open below the owner. |
| `OnPick` | `func(text string)` | Called for plain items. Items with callbacks or payloads keep their own dispatch. |
| `menu.Item` | `menu.Item` | Items support `Text`, `Icon`, `Shortcut`, `Description`, `Checked`, `Disabled`, `OnClick`, `Sub`, `Data`, and `Ref`. |

## Examples

### Positioned actions menu

Opens a titled menu at a screen position and handles plain selections.

::: example menu-show
:::

### Owner-anchored menu

Anchors a command menu to its owner and includes a nested submenu.

::: example menu-show alternate
:::
