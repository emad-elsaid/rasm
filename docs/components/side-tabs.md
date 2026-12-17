# sidetabs.New

Shows one page alongside a vertical, icon-oriented page selector.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `pages` | `[]sidetabs.SideTab` | `Icon`, `Title`, `Page`; `Group` starts a group. |
| `sidetabs.Opt.Current` | `int` | Initially selected page index; defaults to `0`. |
| `sidetabs.Opt.OnChange` | `func(int)` | Called with the new selected index. |
| `sidetabs.Opt.Opt` | `Opt` | Shared component and motion options. |

## Examples

### Basic side tabs

Select a page from a vertical icon strip.

::: example side-tabs
:::

### Start on Material

Set `Current` to show the third page initially.

::: example side-tabs alternate
:::
