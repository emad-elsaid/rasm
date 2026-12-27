# File system menu

`fsmenu.Fsmenu` creates a bookmarks menu for a category of file locations.
It represents the places sidebar, while [File List](/components/file-list)
shows entries in a directory.

Use `BindBrowser` to connect the menu to a [File Browser](/components/file-browser).
Pass `browser.List().Browser()` and `filelist.FBCatVolumes` to show the browser's volumes.

To share bookmarks across menus, create a `filelist.FBPlaces` and call `Load()`.
Pass the same store and category to `BindPlaces` on each menu.
Use `Add` or `Remove` to update both menus, then call `WriteBookmarks` to save the changes.

## Live example

Click `/` in the top row to open the root of the sample file system.

::: example file-browser
:::
