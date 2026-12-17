# panel.NewSideTabs

Shows one page alongside a vertical, icon-oriented page selector.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `pages` | `[]panel.SideTab` | `Icon`, `Title`, `Page`; `Group` starts a group. |
| `TabsOpts.Current` | `int` | Initially selected page index; defaults to `0`. |
| `TabsOpts.OnChange` | `func(int)` | Called with the new selected index. |
| `TabsOpts.Opts` | `Opts` | Shared component and motion options. |

## Examples

### Basic side tabs

Select a page from a vertical icon strip.

::: example side-tabs
:::

### Start on Material

Set `Current` to show the third page initially.

::: example side-tabs alternate
:::
