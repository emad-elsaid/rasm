// SPDX-License-Identifier: GPL-3.0-or-later

package kit_test

import (
	"slices"
	"testing"
	"time"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/dropdown"
	"github.com/emad-elsaid/bui-go/kit/widgets/list"
	"github.com/emad-elsaid/bui-go/kit/widgets/meter"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
)

func BenchmarkFrame(b *testing.B) {
	b.Run("Idle", func(b *testing.B) {
		benchFrames(b, button.New("Idle", button.Opt{}), nil)
	})
	b.Run("Buttons1000", func(b *testing.B) {
		root := column.New(column.Opt{})
		for range 1000 {
			root.Add(button.New("Item", button.Opt{}))
		}
		benchFrames(b, root, func(ctx *kit.Context, _ int) {
			root.Relayout()
			ctx.FullDirty = true
		})
	})
	b.Run("Depth64", func(b *testing.B) {
		leaf := button.New("Depth", button.Opt{})

		var root kit.Widget = leaf
		for range 64 {
			root = column.New(column.Opt{}, root)
		}
		benchFrames(b, root, func(_ *kit.Context, _ int) { leaf.Relayout() })
	})
	b.Run("Scroll", func(b *testing.B) {
		items := make([]string, 10000)
		for j := range items {
			items[j] = "List item"
		}
		w := list.New(items, 0, list.Opt{Rows: 10})
		benchFrames(b, w, func(ctx *kit.Context, j int) { ctx.Wheel(w.X+5, w.Y+5, 2*(j%2)-1, 0) })
	})
	b.Run("Typing", func(b *testing.B) {
		w := textarea.New("Draft", textarea.Opt{})
		benchFrames(b, w, func(ctx *kit.Context, j int) {
			ctx.Focus = &w.Base
			if j%2 == 0 {
				ctx.Key("a", "a", 0)
			} else {
				ctx.Key("", "BackSpace", 0)
			}
		})
	})
	b.Run("Menu", func(b *testing.B) {
		w := dropdown.New("Pick", []string{"one", "two", "three"}, "one", dropdown.Opt{})
		benchFrames(b, w, func(ctx *kit.Context, _ int) {
			ctx.ClosePopups()
			w.Activate()
		})
	})
	b.Run("Move", func(b *testing.B) {
		root := column.New(column.Opt{}, button.New("Move", button.Opt{}))
		benchFrames(b, root, func(_ *kit.Context, j int) { root.SetPadding(j%2 + 1) })
	})
	b.Run("Dashboard", func(b *testing.B) {
		root := column.New(column.Opt{})

		var meters [12]*meter.Meter
		for j := range meters {
			meters[j] = meter.New(0, meter.Opt{})
			root.Add(meters[j])
		}
		benchFrames(b, root, func(_ *kit.Context, j int) {
			for k, m := range meters {
				m.SetValue(float64((j+k)%100) / 100)
			}
		})
	})
}

func benchFrames(b *testing.B, root kit.Widget, step func(*kit.Context, int)) {
	ctx := coretest.Bind(root)
	defer ctx.Free()
	r := gpu.NewRaster(480, 360)
	ctx.Render(r, 480, 360, true)
	var layouts, draws, pixels int64
	ctx.Trace = &kit.Trace{
		Phase: func(p kit.Phase, begin bool) {
			if begin && p == kit.PhaseLayout {
				layouts++
			}
		},
		Draw:   func(*kit.Base, [4]int) { draws++ },
		Region: func(r kit.Rect) { pixels += int64(r.W() * r.H()) },
	}
	var samples [1024]time.Duration
	j := 0
	b.ReportAllocs()

	for b.Loop() {
		start := time.Now()
		if step != nil {
			step(ctx, j)
		}
		ctx.Render(r, 480, 360, false)
		samples[j%len(samples)] = time.Since(start)
		j++
	}
	window := samples[:min(j, len(samples))]
	slices.Sort(window)
	b.ReportMetric(float64(window[(len(window)-1)*95/100]), "p95-ns")
	b.ReportMetric(float64(layouts)/float64(j), "layouts/op")
	b.ReportMetric(float64(draws)/float64(j), "draws/op")
	b.ReportMetric(float64(pixels)/float64(j), "px/op")
	ctx.Trace = nil
	commands := gpu.NewCommandBuffer()
	r.AttachSink(commands)
	commands.Reset()
	if step != nil {
		step(ctx, j)
	}
	ctx.Render(r, 480, 360, false)
	r.DetachSink()
	var count int

	for _, cmd := range commands.Commands() {
		switch cmd.Kind {
		case gpu.CommandClearRect,
			gpu.CommandTriangles,
			gpu.CommandLines,
			gpu.CommandPoints,
			gpu.CommandImage,
			gpu.CommandText,
			gpu.CommandMesh:
			count++
		}
	}
	b.ReportMetric(float64(count), "commands/sample")
}
