# Virtual list

`virtuallist.New(count, build, opt)` displays variable-height widgets in a vertical viewport. Keep the model outside the list. The builder runs on the UI goroutine and returns a fresh, detached widget for each requested zero-based index.

```go
list := virtuallist.New(len(messages), func(i int) rasm.Widget {
    return messageRow(messages[i])
}, virtuallist.Opt{Height: 480, Estimate: 72, FollowEnd: true})
```

Update the model first, then notify the list on the UI goroutine:

| Change | Call |
| --- | --- |
| Append messages or truncate the tail | `list.SetCount(len(messages))` |
| Stream content into a message | `list.Refresh(index)` |
| Insert older history at the front | `list.Prepend(len(older))` |
| Jump to a message | `list.ScrollToItem(index)` |
| Jump to the latest message | `list.ScrollToEnd()` |

Only visible rows are mounted. Scrolling away frees their widgets, so store persistent state in the model. `Refresh` rebuilds the changed row when visible; prepending rebuilds visible rows with their new indices. The first visible row and its pixel inset anchor the viewport. With `FollowEnd`, scrolling away pauses automatic following until the viewport returns to the bottom.

Rows use their natural height at the assigned width, with a one-pixel minimum. A reserved scrollbar lane keeps wrapping stable. Mounted rows remeasure on normal widget relayout, including expanding a disclosure. Offscreen heights are cached until refresh, a width or scale change, or a global measurement reset such as a font change. Unknown heights use `Estimate`, so the scrollbar range adjusts as rows are visited.

`Refresh` takes effect at layout. Wheel input arriving before that layout uses the displayed scrollbar range, so a streamed edit cannot cancel a scroll away from the end.
