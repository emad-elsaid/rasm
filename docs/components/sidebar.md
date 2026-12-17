# screen.NewSidebarWith

Groups panels into category tabs in an editor sidebar.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `panels` | `[]kit.Widget` | Each panel's `Category` sets its tab. |
| `SidebarOpts.Current` | `int` | Initial category index; defaults to `0`. |
| `SidebarOpts.OnChange` | `func(int)` | Called with the new category index. |
| `SidebarOpts.Opts` | `Opts` | Shared component and motion options. |

## Examples

### Categorized panels

Display panels under their assigned categories.

::: example sidebar
:::

### Select the View category

Set `Current` to start on the second category.

::: example sidebar alternate
:::
