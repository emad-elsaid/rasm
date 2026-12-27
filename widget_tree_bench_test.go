// SPDX-License-Identifier: GPL-3.0-or-later
package rasm_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/text"
)

func benchTree() *rasm.Base {
	root := rasm.Init(&column.Column{}).BaseWidget()
	for range 8 {
		line := rasm.Init(&row.Row{}).BaseWidget()

		for range 4 {
			l := text.New("", text.Opt{})
			l.SetText("Label text")
			line.Add(l)

			btn := button.New("", button.Opt{})
			btn.SetText("Button")
			line.Add(btn)
		}

		root.Add(line)
	}

	return root
}

func BenchmarkLayout(b *testing.B) {
	root := benchTree()
	ctx := rasm.NewContext(root)
	b.Cleanup(ctx.Free)

	r := gpu.NewRaster(800, 600)

	_, _ = ctx.Render(r, 800, 600, true) // warm the measure cache

	b.ReportAllocs()

	for b.Loop() {
		ctx.MeasureReset()

		_, _ = ctx.Render(r, 800, 600, true)
	}
}

func BenchmarkDrawFull(b *testing.B) {
	root := benchTree()
	ctx := rasm.NewContext(root)
	b.Cleanup(ctx.Free)

	r := gpu.NewRaster(800, 600)

	_, _ = ctx.Render(r, 800, 600, true)

	b.ReportAllocs()

	for b.Loop() {
		_, _ = ctx.Render(r, 800, 600, true)
	}
}

func BenchmarkTextWidth(b *testing.B) {
	rd := rasm.NewRenderer()

	b.ReportAllocs()

	for b.Loop() {
		rd.TextWidth("Hello, Blender UI", false)
	}
}

// BenchmarkParallelDraw renders four independent contexts at once. A
// context is single-goroutine; the contexts are not.
func BenchmarkParallelDraw(b *testing.B) {
	const workers = 4

	type rig struct {
		ctx *rasm.Context
		r   *gpu.Raster
	}

	pool := make(chan rig, workers)
	for range workers {
		ctx := rasm.NewContext(benchTree())
		b.Cleanup(ctx.Free)

		r := gpu.NewRaster(800, 600)

		_, _ = ctx.Render(r, 800, 600, true)

		pool <- rig{ctx, r}
	}

	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		rg := <-pool
		defer func() { pool <- rg }()

		for pb.Next() {
			_, _ = rg.ctx.Render(rg.r, 800, 600, true)
		}
	})
}
