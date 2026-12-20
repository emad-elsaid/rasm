# Virtual List

`virtuallist.New(count, build, opt)` mounts visible rows and caches their
measured heights. Return a fresh, detached widget each time `build` runs.

## Example

::: example virtual-list
:::

`Height` and `Estimate` are the preferred viewport height and estimated row
height in pixels. `FollowEnd` starts at the bottom and follows new rows until
the user scrolls away. `ScrollToEnd()` returns to the latest row.

After changing the underlying data, call `SetCount(total)` for an append,
`Prepend(added)` for older history, or `Refresh(index)` for an edited row.
`ScrollToItem(index)` navigates by zero-based index.
