// SPDX-License-Identifier: GPL-3.0-or-later

package menu

import (
	"strconv"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	actions := []Item{{Text: "Open"}, {Text: "Save"}}

	coretest.MeasureWidget(b, func() rasm.Widget {
		return rasm.Init(&Menu{Items: actions})
	})

	b.Run("Filter", func(b *testing.B) {
		items := make([]Item, 256)
		for i := range items {
			items[i] = Item{Text: "Cube " + strconv.Itoa(i)}
		}

		m := rasm.Init(&Menu{Items: []Item{{Text: "Add", Sub: items}}})
		for b.Loop() {
			m.index = nil

			for _, q := range []string{"c", "cu", "cub", "cube"} {
				m.query = q
				menuFilter(m)
			}
		}
	})

	b.Run("History", func(b *testing.B) {
		var h RecentSearches

		index := make([]searchItem, 1024)
		indices := make([]int, len(index))

		for i := range index {
			path := "Scene > Objects > Add > Cube " + strconv.Itoa(i)

			index[i] = indexLeaf(menuLeaf{path: path})
			h.Add(path)
		}

		for b.Loop() {
			for i := range indices {
				indices[i] = i
			}

			h.rank(indices, index)
		}
	})
}
