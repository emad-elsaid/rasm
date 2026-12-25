# Area

An area shows an editor name, a main body, an optional header, and
optional named regions. Use `SplitArea`, `JoinArea`, `DockArea`,
`SwapArea`, and `CloseArea` to rearrange areas.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Tooltip` | `string` | Text to show on hover. |
| `editor` | `string` | Name shown for this editor area. |
| `body` | `rasm.Widget` | Main content or `nil`. |
| `area.Opt.Header` | `[]rasm.Widget` | Header children. Pass `nil` to omit the header. |

`area.New(editor, body, opt)` creates an area. The body fills the main region,
even when it's a sidebar widget. Use `view.AddRegion(child, options)` to add
a [named region](/components/region). `screen.SplitArea`
returns the new area or `nil`. The other operations report whether they succeeded.
`DockArea` accepts the `DockLeft`, `DockRight`, `DockTop`,
`DockBottom`, or `DockCenter` constants.

## Examples

### Header and body

A small editor header sits at the top of the area.

::: example area
:::

### Header with alternate editor

This version uses a different editor title and header controls.

::: example area alternate
:::
