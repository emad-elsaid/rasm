# `split.New`

Places two children side by side. `Factor` sets the left child's share of
the available width. Set `Resizable` to drag the gap between the panes.
Double-click the [divider](/components/divider) to restore the initial ratio.
At `0` the right pane takes the full width. At `1` the left pane does.

When you remove a pane, the divider disappears. The split remembers the ratio, including changes made with `SetSplit`, until both panes are present again.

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
