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
		return rasm.Init(&Tree{Roots: []*Node{{Label: "Scene"}}})
	})
}

func BenchmarkTreeFlatten(b *testing.B) {
	for _, count := range []int{256, 1024, 4096} {
		b.Run(strconv.Itoa(count), func(b *testing.B) {
			root := &Node{Label: "root"}
			for range count - 1 {
				root.Add(&Node{Label: "child"})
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
				children[i] = &Node{Label: "child"}
			}

			root := &Node{Label: "root"}
			view := rasm.Init(&Tree{Roots: []*Node{root, {Label: "target"}}})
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
				parents[i] = &Node{Label: "parent"}
				children[i] = &Node{Label: "child"}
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
