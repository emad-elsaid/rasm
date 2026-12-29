// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"cmp"
	"fmt"
	"image"
	"image/color"
	"strconv"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	picture "github.com/emad-elsaid/rasm/widgets/image"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/table"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/viewport"
)

type frameSample struct {
	Stats

	id      int64
	visible bool
}

type performance struct {
	changed            bool
	paused             bool
	recording, samples []*frameSample
	selected           *frameSample
	sequence           int64
	slowOnly           bool
	metric             *dropdown.Dropdown
	minimum            *number.Number
	chart              *viewport.Viewport
	rows               *table.Table[*frameSample]
	summary            *text.Text
}

func legend(title string, ink color.NRGBA) rasm.Widget {
	return picture.IconLabel(icons.Dot(), &text.Text{
		String: title,
		Color:  &ink,
		Bold:   true,
	})
}

func frameColumns() []table.Column[*frameSample] {
	titles := []string{"Frame", "Total (ms)", "Layout (ms)", "Paint (ms)", "Submit (ms)", "Layouts", "Draws", "Pixels"}

	columns := make([]table.Column[*frameSample], len(titles))
	for j, title := range titles {
		columns[j] = table.Column[*frameSample]{
			Title: title, Align: rasm.AlignRight, Descending: true,
			Text:    func(s *frameSample) string { return s.cell(j) },
			Compare: func(a, b *frameSample) int { return cmp.Compare(a.values()[j], b.values()[j]) },
		}
	}

	columns[0].Align = rasm.AlignLeft

	return columns
}

func (s *frameSample) values() [8]int64 {
	return [8]int64{
		s.id,
		int64(s.Elapsed),
		int64(s.Layout),
		int64(s.Paint),
		int64(s.Submit),
		int64(s.Layouts),
		int64(s.Draws),
		int64(s.Pixels),
	}
}

func (s *frameSample) cell(col int) string {
	if col == 0 {
		title := fmt.Sprintf("#%d", s.id)
		if s.Elapsed > time.Second/60 {
			title += "    Slow"
		}

		return title
	}

	v := s.values()[col]
	if col <= 4 {
		return strconv.FormatFloat(float64(v)/float64(time.Millisecond), 'f', 3, 64)
	}

	return strconv.FormatInt(v, 10)
}

func (p *performance) pressChart(e *input.Event) int {
	j := e.Lx * max(40, len(p.samples)) / max(1, p.chart.Box().W)

	if j >= 0 && j < len(p.samples) && p.samples[j].visible {
		p.selected = p.samples[j]
		p.rows.Select(j)
		p.rows.ScrollIntoView()
		p.chart.Invalidate()
	}

	return 1
}

func (p *performance) drawChart(rd *rasm.Renderer, rect image.Rectangle, _ error) {
	t := p.chart

	tint(rd, rect, [4]float32{0.055, 0.075, 0.105, 1})

	peak := time.Second / 50
	for _, s := range p.samples {
		peak = max(peak, s.Elapsed)
	}

	scale := float32(t.Box().H) / float32(peak)

	width := float32(t.Box().W) / float32(max(40, len(p.samples)))

	selected := p.selected
	for j, s := range p.samples {
		x, y := float32(t.Box().X)+float32(j)*width, float32(t.Box().Y+t.Box().H)
		if selected == s {
			rd.FillF(x, float32(t.Box().Y), width, float32(t.Box().H), [4]float32{1, 1, 1, 0.32})
		}

		bar := func(d time.Duration, c [4]float32) {
			if d <= 0 {
				return
			}

			h := float32(d) * scale

			y -= h

			if !s.visible {
				c[3] = 0.22
			}

			rd.FillF(x, y, max(1, width-1), h, c)
		}
		bar(s.Layout, [4]float32{0.3, 0.7, 1, 1})
		bar(s.Paint, [4]float32{0.67, 0.45, 1, 1})
		bar(s.Submit, [4]float32{1, 0.66, 0.25, 1})
		bar(s.Elapsed-s.Layout-s.Paint-s.Submit, [4]float32{0.58, 0.65, 0.7, 1})
	}

	rd.FillF(
		float32(t.Box().X),
		float32(t.Box().Y+t.Box().H)-float32(time.Second/60)*scale,
		float32(t.Box().W),
		1,
		[4]float32{1, 0.35, 0.3, 1},
	)
}
