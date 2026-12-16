# Area

An area shows an editor name, a main body, an optional header, and
optional named regions. Use `SplitArea`, `JoinArea`, `DockArea`,
`SwapArea`, and `CloseArea` to rearrange areas.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `editor` | `string` | Name shown for this editor area. |
| `body` | `*kit.Node` | Main area content; may be nil. |
| `Header` | `[]*kit.Node` | Optional header children; nil omits header. |
| `regions` | `...RegionSpec` | Optional named region nodes and options. |
| `AreaOpts.Header` | `[]*kit.Node` | Header children; nil omits the header. |

`Area(editor, body, opts, regions...)` creates an area. `SplitArea`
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
