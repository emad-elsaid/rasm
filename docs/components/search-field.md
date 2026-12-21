# Search field {#searchfield}

Use `search.New` to let users enter a search query on one line.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `value` | `string` | Initial query. |
| `opt` | `search.Opt` | Optional search and shared widget settings. |
| `Placeholder` | `string` | Hint text displayed when the query is empty. |
| `Icon` | `*icons.Icon` | Leading icon. |
| `Live` | `bool` | Enables updates while typing. |
| `OnChange` | `func(string)` | Called when the query changes. |
| `Desc` | `string` | Shared tooltip description. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Shared layout sizing controls. |
| `Disabled`, `Hidden` | `bool`, `bool` | Shared initial interaction and visibility controls. |

## Examples

### Basic search

Type a query to replace the “Search” hint.

::: example search-field
:::

### Live object filter

The initial query `c` matches Cube and Camera. Clear it to see all four
objects, then type `light` to narrow the results as you type.

::: example search-field alternate
:::
