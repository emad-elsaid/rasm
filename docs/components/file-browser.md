# FileBrowser

`github.com/emad-elsaid/bui-go/kit/widgets/lists` provides an in-place browser.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `directory` | `string` | Initial directory to browse. |
| `File` | `string` | Initial filename. |
| `Mode` | `kit.FBMode` | Open, save, or directory mode. |
| `Multiple` | `bool` | Enables selecting multiple entries. |
| `Filters` | `[]string` | `"Label\tpattern ..."` filter entries. |
| `Button` | `string` | Submit button label. |
| `OnChange` | `func(string)` | Called when the directory changes. |
| `OnSubmit` | `func([]string)` | Selected paths; empty on cancel. |
| `Desc` | `string` | Shared option: tooltip. |
| `Disabled`, `Hidden` | `bool` | Shared options: disable or hide. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Sizing. |
| `Events`, `ViewEvents` | `bool` | Input and scroll events. |
| `Initial`, `Animate` | `map[int]any` | Motion values keyed by animation constants. |
| `Transition` | `map[string]any` | Timing and easing settings. |

Construct with `filebrowser.NewFileBrowser(dir, filebrowser.FileBrowserOpts{...})`.
For a modal dialog that opens its own window and pumps it, use
`filebrowser.FileDialog` from `kit/widgets/filebrowser`.

Use `browser.Dir()`, `browser.SetDir(path)`, `browser.File()`, `browser.SetFile(name)`,
`browser.SetShowHidden(show)` and `browser.Refresh()` to control the listing.
`browser.Execute()` and `browser.CancelDialog()` finish the dialog. Read the result
with `browser.Result()` and `browser.State()`. State is `FBStateBrowsing`, `FBStateChosen`, or
`FBStateCancelled`.

## Examples

### Open browser

Browses sample files and allows selecting multiple entries.

::: example file-browser
:::

### Save browser

Starts in save mode with a filename and a custom filter and button.

::: example file-browser alternate
:::
