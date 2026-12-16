# TextArea

A multi-line text editor.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `value` | `string` | Initial text. |
| `options` | `TextAreaOpts` | Optional editor and shared widget settings. |
| `Rows` | `int` | Natural height in lines; zero keeps the kit default of 8. |
| `OnChange` | `func(string)` | Called when the text changes. |
| `Desc` | `string` | Shared tooltip description. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Shared layout sizing controls. |
| `Disabled`, `Hidden` | `bool`, `bool` | Shared initial interaction and visibility controls. |

## Examples

### Basic notes editor

Uses the default editor height.

::: example text-area
:::

### Taller editor

Sets an explicit six-line natural height.

::: example text-area alternate
:::
