# `tabs.New`

Shows one page at a time beneath a horizontal tab strip.

When layout hides a page, it commits the active edit and clears focus on that page.
Selecting the page again respects its `SetVisible` setting.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `pages` | `[]tabs.Tab` | Pages with `Title` and `Page`. A `nil` page shows no content. |
| `tabs.Opt.Current` | `int` | Initially selected page index. Defaults to `0`. |
| `tabs.Opt.OnChange` | `func(int)` | Called with the new selected index. |
| `tabs.Opt.Opt` | `Opt` | Shared component options. |

## Examples

### Basic tabs

Two pages with the first page selected.

::: example tabs
:::

### Start on the second page

Use `Current` to select a different initial page.

::: example tabs alternate
:::
