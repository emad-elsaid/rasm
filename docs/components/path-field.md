# PathField

`github.com/emad-elsaid/bui-go/kit/widgets/colorramp` provides a path text field with
a folder button. Without a custom picker, the host's native chooser is used.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `label` | `string` | Text field label. |
| `value` | `string` | Initial path. |
| `Directory` | `bool` | Choose folders instead of files. |
| `OnBrowse` | `func() string` | Custom picker result; return `""` when cancelled. |
| `OnChange` | `func(string)` | Called when the path is edited. |
| `StackOpt` | `kit.StackOpt` | Shared description, sizing, visibility, spacing, and padding options. |

## Examples

### A file path

Enter a project file path or open the file browser.

::: example editor-path-field
:::

### A directory path

Use the folder picker mode for a destination directory.

::: example editor-path-field alternate
:::
