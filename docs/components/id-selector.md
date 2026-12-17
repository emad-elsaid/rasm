# IDSelector

`github.com/emad-elsaid/bui-go/kit/widgets/colorramp` provides a data-block selector
with a browse dropdown, editable name, fake-user toggle, duplicate, and unlink
buttons. An empty value means no data-block is selected.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `items` | `[]string` | Available data-block names. |
| `value` | `string` | Selected name; empty means no selection. |
| `Icon` | `string` | Data-block icon shown in the browse menu. |
| `FakeUser` | `bool` | Initial fake-user toggle state. |
| `OnChange` | `func(string)` | Called when the selected name changes. |
| `OnNew` | `func(string)` | Called when the selected data-block is duplicated. |
| `OnUnlink` | `func()` | Called when the selected data-block is unlinked. |
| `StackOpt` | `kit.StackOpt` | Shared description, sizing, visibility, spacing, and padding options. |

## Examples

### A material selector

Browse a short list of material data-blocks.

::: example editor-id-selector
:::

### A fake-user material selector

The alternate starts with its fake-user toggle enabled and a different icon.

::: example editor-id-selector alternate
:::
