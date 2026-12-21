# Breadcrumb

Show a path from the root to the current location. Each ancestor is a button.
The bold final label marks the current location. Narrow layouts hide the
oldest ancestors first.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `path` | `[]string` | Labels in root-to-current order. |
| `OnNavigate` | `func(int)` | Receives the selected ancestor's zero-based index in the full path. |
| `Opt` | `rasm.Opt` | Shared sizing, visibility, input, and motion options. |

## Examples

### Navigate up a project path

Click an ancestor to make it the current location. Call `SetPath` after
navigation succeeds to update the trail without firing another callback.

::: example breadcrumb
:::
