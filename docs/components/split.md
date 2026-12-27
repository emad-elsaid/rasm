# `split.New`

Places two children side by side. `Factor` sets the left child's share of
the available width. Set `Resizable` to drag the gap between the panes.
Double-click the [divider](/components/divider) to restore the initial ratio.
At `0` the right pane takes the full width. At `1` the left pane does.

When you remove a pane, the divider disappears. The split remembers the ratio, including changes made with `SetSplit`, until both panes are present again.

If your widget embeds `split.Split`, call `s.Split.InitFor(s, &s.Left, &s.Right)` with your two initialized pane fields.
Set `InitialRatio` to `0` for the default share of `0.4` or `split.CollapseLeft` to close the left pane.
After initialization, call `SetResizable(true)` to insert the divider or `SetResizable(false)` to cancel a drag and remove it.
Use `ReplacePane(old, next)` to swap a dynamic pane without changing the ratio. Fixed pane fields stay with their owner.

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
