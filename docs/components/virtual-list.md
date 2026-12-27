# Virtual list

`virtuallist.VirtualList` mounts visible rows and caches their
measured heights. Return a fresh, detached widget each time `build` runs.

## Example

::: example virtual-list
:::

`Height` and `Estimate` are the preferred viewport height and estimated row
height in pixels. `FollowEnd` starts at the bottom and follows new rows until
the user scrolls away. `ScrollToEnd()` returns to the last row.

Keep the model outside the list. The builder runs on the UI goroutine
and receives a zero-based index.

```go
list := rasm.Init(&virtuallist.VirtualList{
	Count: len(messages),
	Build: func(i int) rasm.Widget {
		return messageRow(messages[i])
	},
	Height:    480,
	Estimate:  72,
	FollowEnd: true,
})
```

Update the model first, then notify the list on the UI goroutine:

| Change | Call |
| --- | --- |
| Append messages or truncate the tail | `list.SetCount(len(messages))` |
| Stream content into a message | `list.Refresh(index)` |
| Insert older history at the front | `list.Prepend(len(older))` |
| Jump to a message | `list.ScrollToItem(index)` |
| Jump to the last message | `list.ScrollToEnd()` |

The list mounts only visible rows. Scrolling away frees their widgets, so
store persistent state in the model. `Refresh` rebuilds a visible row.
Prepending rebuilds visible rows with their new indices. The first visible
row and its pixel inset anchor the viewport.

Rows use their natural height at the assigned width, with a one-pixel minimum.
A reserved scrollbar lane keeps wrapping stable. Layout measures visible
rows again when their content changes. The list caches offscreen heights
until a refresh or a change to width, scale, or font. It uses `Estimate`
for unknown heights, so the scrollbar range adjusts as you scroll.

`Refresh` takes effect at layout. Until then, wheel input uses the displayed
scrollbar range, so a streamed edit can't cancel a scroll away from the end.
