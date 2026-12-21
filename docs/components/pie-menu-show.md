# `pie.Show`

Opens a radial menu centered around the supplied point. Use `rasm.PlaceNone` for pointer placement.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `pie.Show(ctx, items, title, atX, atY)` | `*rasm.Context, []menu.Item, string, int, int` | Opens the pie menu. Does nothing for a `nil` context. |
| `items` | `[]menu.Item` | Uses the same callbacks and payloads as a regular menu. |
| `title` | `string` | Menu title. |
| `atX`, `atY` | `int` | Screen position. `rasm.PlaceNone` uses the pointer. |

## Examples

### Basic transform pie

Shows four common tools around the pointer position.

::: example pie-menu-show
:::

### Named selection pie

Uses a different set of commands and an explicit screen position.

::: example pie-menu-show alternate
:::
