# Virtual list

`virtuallist.VirtualList` mounts visible rows and caches their measured heights.
Return a fresh, detached widget each time `Build` runs.

## Example

::: example virtual-list
:::

The list fills the space its parent assigns. In a column, give the list
`flex.Portion(1)` to use the remaining height. A standalone list fills
the window. For layouts that ask for a preferred size, the list suggests
12 by 8 layout units.

`Estimate` sets the estimated row height in pixels. The default is one layout unit.

Keep the model outside the list. Supply `Build` before the list needs its
first row. The builder runs on the UI goroutine and receives a zero-based
model index. If you return an uninitialized widget literal, the list calls
its `Init()` once before measuring it.

```go
list := &virtuallist.VirtualList{
    Count: len(messages), Estimate: 72, FollowEnd: true,
    Build: func(i int) rasm.Widget { return messageRow(messages[i]) },
}
list.Init()
```

`FollowEnd` starts at the bottom and follows new rows until the user scrolls
away. `ScrollToEnd()` resumes following new rows.

## Update the model

Update the model first, then notify the list on the UI goroutine:

| Change | Call |
| --- | --- |
| Append messages or truncate the tail | `list.SetCount(len(messages))` |
| Stream content into a message | `list.Refresh(index)` |
| Insert older history at the front | `list.Prepend(len(older))` |
| Jump to a message | `list.ScrollToItem(index)` |
| Jump to the last message | `list.ScrollToEnd()` |

The list measures the viewport without building rows. During placement, it mounts
only visible rows. Use `ChildCount()` and `Child(i)` to inspect them. Only the
list can add, remove, or reorder rows. `Count` gives the model length.
`Child(0)` returns the first mounted row or `nil` for an empty viewport.

Rows that stay visible during scrolling keep their focus and edits.
Scrolling a row out of view frees its widget, so store persistent state in
the model. `SetCount(0)` releases all rows immediately, even if you refill
the list before layout. `Prepend` releases the old rows and rebuilds them
at their new indices. The first visible row and its pixel inset anchor
the viewport.

Rows use their natural height at the available width, with a one-pixel minimum.
When the list needs vertical scrolling, rows give up the scrollbar's width.
Otherwise, they use the full available width. If narrowing rows would remove
overflow, the scrollbar overlays them. Layout measures visible rows again
when their content changes. The list caches offscreen heights
until a refresh or a change to width, scale, or font. It uses `Estimate`
for unknown heights, so the scrollbar range adjusts as you scroll.

`Refresh` rebuilds a visible row at the next layout. Until then, wheel
input uses the displayed scrollbar range, so a streamed edit can't cancel
a scroll away from the end.
