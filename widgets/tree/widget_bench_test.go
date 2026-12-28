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
		return rasm.Init(&Tree{Roots: []*Node{Item("Scene", NodeOpts{})}})
	})
}

func BenchmarkTreeFlatten(b *testing.B) {
	for _, count := range []int{256, 1024, 4096} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			root := Item("root", NodeOpts{})
			for range count - 1 {
				root.Add(Item("child", NodeOpts{}))
			}

			view := rasm.Init(&Tree{Roots: []*Node{root}})
			view.Select(root.Child(count - 2))

			m := model{view}

			for b.Loop() {
				root.SetExpanded(false)
				root.SetExpanded(true)

				for row := range m.Count() {
					m.Text(row)
					m.Selected()
					view.Row(row)
				}
			}
		})
	}
}

func BenchmarkNode_Add(b *testing.B) {
	for _, count := range []int{256, 1024, 4096} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			children := make([]*Node, count)
			for i := range children {
				children[i] = Item("child", NodeOpts{})
			}

			root := Item("root", NodeOpts{})
			view := rasm.Init(&Tree{Roots: []*Node{root, Item("target", NodeOpts{})}})
			model{view}.RenameBegin(1)

			for b.Loop() {
				root.Add(children...)
				root.Clear()
			}
		})
	}
}

func BenchmarkTree_SetRoots(b *testing.B) {
	for _, count := range []int{256, 1024, 4096} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			parents := make([]*Node, count)
			children := make([]*Node, count)

			for i := range parents {
				parents[i] = Item("parent", NodeOpts{})
				children[i] = Item("child", NodeOpts{})
			}

			view := rasm.Init(&Tree{Roots: parents})
			model{view}.RenameBegin(count - 1)

			for b.Loop() {
				view.SetRoots(nil)

				for i, parent := range parents {
					parent.Add(children[i])
				}

				view.SetRoots(parents)
				view.SetRoots(children)
			}
		})
	}
}
