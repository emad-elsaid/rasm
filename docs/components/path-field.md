# `PathField`

Use `pathfield.PathField` to type a path or connect a picker to the folder button.
The field doesn't import or open a file browser by default.

## Attributes

| Attribute | Type | Description |
|---|---|---|
| `Editor` | `textfield.TextField` | Set `Label` and `Text` on the editor to display a label and a path. |
| `Directory` | `bool` | Choose folders instead of files. |
| `OnBrowse` | `func(*pathfield.PathField)` | Optional browse action. Call `SetValue(path)` after choosing a path, or do nothing to cancel. |
| `Editor.OnChange` | `func(string)` | Runs when the user commits a different path or chooses one in the browser. |

Call `SetEnabled(false)` on the path field to turn off input for both the editor and the folder button.

Read the path with `field.Value()`. Call `field.SetValue(path)` to notify listeners or `field.SetValueSilent(path)` to update the path silently.
`field.Browse()` runs `OnBrowse`. The callback can set the value immediately
or later on the UI goroutine. Without a callback, the button does nothing.

To use the [file browser](/components/file-browser#open-a-separate-window),
import `github.com/emad-elsaid/rasm/app/filedialog` and connect the field to its window:

```go
field := &pathfield.PathField{
    Editor: textfield.TextField{Label: "Project"},
}
window := app.New().NewWindow("Project", field)
field.OnBrowse = filedialog.New(window).Browse
```

The picker ignores a selection if you remove the field or edit its path
while the dialog is open.

## Examples

### Choose a file {#a-file-path}

Enter a path or use the custom browse action to choose a sample path.

::: example editor-path-field
:::

### A directory path

Use the folder mode and a custom action for a destination directory.

::: example editor-path-field alternate
:::
