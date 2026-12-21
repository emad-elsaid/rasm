# `sidebar.New`

Groups panels into category tabs in an editor sidebar.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `panels` | `...rasm.Widget` | Each panel's `Category` sets its tab. |
| `sidebar.Opt.Current` | `int` | Initial category index. Defaults to `0`. |
| `sidebar.Opt.OnChange` | `func(int)` | Called with the new category index. |
| `sidebar.Opt.Opt` | `Opt` | Shared component and motion options. |

## Examples

### Categorized panels

Display panels under their assigned categories.

::: example sidebar
:::

### Select the second category {#select-the-view-category}

Set `Current` to `1` to start on **View**.

::: example sidebar alternate
:::
