# Layout

Each container measures its children and assigns their positions and sizes.
The parent owns the layout settings for each child.

::: example layout
:::

## Containers

- [Column](/components/column) stacks children vertically.
- [Flex](/components/flex) wraps children and distributes space along either axis.
- [Row](/components/row) places children horizontally.
- [Box](/components/box) adds a themed background and padding.
- [Grid](/components/grid) flows children in order through equal-width columns.
- [Split](/components/split) places two panes side by side. `InitialRatio` sets the starting share of the left pane.

## Flex layout

Use `flex.Flex` for a row or column that can wrap, align, grow, or shrink
its children. For example, let a field use the space after a label:

```go
name := rasm.Init(&text.Text{String: "File"})
field := rasm.Init(&textfield.TextField{Text: "scene.blend"})
form := rasm.Init(&flex.Flex{
    Spacing: 8, AlignItems: flex.Center,
    Content: []rasm.Widget{name, field},
})
form.SetItem(field, flex.Item{Grow: 1, Shrink: 1, MinWidth: 80})
```

- `Basis` sets the starting size in pixels. Use `0` for the natural size
  or `flex.ZeroBasis` to divide space from zero.
- `Grow` divides spare space. `Shrink` distributes a shortage in proportion
  to each child's starting size and shrink factor. Both default to zero.
- `Direction` defaults to `flex.Row`. Use `flex.Column` for vertical flow.
- `Justify` distributes space along the main axis. `AlignItems` positions
  children across it. `AlignSelf` overrides that setting for one child.
- `Wrap: flex.Wrap` starts another line when an item no longer fits.
  `AlignContent` positions the lines. `Order` changes placement while
  preserving the tree order.
- `Insets` adds space inside the container. `Margin` adds space around
  one child. Both use `flex.Insets` in pixels.

## Row and column shortcuts

A row uses `flex.Portion(1)` for each child by default. A column keeps
each child's natural height. Set `Items` in child order or call `SetItem`
after adding a child. For example, keep the first child's natural width
and divide the remaining width in a 2:1 ratio:

```go
rasm.Init(&row.Row{
	Items:   []flex.Item{{}, flex.Portion(2), flex.Portion(1)},
	Content: []rasm.Widget{title, editor, preview},
})
```

`flex.Portion(n)` sets `Grow` to `n` and `Basis` to `flex.ZeroBasis`. To animate
growth, call `parent.AnimateGrow(child, anim.New[float32]().To(4))`.
The animation starts at the current growth factor and stops when the child leaves the container.

## Panels and navigation

- [Panel](/components/panel) lets you collapse, pin, or categorize content.
- [Tabs](/components/tabs) shows one page at a time.
- [SideTabs](/components/side-tabs) provides an icon-oriented page selector.
- [Sidebar](/components/sidebar) groups panels by category.
- [ScrollView](/components/scroll-view) clips taller content to a viewport.

Drag a panel by its header grip to move it along the stack.
Release the grip to drop the panel into the new slot.

## Alignment

Unaligned flex layouts use 8 px horizontal and 6 px vertical gaps at scale 1.
Grid uses the same defaults. `Align` on rows and columns, or `Join` on flex
containers, removes the gap and rounds only the outer corners:

::: example layout-align
:::

## Units

Rasm uses a standard widget unit for default sizing:

```go
unit := ctx.Unit() // 28 pixels at scale 1
```

The unit follows UI scale, not font size. Its size is the same for 11, 16,
and 24 point text. The default horizontal text inset is 11 px.
At scale 1, the 28 px unit includes a 26 px interior and two 1 px strokes.
The interior scales continuously. `rd.Px()` gives the stroke width in whole
pixels, so `rd.LayoutUnit()` is `26 × scale + 2 × rd.Px()`.

The unit is a default, not a forced height. `HeightUnits` uses widget units.
Explicit geometry still applies. `Padding` and `Spacing` use pixels.
`ctx.SetScale` changes the unit and triggers a relayout.

`ctx.Unit()` gives the base unit. `rd.LayoutUnit()` also follows the renderer's
view scale. For standard rows with text, `rd.RowHeight()` uses the larger of
`rd.LayoutUnit()` and `rd.LineHeight()`. Widgets can measure captions to fit
larger text. Explicit sizes take precedence.

## Next

- [Widgets](/guide/widgets)
- [Events and State](/guide/events)
- [Separator](/components/separator)
- [Spacer](/components/spacer)
- [Canvas](/components/canvas)
