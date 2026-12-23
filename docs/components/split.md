# `split.New`

Places two children side by side. `Factor` sets the left child's share of
the available width. The gap between the children is spacing, not a drag handle.
At `0` the right pane takes the full width. At `1` the left pane does.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `left`, `right` | `rasm.Widget` | The two children, in display order. |
| `split.Opt.Factor` | `*float64` | Left pane’s share. Use `nil` for the default of `0.4`. |
| `split.Opt.StackOpt` | `StackOpt` | Shared sizing and layout options. |
| `StackOpt.Opt` | `Opt` | Shared component and motion options. |
| `StackOpt.Align` | `bool` | Joins children into one aligned block. |
| `StackOpt.Spacing` | `*int` | Gap in pixels. Use `nil` for the theme gap. |
| `StackOpt.Padding` | `int` | Inner padding in pixels. |

## Examples

### Default split

The panes use the default left-side fraction of 0.4.

::: example split
:::

### Wider left pane

The configured factor gives the left pane 65 percent.

::: example split alternate
:::
