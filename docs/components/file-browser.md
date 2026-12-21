# File browser {#filebrowser}

Use `filebrowser.New` from `widgets/filebrowser` to browse files inside your app.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `directory` | `string` | Initial directory to browse. |
| `File` | `string` | Initial filename. |
| `Mode` | `filebrowser.FBMode` | `filebrowser.FBModeOpen`, `filebrowser.FBModeSave`, or `filebrowser.FBModeDirectory`. |
| `Multiple` | `bool` | Enables selecting multiple entries. |
| `Filters` | `[]string` | `"Label\tpattern ..."` filter entries. |
| `Button` | `string` | Submit button label. |
| `OnChange` | `func(string)` | Called when the directory changes. |
| `OnSubmit` | `func([]string)` | Receives the selected paths or an empty list if the user cancels. |
| `Desc` | `string` | Shared option: tooltip. |
| `Disabled`, `Hidden` | `bool` | Block interaction with the widget or hide it. |
| `Weight`, `Fixed`, `Fill` | `float64`, `bool`, `bool` | Sizing. |
| `Events`, `ViewEvents` | `bool` | Input and scroll events. |
| `Initial`, `Animate` | `map[int]any` | Motion values keyed by animation constants. |
| `Transition` | `map[string]any` | Timing and easing settings. |

Construct with `filebrowser.New(dir, filebrowser.Opt{...})`.
For a modal dialog that opens its own window and pumps it, use
`filebrowser.FileDialog` from `widgets/filebrowser`.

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
