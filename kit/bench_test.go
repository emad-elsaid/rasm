// Benchmarks for the frame path: layout, draw and text measurement.
// Run with -bench and -benchmem; these are the regression gate for the
// Renderer refactor.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
)

func benchTree() *kit.Node {
	root := kit.NewColumn().BaseWidget()
	for i := 0; i < 8; i++ {
		row := kit.NewRow().BaseWidget()
		for j := 0; j < 4; j++ {
			l := kit.NewLabel().BaseWidget()
			kit.SetPropStr(l, "text", "Label text")
			row.Add(l)
			btn := controls.NewButton().BaseWidget()
			kit.SetPropStr(btn, "text", "Button")
			row.Add(btn)
		}
		root.Add(row)
	}
	return root
}

func BenchmarkLayout(b *testing.B) {
	root := benchTree()
	ctx := kit.NewContext(root)
	r := gpu.NewRaster(800, 600)
	ctx.Render(r, 800, 600, true) // warm the measure cache
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		kit.MeasureReset()
		ctx.LayoutDirty = true
		ctx.Render(r, 800, 600, true)
	}
}

func BenchmarkDrawFull(b *testing.B) {
	root := benchTree()
	ctx := kit.NewContext(root)
	r := gpu.NewRaster(800, 600)
	ctx.Render(r, 800, 600, true)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ctx.Render(r, 800, 600, true)
	}
}

func BenchmarkTextWidth(b *testing.B) {
	rd := kit.NewRenderer()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rd.TextWidth("Hello, Blender UI", false)
	}
}

// BenchmarkParallelDraw renders four independent contexts at once. A
// context is single-goroutine; the contexts are not.
func BenchmarkParallelDraw(b *testing.B) {
	const workers = 4
	type rig struct {
		ctx *kit.Context
		r   *gpu.Raster
	}
	pool := make(chan rig, workers)
	for i := 0; i < workers; i++ {
		ctx := kit.NewContext(benchTree())
		r := gpu.NewRaster(800, 600)
		ctx.Render(r, 800, 600, true)
		pool <- rig{ctx, r}
	}
	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		rg := <-pool
		defer func() { pool <- rg }()
		for pb.Next() {
			rg.ctx.Render(rg.r, 800, 600, true)
		}
	})
}
