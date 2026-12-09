// Benchmarks for the frame path: layout, draw and text measurement.
// Run with -bench and -benchmem; these are the regression gate for the
// Renderer refactor.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
)

func benchTree() *Node {
	root := NewNode("column")
	for i := 0; i < 8; i++ {
		row := NewNode("row")
		for j := 0; j < 4; j++ {
			l := NewNode("label")
			setPropStr(l, "text", "Label text")
			row.Add(l)
			btn := NewNode("button")
			setPropStr(btn, "text", "Button")
			row.Add(btn)
		}
		root.Add(row)
	}
	return root
}

func BenchmarkLayout(b *testing.B) {
	root := benchTree()
	ctx := NewContext(root)
	r := gpu.NewRaster(800, 600)
	ctx.Render(r, 800, 600, true) // warm the measure cache
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		MeasureReset()
		ctx.LayoutDirty = true
		ctx.Render(r, 800, 600, false)
	}
}

func BenchmarkDrawFull(b *testing.B) {
	root := benchTree()
	ctx := NewContext(root)
	r := gpu.NewRaster(800, 600)
	ctx.Render(r, 800, 600, true)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx.Render(r, 800, 600, true)
	}
}

func BenchmarkTextWidth(b *testing.B) {
	rd := NewRenderer()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rd.TextWidth("Hello, Blender UI", false)
	}
}
