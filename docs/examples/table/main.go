// SPDX-License-Identifier: GPL-3.0-or-later

// Command table displays files with sortable names and byte counts.
package main

import (
	"cmp"
	"strconv"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/docs/examples/example"
	"github.com/emad-elsaid/rasm/widgets/table"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func main() {
	// #region table
	type File struct {
		Name  string
		Bytes int64
	}

	files := []File{{"report.csv", 120}, {"notes.txt", 32}, {"photo.png", 2048}}
	detail := rasm.Init(&text.Text{String: "Select a file", Muted: true})
	view := rasm.Init(&table.Table[File]{
		Columns: []table.Column[File]{
			{Title: "Name", Weight: 2, Text: func(f File) string { return f.Name }},
			{
				Title: "Bytes", Align: rasm.AlignRight, Descending: true,
				Text:    func(f File) string { return strconv.FormatInt(f.Bytes, 10) },
				Compare: func(a, b File) int { return cmp.Compare(a.Bytes, b.Bytes) },
			},
		},
		Data: files,
		Rows: 4,
		OnChange: func(index int) {
			if index >= 0 {
				detail.SetText(files[index].Name)
			}
		},
	})
	view.SortBy(1, true)
	// #endregion table
	example.Show("table", 460, 200, view, detail)
}
