// SPDX-License-Identifier: GPL-3.0-or-later

package timeline

import (
	"math"
	"slices"

	"github.com/emad-elsaid/rasm"
)

type edit struct {
	before  []Event
	preview []Event
	indices []int
	anchor  float64
	edge    int
}

// Events returns a snapshot including the active drag preview.
func (w *Timeline) Events() []Event {
	return slices.Clone(w.events)
}

// Selection returns selected indices in selection order.
func (w *Timeline) Selection() []int {
	return slices.Clone(w.selection)
}

// Range returns the ordered time selection; equal endpoints mean no range.
func (w *Timeline) Range() (float64, float64) {
	return min(w.rangeAnchor, w.rangeEnd), max(w.rangeAnchor, w.rangeEnd)
}

// ClearRange removes the time selection without firing OnRange.
func (w *Timeline) ClearRange() {
	w.ranging = false
	w.rangeAnchor, w.rangeEnd = 0, 0
	w.Invalidate()
}

// Cancel restores the event positions from before the current gesture.
func (w *Timeline) Cancel() {
	if w.edit != nil {
		w.events = w.edit.before
		w.edit = nil
		w.refresh()
	}

	w.scrubbing, w.ranging = false, false
}

func (w *Timeline) snap(at float64) float64 {
	return max(w.start, min(w.end, w.round(at)))
}

func (w *Timeline) round(at float64) float64 {
	if step := w.opt.Step; step > 0 && !math.IsInf(step, 0) {
		return math.Round(at/step) * step
	}

	return at
}

func (w *Timeline) pick(i int, r rasm.Rect, e *rasm.InputEvent) {
	pos := slices.Index(w.selection, i)

	toggle := w.opt.Editable && rasm.EvCtrl(e)
	switch {
	case toggle && pos >= 0:
		w.selection = slices.Delete(w.selection, pos, pos+1)
		w.selected = -1

		if len(w.selection) > 0 {
			w.selected = w.selection[len(w.selection)-1]
		}
	case toggle:
		w.selection = append(w.selection, i)
		w.selected = i
	default:
		if pos < 0 || !w.opt.Editable {
			w.selection = []int{i}
		}

		w.selected = i
		if w.opt.Editable {
			w.beginEdit(i, r, e.X)
		}
	}

	w.Invalidate()

	if w.opt.OnSelect != nil {
		w.opt.OnSelect(w.selected)
	}
}

func (w *Timeline) beginEdit(i int, r rasm.Rect, x int) {
	d := &edit{before: w.Events(), indices: w.Selection(), anchor: w.timeAt(x)}
	grip := min(rasm.RendererOf(w).Unit()/4, r.W()/3)

	if w.events[i].Duration > 0 {
		switch {
		case x-r.Xmin < grip:
			d.edge = -1
		case r.Xmax-x <= grip:
			d.edge = 1
		}
	}

	if d.edge != 0 {
		d.indices = []int{i}
	}

	w.edit = d
}

func (w *Timeline) preview(e *rasm.InputEvent) {
	d := w.edit
	base := d.before[w.selected]
	at := base.Start

	if d.edge > 0 {
		at += base.Duration
	}

	target := w.round(at + (w.timeAt(e.X) - d.anchor))
	shift := w.trackAt(e.Y) - base.Track

	if d.preview == nil {
		d.preview = slices.Clone(d.before)
	}

	next := d.preview
	for _, i := range d.indices {
		item := &next[i]

		*item = d.before[i]

		switch d.edge {
		case -1:
			item.Duration = base.Start + base.Duration - target
			item.Start = target
		case 1:
			item.Duration = target - base.Start
		default:
			item.Start = target + (item.Start - base.Start)

			item.Track += shift
		}

		if d.edge != 0 && item.Duration <= 0 {
			return
		}

		if item.Track < 0 || item.Track >= w.tracks {
			return
		}
	}

	if w.opt.NoOverlap && d.overlaps(next) {
		return
	}

	w.events, d.preview = next, w.events
	w.refresh()
}

func (d *edit) overlaps(events []Event) bool {
	for _, i := range d.indices {
		a := events[i]
		for j, b := range events {
			if i == j || a.Track != b.Track || a.Duration <= 0 || b.Duration <= 0 {
				continue
			}

			end := min(a.Start+a.Duration, b.Start+b.Duration)
			if max(a.Start, b.Start) < math.Nextafter(end, math.Inf(-1)) {
				return true
			}
		}
	}

	return false
}

func (d *edit) changed(events []Event) bool {
	for _, i := range d.indices {
		a, b := d.before[i], events[i]
		if a.Track != b.Track || a.Start != b.Start || a.Duration != b.Duration {
			return true
		}
	}

	return false
}

func (w *Timeline) weight(track int) int {
	if track < 0 || track >= len(w.opt.Tracks) {
		return 1
	}

	return max(1, w.opt.Tracks[track].Height)
}

func (w *Timeline) rowBounds(rd *rasm.Renderer, row int) (int, int) {
	top := w.Y + rd.Unit()
	height := max(0, w.Y+w.H-top)

	before, total := row, w.opt.Rows
	for i := 0; i < w.opt.Rows && w.first+i < len(w.opt.Tracks); i++ {
		extra := w.weight(w.first+i) - 1

		total += extra

		if i < row {
			before += extra
		}
	}

	return top + before*height/total, top + (before+w.weight(w.first+row))*height/total
}

func (w *Timeline) trackAt(y int) int {
	for row := range w.opt.Rows {
		_, bottom := w.rowBounds(rasm.RendererOf(w), row)
		if y < bottom {
			return w.first + row
		}
	}

	return w.first + w.opt.Rows - 1
}

func (w *Timeline) drawHeaders(rd *rasm.Renderer) {
	if w.header == 0 {
		return
	}

	rd.ClipPush(w.X, w.Y, w.header, w.H)

	defer rd.ClipPop()

	for row := range w.opt.Rows {
		i := row + w.first
		if i >= len(w.opt.Tracks) {
			break
		}

		y, bottom := w.rowBounds(rd, row)
		rd.TextIn(rasm.R(w.X, y, w.header, bottom-y), w.opt.Tracks[i].Label, rd.Theme.Text, rasm.AlignLeft, false)
	}
}
