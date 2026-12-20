// SPDX-License-Identifier: GPL-3.0-or-later

// Command table displays files with sortable names and byte counts.
package main

import (
	"cmp"
	"strconv"

	"github.com/emad-elsaid/bui-go/docs/examples/example"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/table"
)

func main() {
	// #region table
	type File struct {
		Name  string
		Bytes int64
	}

	files := []File{{"report.csv", 120}, {"notes.txt", 32}, {"photo.png", 2048}}
	detail := label.New("Select a file", label.Opt{Muted: true})
	view := table.New([]table.Column[File]{
		{Title: "Name", Weight: 2, Text: func(f File) string { return f.Name }},
		{
			Title: "Bytes", Align: kit.AlignRight, Descending: true,
			Text:    func(f File) string { return strconv.FormatInt(f.Bytes, 10) },
			Compare: func(a, b File) int { return cmp.Compare(a.Bytes, b.Bytes) },
		},
	}, files, table.Opt{Rows: 4, OnChange: func(index int) {
		if index >= 0 {
			detail.SetText(files[index].Name)
		}
	}})
	view.SortBy(1, true)
	// #endregion table
	example.Show("table", 460, 200, view, detail)
}
