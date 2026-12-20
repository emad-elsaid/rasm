# sidebar.New

Groups panels into category tabs in an editor sidebar.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `panels` | `...rasm.Widget` | Each panel's `Category` sets its tab. |
| `sidebar.Opt.Current` | `int` | Initial category index; defaults to `0`. |
| `sidebar.Opt.OnChange` | `func(int)` | Called with the new category index. |
| `sidebar.Opt.Opt` | `Opt` | Shared component and motion options. |

## Examples

### Categorized panels

Display panels under their assigned categories.

::: example sidebar
:::

### Select the View category

Set `Current` to start on the second category.

::: example sidebar alternate
:::
