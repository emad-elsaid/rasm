# `PieMenuShow`

Opens a radial menu centered around the supplied point. Use `rasm.PlaceNone` for pointer placement.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `PieMenuShow(ctx, items, title, atX, atY)` | `*rasm.Context, []MenuItem, string, int, int` | Opens the pie menu. Returns `nil` for a `nil` context. |
| `items` | `[]MenuItem` | Uses the same callbacks and payloads as a regular menu. |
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
