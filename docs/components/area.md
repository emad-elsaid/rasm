# Area

An area shows an editor name, a main body, an optional header, and
optional named regions. Use `SplitArea`, `JoinArea`, `DockArea`,
`SwapArea`, and `CloseArea` to rearrange areas.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `editor` | `string` | Name shown for this editor area. |
| `body` | `rasm.Widget` | Main area content; may be nil. |
| `regions` | `...rasm.Widget` | Optional named region nodes and options. |
| `area.Opt.Header` | `[]rasm.Widget` | Header children; nil omits the header. |

`area.New(editor, body, opt, regions...)` creates an area. `screen.SplitArea`
returns the new area or nil; rearrangement operations return success.
`DockArea` accepts the `DockLeft`, `DockRight`, `DockTop`,
`DockBottom`, or `DockCenter` constants.

## Examples

### Header and body

The area has a small editor header above its content.

::: example area
:::

### Header with alternate editor

This version uses a different editor title and header controls.

::: example area alternate
:::
