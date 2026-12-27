# `PathField`

`github.com/emad-elsaid/rasm/widgets/pathfield` provides a path text field with
a folder button. By default, the field opens the host's native chooser.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `label` | `string` | Text field label. |
| `value` | `string` | Initial path. |
| `Directory` | `bool` | Choose folders instead of files. |
| `OnBrowse` | `func() string` | Custom picker. Return `""` if the user cancels. |
| `OnChange` | `func(string)` | Runs when the user edits the path. |
| `Opt` | `rasm.Opt` | Shared widget options. |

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
