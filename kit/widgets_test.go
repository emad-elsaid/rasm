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
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/frame"
	"github.com/emad-elsaid/bui-go/kit/widgets/grid"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/row"
	"github.com/emad-elsaid/bui-go/kit/widgets/split"
	"github.com/stretchr/testify/require"
)

func benchTree() *kit.Base {
	root := column.New(column.Opt{}).BaseWidget()
	for range 8 {
		row := row.New(row.Opt{}).BaseWidget()

		for range 4 {
			l := label.New("", label.Opt{})
			l.SetText("Label text")
			row.Add(l)
			btn := button.New("", button.Opt{})
			btn.SetText("Button")
			row.Add(btn)
		}
		root.Add(row)
	}

	return root
}

func BenchmarkLayout(b *testing.B) {
	root := benchTree()
	ctx := kit.NewContext(root)
	b.Cleanup(ctx.Free)
	r := gpu.NewRaster(800, 600)
	ctx.Render(r, 800, 600, true) // warm the measure cache
	b.ReportAllocs()

	for b.Loop() {
		kit.MeasureReset()
		ctx.LayoutDirty = true
		ctx.Render(r, 800, 600, true)
	}
}

func BenchmarkDrawFull(b *testing.B) {
	root := benchTree()
	ctx := kit.NewContext(root)
	b.Cleanup(ctx.Free)
	r := gpu.NewRaster(800, 600)
	ctx.Render(r, 800, 600, true)
	b.ReportAllocs()

	for b.Loop() {
		ctx.Render(r, 800, 600, true)
	}
}

func BenchmarkTextWidth(b *testing.B) {
	rd := kit.NewRenderer()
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
		ctx *kit.Context
		r   *gpu.Raster
	}

	pool := make(chan rig, workers)
	for range workers {
		ctx := kit.NewContext(benchTree())
		b.Cleanup(ctx.Free)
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

func renderRig(t *testing.T) (*kit.Context, *gpu.Raster, *kit.Base) {
	t.Helper()
	r := gpu.NewRaster(200, 100)
	root := column.New(column.Opt{}).BaseWidget()
	ctx := kit.NewContext(root)
	root.Add(label.New("Hello render", label.Opt{}))

	return ctx, r, root
}

func TestContext_Configure(t *testing.T) {
	ctx, r, root := renderRig(t)
	require.True(t, ctx.Configure(200, 100))
	require.False(t, ctx.Configure(200, 100))
	require.Equal(t, 200, ctx.WinW)
	require.Equal(t, 100, ctx.WinH)
	require.True(t, ctx.Configure(240, 120))
	require.Equal(t, 240, ctx.WinW)
	require.True(t, root.W >= 240 || ctx.LayoutDirty)
	_ = r
}

func TestIsHorizontalStack(t *testing.T) {
	cases := []struct {
		name   string
		widget kit.Widget
		want   bool
	}{
		{"row", row.New(row.Opt{}), true},
		{"split", split.New(nil, nil, split.Opt{}), true},
		{"column", column.New(column.Opt{}), false},
		{"grid", grid.New(grid.Opt{}), false},
		{"frame", frame.New(), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, kit.IsHorizontalStack(tc.widget))
		})
	}
	require.False(t, kit.IsHorizontalStack(nil))
}
