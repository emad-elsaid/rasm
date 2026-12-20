# scroll.New

Clips a taller child to a fixed viewport. `Rows` sets viewport height
in widget units; `Height` specifies viewport pixels.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `scroll.New` | `rasm.Widget, scroll.Opt` | Child and viewport options. |
| `scroll.Opt.Opt` | `Opt` | Shared component and motion options. |
| `scroll.Opt.Rows` | `*float64` | Height in units; nil defaults to 8. |
| `scroll.Opt.Height` | `int` | Pixel height; positive values override `Rows`. |

## Examples

### Default viewport

The default view clips a short list to its configured row height.

::: example scroll-view
:::

### Short three-row viewport

An explicit row count makes the list require scrolling.

::: example scroll-view alternate
:::
