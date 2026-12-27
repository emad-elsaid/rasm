# File list

`filelist.Filelist` creates the row view used by [File Browser](/components/file-browser).
Click a column heading to sort by name, modification date, or size.

## Choose a starting directory

The standalone list starts empty and takes no directory argument.
Call `list.Browser().Navigate(dir, false)` to load a directory.
Use `SetSearch`, `SetFilters`, and `SetFilter` on that browser to narrow the results.
Read the current directory with `Dir()` and inspect a row with `VisEntry(i)`.

Use `rasm.Init(&filebrowser.Filebrowser{Directory: "."})` to load the current directory.
Call `browser.List()` to access its rows.

## Working with rows

| Method | Purpose |
| --- | --- |
| `RowRect(i)` | Get the bounds of a row in the current layout. |
| `Reveal(i)` | Scroll a row into view. |
| `BeginRename(i, name)` | Reveal the row and open its inline editor. |
| `ResetView()` | Clear the scroll offset and hover state after navigation. |

## Live examples

Click a column heading to move the sort arrow. Click it again to reverse
the sort direction, even when the list has no rows.

::: example file-list
:::

Try the same controls on a directory of sample files.

::: example file-browser
:::
