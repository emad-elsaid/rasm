# Layout

Layout is a tree of containers. Rasm decides each child's width and height
from its natural size and its weight, then arranges the children in order.

::: example layout
:::

## Containers

- [Column](/components/column) stacks children vertically.
- [Row](/components/row) places children horizontally.
- [Box](/components/box) adds a themed background and padding.
- [Grid](/components/grid) flows children in order through equal-width columns.
- [Split](/components/split) places two panes side by side in a proportion set by `Factor`.

## Sizing rules

Components that embed `rasm.Opt` accept these shared fields directly:

| Field | Meaning |
|---|---|
| `Weight` | Share of the spare space in a row or column. `0` keeps the toolkit default of 1. |
| `Fixed` | Ask for the natural size instead of sharing space (weight 0). |
| `Fill` | Grow into the spare height of a column. |
| `Disabled` | Start disabled. |
| `Hidden` | Start hidden. |

A typical form row gives the label its natural width and lets the field grow:

```go
row.New(row.Opt{},
	label.New("File", label.Opt{Fixed: true}),
	text.New("", "scene.blend", text.Opt{}),
)
```

## Panels and navigation

- [Panel](/components/panel) is collapsible and can be pinned or categorized.
- [Tabs](/components/tabs) shows one page at a time.
- [SideTabs](/components/side-tabs) provides an icon-oriented page selector.
- [Sidebar](/components/sidebar) groups panels by category.
- [ScrollView](/components/scroll-view) clips taller content to a viewport.

Panels can be reordered by dragging their header grip; they float along their
stack and drop into the new slot on release.

## Alignment

`StackOpt.Align` joins children into one block instead of spreading them in the available space:

::: example layout-align
:::

## Units

Blender's UI is built on a theme unit:

```go
unit := rasm.Unit() // 18 at scale 1, plus DPI padding
```

Most `Size`, `Rows` and `Height` options are expressed in widget units, not
pixels. `rasm.SetScale` changes the unit and triggers a relayout.

## Next

- [Widgets](/guide/widgets)
- [Events and State](/guide/events)
- [Separator](/components/separator)
- [Spacer](/components/spacer)
- [Canvas](/components/canvas)
