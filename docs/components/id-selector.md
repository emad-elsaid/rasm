# IDSelector

`github.com/emad-elsaid/rasm/widgets/idselector` provides a data-block selector
with a browse dropdown, editable name, fake-user toggle, duplicate, and unlink
buttons. An empty value indicates no selection.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `items` | `[]string` | Available data-block names. |
| `value` | `string` | Selected name or an empty string for no selection. |
| `Icon` | `icons.Icon` | Data-block icon shown in the menu and on the browse button, even without a selection. |
| `FakeUser` | `bool` | Initial fake-user toggle state. |
| `OnChange` | `func(string)` | Called when the selected name changes. |
| `OnNew` | `func(string)` | Runs when the user duplicates the selected data-block. |
| `OnUnlink` | `func()` | Runs when the user unlinks the selected data-block. |
| `Opt` | `rasm.Opt` | Shared widget options. |

Use `selector.Names()` to copy the available names and `selector.SetNames(names)` to replace them.
Read the name with `selector.Value()`. Call `selector.SetValue(name)` to notify listeners or `selector.SetValueSilent(name)` to update the selection silently.

An empty or unmatched name leaves the dropdown without a selection.
The field keeps the text, and editing it leaves the available names unchanged.
Undo restores the renamed item and the field text together, even if you select another item silently.
Resetting the dropdown selects the initial name, even after you reorder the list.
If the initial name is empty or missing from the list, reset clears the field.

## Examples

### A material selector

Browse a short list of material data-blocks.

::: example editor-id-selector
:::

### A fake-user material selector

The alternate starts with its fake-user toggle enabled and a different icon.

::: example editor-id-selector alternate
:::
