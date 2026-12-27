# `sidetabs.New`

Shows one page alongside a vertical, icon-oriented page selector.

When layout hides a page, it commits the active edit and clears focus on that page.
Selecting the page again respects its `SetVisible` setting.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `pages` | `[]sidetabs.SideTab` | Each page has an `Icon`, `Title`, and `Page`. `Group` starts a group. |
| `sidetabs.Opt.Current` | `int` | Initially selected page index. Defaults to `0`. |
| `sidetabs.Opt.OnChange` | `func(int)` | Called with the new selected index. |
| `sidetabs.Opt.Opt` | `Opt` | Shared component options. |

## Examples

### Basic side tabs

Select a page from a vertical icon strip.

::: example side-tabs
:::

### Start on the third page {#start-on-material}

Set `Current` to `2` to show **Material** initially.

::: example side-tabs alternate
:::
