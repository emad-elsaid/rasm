// SPDX-License-Identifier: GPL-3.0-or-later

package rasm_test

import (
	"image"
	"slices"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/list"
	"github.com/emad-elsaid/rasm/widgets/meter"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textarea"
)

func BenchmarkFrame(b *testing.B) {
	b.Run("Idle", func(b *testing.B) {
		benchFrames(b, rasm.Init(&button.Button{Caption: text.Text{Text: "Idle"}}), nil)
	})
	b.Run("Buttons1000", func(b *testing.B) {
		root := rasm.Init(&column.Column{})
		for range 1000 {
			root.Add(rasm.Init(&button.Button{Caption: text.Text{Text: "Item"}}))
		}

		benchFrames(b, root, func(ctx *rasm.Context, _ int) {
			root.Relayout()

			ctx.FullDirty = true
		})
	})
	b.Run("Depth64", func(b *testing.B) {
		leaf := rasm.Init(&button.Button{Caption: text.Text{Text: "Depth"}})

		var root rasm.Widget = leaf

		for range 64 {
			root = rasm.Init(&column.Column{Content: []rasm.Widget{root}})
		}

		benchFrames(b, root, func(_ *rasm.Context, _ int) { leaf.Relayout() })
	})
	b.Run("Scroll", func(b *testing.B) {
		items := make([]string, 10000)
		for j := range items {
			items[j] = "List item"
		}

		w := rasm.Init(&list.List{Items: items, Rows: 10})
		benchFrames(b, w, func(ctx *rasm.Context, j int) { ctx.Wheel(w.X+5, w.Y+5, 2*(j%2)-1, 0) })
	})
	b.Run("Typing", func(b *testing.B) {
		w := rasm.Init(&textarea.Textarea{Text: "Draft"})
		benchFrames(b, w, func(ctx *rasm.Context, j int) {
			ctx.Focus = &w.Base
			if j%2 == 0 {
				ctx.Key("a", "a", 0)
			} else {
				ctx.Key("", "BackSpace", 0)
			}
		})
	})
	b.Run("Menu", func(b *testing.B) {
		w := rasm.Init(&dropdown.Dropdown{Label: "Pick", Items: []string{"one", "two", "three"}, Initial: "one"})
		benchFrames(b, w, func(ctx *rasm.Context, _ int) {
			ctx.Popups.CloseAll()
			w.Activate()
		})
	})
	b.Run("Move", func(b *testing.B) {
		root := rasm.Init(
			&column.Column{Content: []rasm.Widget{rasm.Init(&button.Button{Caption: text.Text{Text: "Move"}})}},
		)
		benchFrames(b, root, func(_ *rasm.Context, j int) { root.SetPadding(j%2 + 1) })
	})
	b.Run("Dashboard", benchDashboard)
}

func benchDashboard(b *testing.B) {
	root := rasm.Init(&column.Column{})

	var meters [12]*meter.Meter

	for j := range meters {
		meters[j] = rasm.Init(&meter.Meter{})
		root.Add(meters[j])
	}

	benchFrames(b, root, func(_ *rasm.Context, j int) {
		for k, m := range meters {
			m.SetValue(float64((j+k)%100) / 100)
		}
	})
}

func benchFrames(b *testing.B, root rasm.Widget, step func(*rasm.Context, int)) {
	b.Helper()

	ctx := coretest.Bind(root)
	defer ctx.Free()

	r := gpu.NewRaster(480, 360)

	_, _ = ctx.Render(r, 480, 360, true)

	var layouts, draws, pixels int64

	ctx.Trace = &rasm.Trace{
		Phase: func(p rasm.Phase, begin bool) {
			if begin && p == rasm.PhaseLayout {
				layouts++
			}
		},
		Draw:   func(*rasm.Base, image.Rectangle) { draws++ },
		Region: func(r image.Rectangle) { pixels += int64(r.Dx() * r.Dy()) },
	}

	var samples [1024]time.Duration

	j := 0

	b.ReportAllocs()

	for b.Loop() {
		start := time.Now()

		if step != nil {
			step(ctx, j)
		}

		_, _ = ctx.Render(r, 480, 360, false)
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

	_, _ = ctx.Render(r, 480, 360, false)
	r.DetachSink()
	b.ReportMetric(float64(drawCommands(commands.Commands())), "commands/sample")
}

func drawCommands(commands []gpu.DrawingCommand) int {
	var count int

	for _, cmd := range commands {
		switch cmd.Kind {
		case gpu.CommandBeginFrame, gpu.CommandScissor, gpu.CommandFont, gpu.CommandEndFrame, gpu.CommandSetAlpha:
			continue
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

	return count
}
