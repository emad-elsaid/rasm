// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"cmp"
	"fmt"
	"strconv"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/table"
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
	chart              *frameChart
	rows               *table.Table[*frameSample]
	summary            *label.Label
}

func legend(title string, color rasm.Color) rasm.Widget {
	return label.New(title, label.Opt{Icon: icons.Dot(), Color: &color, Bold: true, Fixed: true})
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

type frameChart struct {
	rasm.Base
	p *performance
}

func (t *frameChart) Measure(rd *rasm.Renderer) (float32, float32) {
	return 20 * rd.LayoutUnit(), 6 * rd.LayoutUnit()
}

func (t *frameChart) Press(e *input.Event) int {
	p := t.p
	j := e.Lx * max(40, len(p.samples)) / max(1, t.W)

	if j >= 0 && j < len(p.samples) && p.samples[j].visible {
		p.selected = p.samples[j]
		p.rows.Select(j)
		p.rows.ScrollIntoView()
		t.Invalidate()
	}

	return 1
}

func (t *frameChart) Draw(rd *rasm.Renderer) {
	rd.ClipPush(t.X, t.Y, t.W, t.H)
	defer rd.ClipPop()

	tint(rd, rasm.NodeRect(t), [4]float32{0.055, 0.075, 0.105, 1})

	peak := time.Second / 50
	for _, s := range t.p.samples {
		peak = max(peak, s.Elapsed)
	}

	scale := float32(t.H) / float32(peak)

	width := float32(t.W) / float32(max(40, len(t.p.samples)))

	selected := t.p.selected
	for j, s := range t.p.samples {
		x, y := float32(t.X)+float32(j)*width, float32(t.Y+t.H)
		if selected == s {
			rd.FillF(x, float32(t.Y), width, float32(t.H), [4]float32{1, 1, 1, 0.32})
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

	rd.FillF(float32(t.X), float32(t.Y+t.H)-float32(time.Second/60)*scale, float32(t.W), 1, [4]float32{1, 0.35, 0.3, 1})
}
