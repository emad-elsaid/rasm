# SearchField

A search-oriented single-line text field.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `value` | `string` | Initial query. |
| `options` | `TextOpts` | Optional search and shared widget settings. |
| `Placeholder` | `string` | Hint text; an empty value uses the kit's Search default. |
| `Icon` | `string` | Leading icon name. |
| `Live` | `bool` | Enables updates while typing. |
| `OnChange` | `func(string)` | Called when the query changes. |
| `Desc` | `string` | Shared tooltip description. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Shared layout sizing controls. |
| `Disabled`, `Hidden` | `bool`, `bool` | Shared initial interaction and visibility controls. |

## Examples

### Basic search

Shows the kit's default search placeholder.

::: example search-field
:::

### Live object filter

Adds a query, custom placeholder, and search icon.

::: example search-field alternate
:::
