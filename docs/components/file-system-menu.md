# File system menu

`fsmenu.New()` creates a bookmarks menu for a category of file locations.
It represents the places sidebar, while [File List](/components/file-list)
shows entries in a directory.

Use `BindPlaces` to connect the menu to a [File Browser](/components/file-browser).
Pass `browser.List().Browser()` and `filebrowser.FBCatVolumes` to show the browser's volumes.

## Live example

Click `/` in the top row to open the root of the sample file system.

::: example file-browser
:::
