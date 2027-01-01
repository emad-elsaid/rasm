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

Use `browser.Dir()`, `browser.SetDir(path)`, `browser.File()`, `browser.SetFile(name)`,
`browser.SetShowHidden(show)` and `browser.Refresh()` to control the listing.
`browser.Execute()` submits a choice and `browser.CancelDialog()` reports cancellation.
Read the result with `browser.Result()` and `browser.State()`. State is
`FBStateBrowsing`, `FBStateChosen`, or `FBStateCancelled`.

## Open a separate window

Import `github.com/emad-elsaid/rasm/app/filedialog` and create a picker for the
parent `*app.Window`. The app opens the dialog on its event loop, so `Open`
returns immediately.

```go
picker := filedialog.New(parent)
picker.Open("Choose files", &filebrowser.Filebrowser{
    MultiSelect: true,
    OnSubmit: func(paths []string) {
        if len(paths) > 0 {
            openFiles(paths)
        }
    },
})
```

Reuse the picker with a fresh browser for each request. `Open` returns the dialog
window, or `nil` if the picker is busy, the parent has closed, or the browser is
already mounted. Check `parent.App().Run()` for host errors.

As the dialog closes, `OnSubmit` runs once with the selected paths.
Canceling or closing either window without a selection gives an empty result.
Closing the parent also closes its dialog.

## Examples

### Open browser

Browses sample files and allows selecting multiple entries.

::: example file-browser
:::

### Save browser

Starts in save mode with a filename and a custom filter and button.

::: example file-browser alternate
:::
