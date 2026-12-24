# IDSelector

`github.com/emad-elsaid/rasm/widgets/idselector` provides a data-block selector
with a browse dropdown, editable name, fake-user toggle, duplicate, and unlink
buttons. An empty value indicates no selection.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `items` | `[]string` | Available data-block names. |
| `value` | `string` | Selected name or an empty string for no selection. |
| `Icon` | `icons.Icon` | Data-block icon shown in the browse menu. |
| `FakeUser` | `bool` | Initial fake-user toggle state. |
| `OnChange` | `func(string)` | Called when the selected name changes. |
| `OnNew` | `func(string)` | Runs when the user duplicates the selected data-block. |
| `OnUnlink` | `func()` | Runs when the user unlinks the selected data-block. |
| `Opt` | `rasm.Opt` | Shared widget options. |
| `Align` | `bool` | Join adjacent controls. |
| `Spacing` | `*int` | Gap in pixels. |
| `Padding` | `int` | Inner padding in pixels. |

## Examples

### A material selector

Browse a short list of material data-blocks.

::: example editor-id-selector
:::

### A fake-user material selector

The alternate starts with its fake-user toggle enabled and a different icon.

::: example editor-id-selector alternate
:::
