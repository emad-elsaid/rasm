# Text area {#textarea}

Use `textarea.New` to edit multiple lines of text.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `value` | `string` | Initial text. |
| `opt` | `textarea.Opt` | Optional editor and shared widget settings. |
| `Rows` | `int` | Natural height in lines. Zero keeps the toolkit default of 8. |
| `OnChange` | `func(string)` | Called when the text changes. |
| `Desc` | `string` | Shared tooltip description. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Shared layout sizing controls. |
| `Disabled`, `Hidden` | `bool`, `bool` | Shared initial interaction and visibility controls. |

## Examples

### Three-row text area

Edit the two lines of delivery instructions. Press Enter to add another line.

::: example text-area
:::

### Eight-row text area

The default height is eight rows, leaving room to extend this shot list.

::: example text-area alternate
:::
