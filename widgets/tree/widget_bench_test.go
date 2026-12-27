// SPDX-License-Identifier: GPL-3.0-or-later

package tree

import (
	"strconv"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
)

func BenchmarkWidget(b *testing.B) {
	coretest.MeasureWidget(b, func() rasm.Widget {
		return New([]*Node{Item("Scene", NodeOpts{})}, Opt{})
	})
}

func BenchmarkTreeFlatten(b *testing.B) {
	for _, count := range []int{256, 1024, 4096} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			root := Item("root", NodeOpts{})
			for range count - 1 {
				root.Add(Item("child", NodeOpts{}))
			}

			view := New([]*Node{root}, Opt{})
			Select(view, root.Child(count-2))

			m := model{view}

			for b.Loop() {
				root.SetExpanded(false)
				root.SetExpanded(true)

				for row := range m.Count() {
					m.Text(row)
					m.Selected()
					Row(view, row)
				}
			}
		})
	}
}
