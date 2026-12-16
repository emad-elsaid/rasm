# Label

Displays static text, optionally with an icon.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `text` | `string` | Text to display. |
| `Icon` | `string` | Optional Blender icon name. |
| `Align` | `core.Align` | `core.AlignLeft`, `core.AlignCenter`, or `core.AlignRight`. |
| `Color` | `*core.Color` | Optional text color. |
| `Bold` | `bool` | Draw text in bold. |
| `Desc` | `string` | Shared option: tooltip description. |
| `Disabled`, `Hidden` | `bool` | Shared options: disable or hide the node. |
| `Weight` | `float64` | Shared option: row share; zero keeps the default. |
| `Fixed`, `Fill` | `bool` | Shared options: keep natural width or fill column height. |
| `Events`, `ViewEvents` | `bool` | Shared options: forward input or report scroll changes. |
| `Initial`, `Animate`, `Transition` | `map[string]any` | Shared motion-property options. |

## Examples

### Status label

An icon and bold text make the status easy to scan.

::: example label
:::

### Muted centered label

Centers the text and changes its color.

::: example label alternate
:::
