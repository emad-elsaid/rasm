# FileBrowser

`github.com/emad-elsaid/bui-go/ui/views` provides an in-place browser.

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
| Motion props | `map[string]any` | Initial, animate, transition. |

Construct with `views.FileBrowser(dir, views.FileBrowserOpts{...})`.
For a modal dialog that opens its own window and pumps it, use
`filebrowser.FileDialog` from `kit/widgets/filebrowser`.

Programmatic helpers include `FileBrowserDirectory`,
`SetFileBrowserDirectory`, `SetFileBrowserFile`, `FileBrowserFile`,
`SetFileBrowserHidden`, `FileBrowserHidden`, `FileBrowserExecute`,
`FileBrowserCancel`, `FileBrowserRefresh`, `FileBrowserResult`, and
`FileBrowserState`. State is `FBStateBrowsing`, `FBStateChosen`, or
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
