# File browser {#filebrowser}

Use `filebrowser.Filebrowser` from `widgets/filebrowser` to browse files inside your app.

## Attributes

| Attribute | Type | Description |
| --- | --- | --- |
| `Directory` | `string` | Initial directory. The browser uses the working directory if this path is empty or invalid. |
| `Filename` | `string` | Initial filename or path. A valid parent directory overrides `directory`. |
| `InitialMode` | `filebrowser.FBMode` | `filebrowser.FBModeOpen`, `filebrowser.FBModeSave`, or `filebrowser.FBModeDirectory`. |
| `MultiSelect` | `bool` | Enables selecting multiple entries. |
| `Filters` | `[]string` | `"Label\tpattern ..."` filter entries. |
| `Button` | `string` | Submit button label. |
| `OnChange` | `func(string)` | Called when the directory changes. |
| `OnSubmit` | `func([]string)` | Receives the selected paths or an empty list if the user cancels. |
| `Disabled`, `Hidden` | `bool` | Block interaction with the widget or hide it. |
| `Events`, `ViewEvents` | `bool` | Input and scroll events. |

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
