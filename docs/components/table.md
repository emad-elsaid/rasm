# Table

`kit/widgets/table` displays typed records in a scrollable, read-only table.
Click a heading to sort, click again to reverse, or drag the boundary between
headings to redistribute width. Escape cancels a drag.

```go
type File struct {
    Name string
    Bytes int64
}

files := []File{{"report.csv", 120}, {"notes.txt", 32}}
view := table.New([]table.Column[File]{
    {Title: "Name", Weight: 2, Text: func(f File) string { return f.Name }},
    {
        Title: "Bytes", Align: kit.AlignRight, Descending: true,
        Text: func(f File) string { return strconv.FormatInt(f.Bytes, 10) },
        Compare: func(a, b File) int { return cmp.Compare(a.Bytes, b.Bytes) },
    },
}, files, table.Opt{Rows: 8, OnChange: func(index int) {
    log.Print(files[index].Name)
}})
view.SortBy(1, true)
view.SetFilter(func(f File) bool { return f.Bytes >= 100 })
```

Each column needs `Text`. Without `Compare`, sorting uses displayed text.
Weights default to one. Sorting is stable and leaves the source slice in place.
`SetFilter(nil)` clears the filter; `SortBy(-1, false)` restores source order.

`Selected`, `Select` and `OnChange` use zero-based **source** indices.
`Selected()` returns `-1` when nothing is selected. Filtering out a selection
clears it. `Select` is silent; call `ScrollIntoView` to reveal the selection.
For export, iterate `for j := range view.Len()` and read `view.Row(j)` in
**display** order. `SetData` replaces the borrowed slice and clears selection
while preserving sorting, filters and column widths.
