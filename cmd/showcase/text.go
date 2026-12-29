// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"slices"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/enum"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/row"
	static "github.com/emad-elsaid/rasm/widgets/text"
	"golang.org/x/image/font/gofont/goregular"
)

type textComparison struct {
	rasm.Base

	title, detail string
	off, on       text.Mode
	face          *text.PixelFont
	px            int
	samples       [2]*gpu.Pixmap
	times         [2]time.Duration
	err           error
}

const specimen = "Morning light fills the library.\nAt 8:45, I sit down to read."

func (c *textComparison) Init() {
	rasm.InitBase(c)

	c.Meta.Name = "textComparison"
}

func textPage() rasm.Widget {
	data, err := text.DefaultFont()
	if err != nil {
		return rasm.Init(&static.Text{String: err.Error()})
	}

	inter, err := text.NewPixelFont(data)
	if err != nil {
		return rasm.Init(&static.Text{String: err.Error()})
	}

	hinted, err := text.NewPixelFont(goregular.TTF)
	if err != nil {
		return rasm.Init(&static.Text{String: err.Error()})
	}

	rows := textComparisons()

	nodes := make([]rasm.Widget, len(rows))
	for i, sample := range rows {
		sample.face = inter
		if sample.on&gpu.TextHint != 0 {
			sample.face = hinted
		}

		sample.px = 14
		nodes[i] = rasm.Init(sample)
	}

	refresh := func(px int) {
		for _, sample := range rows {
			sample.px = px
			sample.samples = [2]*gpu.Pixmap{}

			sample.Invalidate()
		}
	}
	controls := rasm.Init(&row.Row{
		Items:   []flex.Item{flex.Portion(1), {}},
		Spacing: 8,
		Content: []rasm.Widget{
			rasm.Init(&enum.Enum{
				Items:   []string{"12 px", "14 px", "16 px", "18 px"},
				Initial: "14 px",
				OnChange: func(s string) {
					var px int

					_, _ = fmt.Sscanf(s, "%d", &px)
					refresh(px)
				},
			}),
			rasm.Init(
				&button.Button{String: "Measure again", OnClick: func() { refresh(rows[0].px) }},
			),
		},
	})

	return page(
		"Inter unless noted · Median render time per paragraph (11 runs, lower is faster). Cached display and GPU upload excluded.",
		append([]rasm.Widget{textSwitches(nodes[0].BaseWidget()), controls}, nodes...)...)
}

func textComparisons() []*textComparison {
	return []*textComparison{
		{title: "Subpixel positioning", detail: "Keeps fractional letter spacing.", off: gpu.TextWholeAdvances},
		{title: "Gamma correction", detail: "Lifts edge coverage (1.43).", off: gpu.TextLinearCoverage},
		{title: "Pixel alignment", detail: "Snaps origins, preserving width.", on: gpu.TextSnap},
		{
			title: "TrueType hinting · Go Regular", detail: "Fits outlines to the pixel grid.",
			off: gpu.TextSnap, on: gpu.TextSnap | gpu.TextHint,
		},
		{title: "LCD · horizontal RGB", detail: "Filters three samples per pixel.", on: gpu.TextLCD},
		{
			title: "All five · Go Regular", detail: "Anti-aliasing stays on for both.",
			off: gpu.TextWholeAdvances | gpu.TextLinearCoverage,
			on:  gpu.TextSnap | gpu.TextHint | gpu.TextLCD,
		},
	}
}

func textSwitches(sample *rasm.Base) rasm.Widget {
	toggle := func(title string, flag text.Mode, inverted bool) rasm.Widget {
		checked := (rasm.DefaultTextMode&flag != 0) != inverted

		return rasm.Init(&checkbox.Checkbox{
			Label: static.Text{String: title},
			Value: checkbox.State(checked),
			OnChange: func(on bool) {
				ctx := sample.Ctx()
				mode := ctx.TextMode() &^ flag

				if on != inverted {
					mode |= flag
				}

				if ctx != nil {
					ctx.SetTextMode(mode)
				}
			},
		})
	}

	return rasm.Init(&row.Row{
		Items:   []flex.Item{{}},
		Spacing: 8,
		Content: []rasm.Widget{
			rasm.Init(&static.Text{String: "Live UI", Bold: true}),
			toggle("Subpixel spacing", gpu.TextWholeAdvances, true),
			toggle("Gamma", gpu.TextLinearCoverage, true),
			toggle("Pixel alignment", gpu.TextSnap, false),
			toggle("TrueType hinting", gpu.TextHint, false),
			toggle("LCD (RGB)", gpu.TextLCD, false),
		},
	})
}

func (c *textComparison) Layout(_ *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	return 940, 90
}

func (c *textComparison) Placed(*rasm.Renderer) {
	width := min(420, (c.Box().W-250)/2)
	if width >= 170 && (c.samples[0] == nil || c.samples[0].W != width) {
		c.err = measureParagraphs(c, width)
	}
}

func measureParagraphs(c *textComparison, width int) error {
	var timings [2][11]time.Duration

	modes := [2]text.Mode{c.off, c.on}
	for side, mode := range modes {
		sample, err := c.face.Paragraph(specimen, c.px, width, 0xeeeeee, 0x202020, mode)
		if err != nil {
			return err
		}

		c.samples[side] = &gpu.Pixmap{W: sample.W, H: sample.H, PX: sample.PX}
	}

	for i := range timings[0] {
		for j := range 2 {
			side := (i + j) % 2
			start := time.Now()
			_, err := c.face.Paragraph(specimen, c.px, width, 0xeeeeee, 0x202020, modes[side])

			timings[side][i] = time.Since(start)

			if err != nil {
				return err
			}
		}
	}

	for i := range timings {
		slices.Sort(timings[i][:])

		c.times[i] = timings[i][len(timings[i])/2]
	}

	return nil
}

func (c *textComparison) Draw(rd *rasm.Renderer) {
	r := rd.R
	if r == nil {
		return
	}

	rd.ClipPush(rd.Bounds.X, rd.Bounds.Y, rd.Bounds.W, rd.Bounds.H)

	defer rd.ClipPop()

	x, y := float32(rd.Bounds.X), float32(rd.Bounds.Y)
	width := min(420, (rd.Bounds.W-250)/2)

	if width < 170 {
		r.DrawText(x+8, y+35, "Widen the window to compare text.", 14, [4]float32{0.8, 0.8, 0.8, 1})

		return
	}

	ink := [4]float32{0.95, 0.95, 0.95, 1}
	muted := [4]float32{0.68, 0.73, 0.79, 1}

	r.FillRect(x, y, float32(rd.Bounds.W), float32(rd.Bounds.H), [4]float32{0.09, 0.1, 0.12, 1})
	r.DrawText(x+12, y+35, c.title, 14, ink)
	r.DrawText(x+12, y+57, c.detail, 12, muted)

	if c.err != nil {
		r.DrawText(x+230, y+42, c.err.Error(), 13, ink)

		return
	}

	for i, pm := range c.samples {
		left := x + 232 + float32(i*(width+8))
		label := fmt.Sprintf("OFF   %.1f µs", float64(c.times[i])/1000)

		if i == 1 {
			label = fmt.Sprintf("ON   %.1f µs   ·   %+.1f%%", float64(c.times[i])/1000,
				100*(float64(c.times[i])/float64(max(1, c.times[0]))-1))
		}

		r.DrawText(left+5, y+19, label, 13, muted)
		r.DrawImage(left, y+27, float32(width), float32(pm.H), pm, nil, 1, gpu.ImageNearest)
	}
}
