# IDSelector

`github.com/emad-elsaid/rasm/widgets/idselector` provides a data-block selector
with a browse dropdown, editable name, fake-user toggle, duplicate, and unlink
buttons. An empty value indicates no selection.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Browse` | `dropdown.Dropdown` | Set `Items` to the available names and `ItemIcons` to the icons in the same order. |
| `Name` | `textfield.TextField` | `Name.Text` takes precedence over `Browse.Initial`. Leave it empty for no selection. |
| `FakeUser` | `toggle.Toggle` | Set `Value` to `1` to keep the data-block even when nothing uses it. |
| `OnChange` | `func(string)` | Called when the selected name changes. |
| `OnNew` | `func(string)` | Runs when the user duplicates the selected data-block. |
| `OnUnlink` | `func()` | Runs when the user unlinks the selected data-block. |

## Update the selection

Read the name with `selector.Value()`. Call `selector.SetValue(name)` to select a name and replace any draft in the editor.
Use `selector.SetValueSilent(name)` to do the same without calling `OnChange`.
Duplicating a data-block selects the new name before `OnNew` runs.
Unlinking clears the name and calls `OnUnlink` without removing the item.

Use `selector.Names()` to copy the available names and `selector.SetNames(names)` to replace the names and close an open menu.
Reordering the list keeps the selection by name. If you remove the selected item, the editor keeps its name and the dropdown shows no selection.
Renaming updates only a matching entry.
New entries reuse the first icon. Set `Browse.FallbackIcon` to choose an icon for an empty selection. Call `Browse.SetIcons` to replace the icons.

When you pick or rename an item, the child control's `OnChange` runs before the selector's `OnChange`.
The child callback can refresh the list without changing which item you picked.

Press **Backspace** over the dropdown to restore the initial name.
Undo and redo restore names even if the list changes.

**Ctrl** + wheel steps in one interaction share one history entry per selector. Redo restores the final selection after `OnChange` runs.
An empty or unmatched name leaves the dropdown without a selection.
Editing that name leaves the available names unchanged.
Undo restores the renamed item and the field text together, even if you select another item silently.

## Examples

### A material selector

Browse a short list of material data-blocks.

::: example editor-id-selector
:::

### A fake-user material selector

The alternate starts with its fake-user toggle enabled and a different icon.

::: example editor-id-selector alternate
:::
