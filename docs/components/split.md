# `split.New`

Places two children side by side. `Factor` sets the left child's share of
the available width. Set `Resizable` to drag the gap between the panes.
Double-click the [divider](/components/divider) to restore the initial ratio.
At `0` the right pane takes the full width. At `1` the left pane does.

For a standalone split, set `s := split.Split{Left: &left, Right: &right, Resizable: true}` and add `&s` to the parent.
The parent calls `s.Init()` once. It reads and clears `Left` and `Right`. Use `Child(i)` to read the current children in display order.

If your widget embeds `split.Split`, call `s.Split.InitFor(s, &s.Left, &s.Right)` in its `Init` method.
These pane fields stay with their owner when you add or remove the divider.
Set `InitialRatio` to `0` for the default share of `0.4` or `split.CollapseLeft` to close the left pane.

Assign `Resizable` and call `Relayout()` to apply the change during the next layout.
To update `Resizable` and the divider immediately, call `SetResizable(true)` to insert the divider or `SetResizable(false)` to remove it.
Removing the divider cancels an active drag. Explicit spacing in pixels or layout units survives both operations.

Use `ReplacePane(old, next)` to swap a dynamic pane. Call `s.Remove(pane)` before moving the pane to another parent.
Removing or replacing a pane during a drag restores the ratio from the start of the drag.
With one pane, the divider disappears. The split remembers the ratio, including changes made with `SetSplit`, until both panes are present again.

Use `s.Move(pane, index)` to reorder dynamic panes without interrupting an edit. Each pane keeps its weight.
The right pane has index `2` with a divider and `1` without one. The divider stays between the panes.

For a resizable split, call `panes.Divider().SetTooltip(tooltip.Text("Drag to resize"))` to add a hint to the handle. `Divider()` returns `nil` for a fixed split.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `left`, `right` | `rasm.Widget` | The two children, in display order. |
| `split.Opt.Factor` | `*float64` | Left pane’s share. Use `nil` for the default of `0.4`. |
| `split.Opt.Resizable` | `bool` | Enables resizing when the gap has a positive width. |
| `split.Opt.MinPaneUnits` | `float32` | Minimum pane width during a drag, in layout units. By default, dragging keeps one pixel of each pane visible. |
| `split.Opt.Opt` | `Opt` | Shared component options. |
| `split.Opt.Align` | `bool` | Joins children into one aligned block. |
| `split.Opt.Spacing` | `*int` | Gap in pixels. Defaults to half a layout unit for resizable panes and the theme gap otherwise. |
| `split.Opt.Padding` | `int` | Inner padding in pixels. |

## Examples

### Default split

The panes use the default left-side fraction of 0.4.

::: example split
:::

### Wider left pane

Drag the divider to change the initial 65% share of the left pane.

::: example split alternate
:::
