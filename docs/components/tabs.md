# panel.NewTabsWith

Shows one page at a time beneath a horizontal tab strip.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `pages` | `[]panel.Tab` | Pages with `Title` and `Page`; nil pages are empty. |
| `TabsOpts.Current` | `int` | Initially selected page index; defaults to `0`. |
| `TabsOpts.OnChange` | `func(int)` | Called with the new selected index. |
| `TabsOpts.Opts` | `Opts` | Shared component and motion options. |

## Examples

### Basic tabs

Two pages with the first page selected.

::: example tabs
:::

### Start on the second page

Use `Current` to select a different initial page.

::: example tabs alternate
:::
