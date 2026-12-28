// SPDX-License-Identifier: GPL-3.0-or-later

package table

import (
	"strconv"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	items := []string{"One", "Two", "Three"}
	columns := []Column[string]{{Title: "Name", Text: func(s string) string { return s }}}

	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Table[string]{Columns: columns, Data: items})
	})
}

func BenchmarkTable_SortBy(b *testing.B) {
	rows := make([]int, 4096)
	names := make([]string, len(rows))

	for i := range rows {
		rows[i] = i * 1597 % len(rows)
		names[i] = strconv.Itoa(i)
	}

	for _, tc := range []struct {
		name string
		text func(int) string
	}{
		{"Stored", func(i int) string { return names[i] }},
		{"Formatted", strconv.Itoa},
	} {
		b.Run(tc.name, func(b *testing.B) {
			w := rasm.Init(&Table[int]{Columns: []Column[int]{{Text: tc.text}}, Data: rows})

			b.ReportAllocs()

			for b.Loop() {
				w.SortBy(0, false)
			}
		})
	}
}
