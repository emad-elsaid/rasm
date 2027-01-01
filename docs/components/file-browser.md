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

## Open in the current window

Call `Open` with the current context. Rasm covers the current window and blocks
its underlying controls. Focus returns to the previous control when it remains
available.

```go
browser := &filebrowser.Filebrowser{
    MultiSelect: true,
    OnSubmit: func(paths []string) {
        if len(paths) > 0 {
            openFiles(paths)
        }
    },
}
browser.Open(ctx)
```

`Open` returns false if another modal is active, the browser already belongs to
a widget tree, or the context has closed.
Rasm detaches the browser before calling `OnSubmit` with selected paths.
Canceling or tearing down the context reports an empty result.

## Examples

### Open browser

Browses sample files and allows selecting multiple entries.

::: example file-browser
:::

### Save browser

Starts in save mode with a filename and a custom filter and button.

::: example file-browser alternate
:::
