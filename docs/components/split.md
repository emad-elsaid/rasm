# kit.NewSplitWith

Places two children side by side. `Factor` sets the left child's share of
the available width. The gap between the children is spacing, not a drag handle.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `left`, `right` | `kit.Widget` | The two children, in display order. |
| `SplitOpts.Factor` | `*float64` | Left fraction; nil defaults to `0.4`. |
| `SplitOpts.StackOpts` | `StackOpts` | Shared sizing and layout options. |
| `StackOpts.Opts` | `Opts` | Shared component and motion options. |
| `StackOpts.Align` | `bool` | Joins children into one aligned block. |
| `StackOpts.Spacing` | `*int` | Pixel gap; nil keeps the theme gap. |
| `StackOpts.Padding` | `int` | Inner padding in pixels. |

## Examples

### Default split

The panes use the default left-side fraction of 0.4.

::: example split
:::

### Wider left pane

The configured factor gives the left pane 65 percent.

::: example split alternate
:::
