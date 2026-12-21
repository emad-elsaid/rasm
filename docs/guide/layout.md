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
| `Fixed` | Use the natural size with an effective weight of zero. |
| `Fill` | Grow into the spare height of a column. |
| `Disabled` | Ignore input until you enable the widget. |
| `Hidden` | Start hidden. |

A typical form row gives the label its natural width and lets the field grow:

```go
row.New(row.Opt{},
	label.New("File", label.Opt{Fixed: true}),
	text.New("", "scene.blend", text.Opt{}),
)
```

## Panels and navigation

- [Panel](/components/panel) lets you collapse, pin, or categorize content.
- [Tabs](/components/tabs) shows one page at a time.
- [SideTabs](/components/side-tabs) provides an icon-oriented page selector.
- [Sidebar](/components/sidebar) groups panels by category.
- [ScrollView](/components/scroll-view) clips taller content to a viewport.

Drag a panel by its header grip to move it along the stack.
Release the grip to drop the panel into the new slot.

## Alignment

`StackOpt.Align` joins children into one block instead of spreading them in the available space:

::: example layout-align
:::

## Units

Rasm uses Blender's theme unit to size widgets:

```go
unit := rasm.Unit() // 18 at scale 1, plus DPI padding
```

Most `Size`, `Rows`, and `Height` options use widget units rather than
pixels. `rasm.SetScale` changes the unit and triggers a relayout.

## Next

- [Widgets](/guide/widgets)
- [Events and State](/guide/events)
- [Separator](/components/separator)
- [Spacer](/components/spacer)
- [Canvas](/components/canvas)
