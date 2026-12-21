// SPDX-License-Identifier: GPL-3.0-or-later

package inspector

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/number"
	"github.com/emad-elsaid/rasm/widgets/row"
	"github.com/emad-elsaid/rasm/widgets/table"
	"github.com/emad-elsaid/rasm/widgets/toggle"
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
	chart              *timeline
	rows               *table.Table[*frameSample]
	summary            *label.Label
}

func (i *Inspector) performancePage() rasm.Widget {
	p := &i.performance

	p.changed = true
	p.chart = &timeline{p: p}
	rasm.InitBase(p.chart)

	p.chart.Meta.Name = "frame timeline"
	p.chart.Meta.Flags = rasm.ClsInteractive
	p.chart.Meta.Cursor = rasm.CursorHand
	p.chart.SetDescription("Click a bar to locate its frame in the table")

	p.summary = label.New("", label.Opt{Bold: true})
	p.rows = table.New(frameColumns(), nil, table.Opt{Rows: 4, Fill: true, OnChange: func(index int) {
		p.selected = p.samples[index]
		p.chart.Invalidate()
	}})
	p.rows.SortBy(0, true)
	p.rows.SetFilter(func(s *frameSample) bool { return s.visible })

	return column.New(
		column.Opt{Padding: 8, Spacing: new(8)},
		row.New(row.Opt{},
			toggle.New("Pause recording", false, toggle.Opt{Fixed: true, OnChange: func(on bool) { p.paused = on }}),
			action("Clear", func() {
				p.recording = nil

				i.updatePerformance()
			}),
			action("Copy CSV", i.copyFrames), p.summary),
		p.chart,
		row.New(row.Opt{Spacing: new(10)},
			legend("Layout", rasm.Color{0.3, 0.7, 1, 1}), legend("Paint", rasm.Color{0.67, 0.45, 1, 1}),
			legend("Submit", rasm.Color{1, 0.66, 0.25, 1}), legend("Other", rasm.Color{0.58, 0.65, 0.7, 1}),
			label.New("60 Hz budget  ·  16.67 ms", label.Opt{Muted: true, Align: rasm.AlignRight})),
		i.frameFilters(),
		p.rows,
	)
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

func (i *Inspector) frameFilters() rasm.Widget {
	p := &i.performance
	metrics := p.rows.Headers[1:]

	p.metric = dropdown.New("Filter", metrics, metrics[0], dropdown.Opt{
		OnChange: func(string) { i.updatePerformance() },
	})
	p.minimum = number.New(
		"Minimum",
		0,
		number.Opt{Min: new(0.0), Precision: new(3), OnChange: func(float64) { i.updatePerformance() }},
	)

	slow := checkbox.New("Over budget only", false, checkbox.Opt{Fixed: true, OnChange: func(on bool) {
		p.slowOnly = on

		i.updatePerformance()
	}})

	return row.New(row.Opt{}, p.metric, p.minimum, slow, action("Reset filters", func() {
		p.metric.SetValueSilent(0)
		p.minimum.SetValueSilent(0)
		slow.SetValueSilent(0)

		p.slowOnly = false

		i.updatePerformance()
	}))
}

func (i *Inspector) recordFrame() {
	i.changed = true

	s := i.Last

	s.Regions = nil
	i.sequence++

	i.recording = appendBounded(i.recording, &frameSample{Stats: s, id: i.sequence}, 180)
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

func (i *Inspector) updatePerformance() {
	p := &i.performance

	p.changed = false
	clear(p.samples)

	p.samples = append(p.samples[:0], p.recording...)
	p.chart.Invalidate()

	col := int(p.metric.Value) + 1
	minimum := p.minimum.Value

	if col <= 4 {
		minimum *= float64(time.Millisecond)
	}

	var (
		total, peak time.Duration
		slow        int
	)

	for _, s := range p.samples {
		total += s.Elapsed

		peak = max(peak, s.Elapsed)

		if s.Elapsed > time.Second/60 {
			slow++
		}

		s.visible = (!p.slowOnly || s.Elapsed > time.Second/60) && float64(s.values()[col]) >= minimum
	}

	p.rows.SetData(p.samples)

	if p.selected != nil {
		p.rows.Select(slices.Index(p.samples, p.selected))

		if p.rows.Selected() < 0 {
			p.selected = nil
		}
	}

	avg := total / time.Duration(max(1, len(p.samples)))
	setLabel(p.summary, fmt.Sprintf("%d/%d shown    All frames: avg %s    max %s    %d over budget",
		p.rows.Len(), len(p.samples), avg.Round(time.Microsecond), peak.Round(time.Microsecond), slow))
}

func (i *Inspector) copyFrames() {
	var csv strings.Builder

	csv.WriteString("frame,elapsed_ns,layout_ns,paint_ns,submit_ns,layouts,draws,pixels\n")

	for j := range i.performance.rows.Len() {
		s := i.performance.rows.Row(j)
		fmt.Fprintf(
			&csv,
			"%d,%d,%d,%d,%d,%d,%d,%d\n",
			s.id,
			s.Elapsed,
			s.Layout,
			s.Paint,
			s.Submit,
			s.Layouts,
			s.Draws,
			s.Pixels,
		)
	}

	i.copyText(csv.String())
}

type timeline struct {
	rasm.Base
	p *performance
}

func (t *timeline) Measure(rd *rasm.Renderer) (int, int) {
	return 20 * rd.Unit(), 6 * rd.Unit()
}

func (t *timeline) Press(e *rasm.InputEvent) int {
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

func (t *timeline) Draw(rd *rasm.Renderer) {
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
