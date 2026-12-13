# Layout

Feature examples use `github.com/emad-elsaid/bui-go/ui/widgets`.

Layout is a tree of containers. The kit decides each child's width and height
from its natural size and its weight, then arranges the children in order.

::: example layout
:::

## Columns and rows

::: example layout-column-row
:::

A column stacks children vertically. A row places them horizontally. `Padding`
is inside the container; `Spacing` is the gap between children in pixels.

## Sizing rules

Every component has `Opts` embedded, so these fields are available everywhere:

| Field | Meaning |
|---|---|
| `Weight` | Share of the spare space in a row or column. `0` keeps the kit default of 1. |
| `Fixed` | Ask for the natural size instead of sharing space (weight 0). |
| `Fill` | Grow into the spare height of a column. |
| `Disabled` | Start disabled. |
| `Hidden` | Start hidden. |

A typical form row gives the label its natural width and lets the field grow:

```go
ui.Row(
	widgets.Label("File", widgets.LabelOpts{Opts: ui.Opts{Fixed: true}}),
	widgets.TextField("", "scene.blend", widgets.TextOpts{}),
)
```

## Panels, tabs and scroll views

::: example panels
:::

`Panel` has a header, a collapsible body and an optional pin. `Tabs` shows one
page at a time. `ScrollView` gives a fixed viewport to a taller child, and reserves its scrollbar lane only while the content scrolls. Drag a
panel by its header grip to reorder it: the panel floats under the pointer
along its stack (down a column, sideways in a row or split) and drops into the
new slot on release.

## Splits and grids

::: example split
:::

::: example layout-basics
:::

`Split` takes a factor in `0..1`; `0.35` gives the left side 35% of the space.
`Grid` wraps children into a fixed number of columns.

## Boxes and alignment

`ui.Box` is a padded column with the theme's box background. `Align` joins the
children into one block instead of spreading them:

::: example layout-align
:::

## Units

Blender's UI is built on a theme unit:

```go
unit := kit.Unit() // 18 at scale 1, plus DPI padding
```

Most `Size`, `Rows` and `Height` options are expressed in widget units, not
pixels. `kit.SetScale` changes the unit and triggers a relayout.

## Next

- [Widgets](/guide/widgets)
- [Events and State](/guide/events)
