# `split.Split`

Place two children side by side. `InitialRatio` sets the left child's starting share of
the available width. Set `Resizable` to drag the gap between the panes.
Double-click the [divider](/components/divider) to restore the initial ratio.
Call `SetSplit(0)` to give the right pane the full width or `SetSplit(1)` for the left pane.

When you remove a pane, the divider disappears. The split remembers the ratio, including changes made with `SetSplit`, until both panes are present again.

For a resizable split, call `panes.Divider().SetTooltip(tooltip.Text("Drag to resize"))` to add a hint to the handle. `Divider()` returns `nil` for a fixed split.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Left`, `Right` | `rasm.Widget` | The two children, in display order. |
| `InitialRatio` | `float32` | Left pane’s share. Zero selects 0.4. Use `split.CollapseLeft` to close the left pane. |
| `Resizable` | `bool` | Enables resizing when the gap has a positive width. |
| `MinPaneUnits` | `float32` | Minimum pane width during a drag, in layout units. By default, dragging keeps one pixel of each pane visible. |
| `Align` | `bool` | Joins children into one aligned block. |
| `Spacing` | `int` | Gap in pixels. Zero uses the default gap. Use `flex.NoGap` for no gap. |
| `Padding` | `int` | Inner padding in pixels. |

## Examples

### Default split

The panes use the default left-side fraction of 0.4.

::: example split
:::

### Wider left pane

Drag the divider to change the initial 65% share of the left pane.

::: example split alternate
:::
