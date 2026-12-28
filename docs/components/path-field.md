# `PathField`

Use `pathfield.PathField` to type a path or choose one with the folder button.
By default, the button opens the Rasm file browser in a separate window.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Editor` | `textfield.TextField` | Set `Label` and `Text` on the editor to display a label and a path. |
| `Directory` | `bool` | Choose folders instead of files. |
| `OnBrowse` | `func() string` | Custom picker. Return `""` if the user cancels. |
| `Editor.OnChange` | `func(string)` | Runs when the user commits a different path or chooses one in the browser. |

Call `SetEnabled(false)` on the path field to turn off input for both the editor and the folder button.

Read the path with `field.Value()`. Call `field.SetValue(path)` to notify listeners or `field.SetValueSilent(path)` to update the path silently.
`field.Browse()` opens the picker.

## Examples

### Choose a file {#a-file-path}

Enter the path to a project file or open the file browser.

::: example editor-path-field
:::

### A directory path

Use the folder picker mode for a destination directory.

::: example editor-path-field alternate
:::
