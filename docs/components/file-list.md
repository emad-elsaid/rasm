# File list

`filelist.New()` creates the row view used by [File Browser](/components/file-browser).
Click a column heading to sort by name, modification date, or size.

## Choosing a constructor

```go
list := filelist.New()
browser := filebrowser.New(".", filebrowser.Opt{})
```

The standalone list starts empty and takes no directory argument. Use the
browser to load a directory and manage navigation, filtering, and selection.

## Working with rows

| Method | Purpose |
| --- | --- |
| `RowRect(i)` | Get the bounds of a row in the current layout. |
| `Reveal(i)` | Scroll a row into view. |
| `BeginRename(i, name)` | Reveal the row and open its inline editor. |
| `ResetView()` | Clear the scroll offset and hover state after navigation. |

## Live example

Click the Name, Date Modified, or Size header in the directory listing.

::: example file-browser
:::
