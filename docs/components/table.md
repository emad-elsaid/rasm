# Table

`widgets/table` displays typed records in a scrollable, read-only table.
Click a heading to sort, click again to reverse, or drag the boundary between
headings to redistribute width. Escape cancels a drag.

::: example table
:::

Each column needs `Text`. Without `Compare`, sorting uses displayed text.
Weights default to one. Sorting is stable and leaves the source slice in place.
`SetFilter(nil)` clears the filter. `SortBy(-1, false)` restores source order.

`Selected`, `Select` and `OnChange` use zero-based **source** indices.
`Selected()` returns `-1` when the table has no selection. Filtering out a selection
clears it. `Select` is silent. Call `ScrollIntoView` to reveal the selection.
For export, iterate `for j := range view.Len()` and read `view.Row(j)` in
**display** order. `SetData` replaces the borrowed slice and clears selection
while preserving sorting, filters and column widths.
