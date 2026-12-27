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

## Update pages

Use `SetItems` to rename pages in their current order. You can add a page before or after you supply its title.
The strip reserves extra titles for future pages and uses an empty label for a page without a title.

When you move a page, its title and selection follow it.
If you remove the selected page, the strip selects the next surviving page in the original order.
If none follows, the strip keeps the old index or selects the last page if that index exceeds the new range.

`SetCurrent` ignores invalid indexes. These configuration changes don't call `OnChange`.
Use `Select` to notify the handler when the selection changes.

## Examples

### Basic tabs

Two pages with the first page selected.

::: example tabs
:::

### Start on the second page

Use `Current` to select a different initial page.

::: example tabs alternate
:::
