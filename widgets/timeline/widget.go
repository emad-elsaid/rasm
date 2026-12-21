// SPDX-License-Identifier: GPL-3.0-or-later

// Package timeline displays timed events and interactive widgets in parallel tracks.
package timeline

import (
	"math"
	"slices"
	"strconv"

	"github.com/emad-elsaid/rasm"
)

// Event marks a point or a positive-duration interval on a zero-based track.
type Event struct {
	Start, Duration float64
	Track           int
	Label           string
	Color           [4]uint8
	Child           rasm.Widget // Optional interactive content in place of the marker.
}

// Timeline displays events in caller-defined units such as frames or seconds.
type Timeline struct {
	rasm.Base
	opt                     Opt
	events                  []Event
	start, end, cursor      float64
	first, tracks, selected int
	scrubbing, showCursor   bool
	selection               []int
	edit                    *edit
	ranging                 bool
	rangeAnchor, rangeEnd   float64
	header                  int
	lastX, lastY            int
}

// New creates a timeline with a visible range of [0, 1].
func New(o Opt) *Timeline {
	o.Rows = max(1, o.Rows)
	o.Tracks = slices.Clone(o.Tracks)

	w := &Timeline{opt: o, end: 1, selected: -1, tracks: max(o.Rows, len(o.Tracks))}
	rasm.InitBase(w)
	o.Apply(w)

	return w
}

// WidgetInfo enables pointer selection and scrubbing.
func (*Timeline) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "timeline", A11yRole: rasm.RoleGroup, Flags: rasm.ClsInteractive | rasm.ClsDrags}
}

// SetEvents copies events in paint order, detaches removed children and clears selection.
func (w *Timeline) SetEvents(events []Event) {
	children := make(map[*rasm.Base]bool)

	w.events = slices.Clone(events)
	w.tracks = max(w.opt.Rows, len(w.opt.Tracks))
	w.edit = nil
	w.selection = nil

	for i, e := range w.events {
		w.tracks = max(w.tracks, e.Track+1)
		if e.Child == nil {
			continue
		}

		b := rasm.BaseOf(e.Child)
		if children[b] || !w.Add(e.Child) {
			w.events[i].Child = nil

			continue
		}

		children[b] = true
	}

	for _, c := range slices.Backward(w.Kids) {
		if !children[c] {
			w.Remove(c)
		}
	}

	w.first = min(w.first, max(0, w.tracks-w.opt.Rows))
	w.selected = -1
	w.refresh()
}

// SetView sets the visible time interval, ignoring invalid ranges.
func (w *Timeline) SetView(start, end float64) {
	if !(start < end) || math.IsInf(end-start, 0) {
		return
	}

	w.start, w.end = start, end
	w.refresh()
}

// View returns the visible time interval.
func (w *Timeline) View() (float64, float64) {
	return w.start, w.end
}

// SetCursor displays the playhead without firing OnSeek; NaN hides it.
func (w *Timeline) SetCursor(at float64) {
	w.cursor, w.showCursor = at, !math.IsNaN(at)
	w.Invalidate()
}

// Selected returns the selected event index or -1.
func (w *Timeline) Selected() int {
	return w.selected
}

// Select reveals the event's track without firing OnSelect; invalid indices clear selection.
func (w *Timeline) Select(index int) {
	if w.edit != nil {
		w.Cancel()
	}

	w.selection = nil
	w.selected = -1

	if index >= 0 && index < len(w.events) {
		w.selected = index
		w.selection = []int{index}

		track := w.events[index].Track

		w.first = max(0, track-w.opt.Rows+1, min(track, w.first))
	}

	w.refresh()
}

// Measure reserves space for the ruler and the tallest visible set of tracks.
func (w *Timeline) Measure(rd *rasm.Renderer) (int, int) {
	units, peak := w.opt.Rows, w.opt.Rows
	for i := range w.opt.Tracks {
		units += w.weight(i) - w.weight(i-w.opt.Rows)

		peak = max(peak, units)
	}

	return 20 * rd.Unit(), (1 + peak) * rd.Unit()
}

// Arrange positions child widgets within the visible portion of their events.
func (w *Timeline) Arrange(rd *rasm.Renderer) {
	w.header = 0
	for _, track := range w.opt.Tracks {
		if track.Label != "" {
			w.header = min(w.W/3, max(w.header, int(rd.TextWidth(track.Label, false))+rd.Unit()))
		}
	}

	for _, e := range w.events {
		if e.Child == nil || rasm.BaseOf(e.Child).Parent != &w.Base {
			continue
		}

		r := w.bounds(rd, e)
		if w.opt.Editable && r.H() > 0 {
			r.Ymin += min(rd.Unit()/3, r.H()/2)
		}

		rasm.BaseOf(e.Child).SetLayoutHidden(r.W() <= 0 || r.H() <= 0)
		rasm.Arrange(e.Child, r.Xmin, r.Ymin, r.W(), r.H(), rd)
	}
}

// DrawTree clips interactive children to their events above the time ruler and markers.
func (w *Timeline) DrawTree(rd *rasm.Renderer) {
	rd.ClipPush(w.X, w.Y, w.W, w.H)
	defer rd.ClipPop()

	rd.Fill(float32(w.X), float32(w.Y), float32(w.W), float32(w.H), rd.Theme.FileBack)
	w.drawHeaders(rd)
	rd.ClipPush(w.X+w.header, w.Y, w.W-w.header, w.H)

	defer rd.ClipPop()

	w.ruler(rd)

	if w.rangeAnchor != w.rangeEnd {
		a, b := w.Range()
		x := w.x(max(w.start, a))

		if width := w.x(min(w.end, b)) - x; width > 0 {
			rd.FillF(float32(x), float32(w.Y), float32(width), float32(w.H), rasm.RGBAAlpha(rd.Theme.Text, 0.16))
		}
	}

	for i, e := range w.events {
		r := w.bounds(rd, e)
		if r.W() <= 0 || r.H() <= 0 {
			continue
		}

		if slices.Contains(w.selection, i) {
			rd.Fill(float32(r.Xmin-1), float32(r.Ymin-1), float32(r.W()+2), float32(r.H()+2), rd.Theme.Text)
		}

		if e.Child != nil && !w.opt.Editable {
			continue
		}

		color := e.Color
		if color == [4]uint8{} {
			color = rd.Theme.Selection
		}

		rd.Fill(float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(r.H()), color)

		if e.Child == nil && e.Label != "" && r.W() > rd.Unit() {
			rd.ClipPush(r.Xmin, r.Ymin, r.W(), r.H())
			rd.TextIn(r, e.Label, rd.Theme.ListItem.TextSel, rasm.AlignLeft, false)
			rd.ClipPop()
		}
	}

	if w.showCursor && w.cursor >= w.start && w.cursor <= w.end {
		rd.Fill(float32(w.x(w.cursor)), float32(w.Y), 1, float32(w.H), rd.Theme.Text)
	}

	for _, c := range w.Kids {
		if c.Visible() {
			rd.ClipPush(c.X, c.Y, c.W, c.H)
			rasm.DrawTree(c, rd)
			rd.ClipPop()
		}
	}
}

// Hit keeps clipped children out of the fixed header.
func (w *Timeline) Hit(x, y int) *rasm.Base {
	if x >= w.X+w.header {
		for _, child := range slices.Backward(w.Kids) {
			if hit := rasm.Hit(child, x, y); hit != nil {
				return hit
			}
		}
	}

	return &w.Base
}

// Press selects events, starts a Shift range or scrubs empty space.
func (w *Timeline) Press(e *rasm.InputEvent) int {
	w.lastX, w.lastY = e.X, e.Y
	w.scrubbing = false
	w.ranging = false
	w.edit = nil

	if e.X < w.X+w.header {
		return 0
	}

	if rasm.EvShift(e) {
		w.ranging = true
		w.rangeAnchor = w.snap(w.timeAt(e.X))

		return w.Drag(e)
	}

	for i, event := range slices.Backward(w.events) {
		r := w.bounds(rasm.RendererOf(w), event)
		if (event.Child == nil || w.opt.Editable) && r.Inside(e.X, e.Y) {
			w.pick(i, r, e)

			return 1
		}
	}

	w.scrubbing = true

	return w.Drag(e)
}

// Drag previews an edit, extends a range or moves the playhead.
func (w *Timeline) Drag(e *rasm.InputEvent) int {
	w.lastX, w.lastY = e.X, e.Y
	if w.edit != nil {
		w.preview(e)

		return 1
	}

	if w.ranging {
		w.rangeEnd = w.snap(w.timeAt(e.X))
		w.Invalidate()

		if w.opt.OnRange != nil {
			w.opt.OnRange(w.Range())
		}

		return 1
	}

	if !w.scrubbing {
		return 0
	}

	w.SetCursor(w.snap(w.timeAt(e.X)))

	if w.opt.OnSeek != nil {
		w.opt.OnSeek(w.cursor)
	}

	return 1
}

// Release commits a changed edit once.
func (w *Timeline) Release(e *rasm.InputEvent) int {
	if e.X != w.lastX || e.Y != w.lastY {
		w.Drag(e)
	}

	d := w.edit

	w.edit = nil
	w.scrubbing, w.ranging = false, false

	if d != nil && w.opt.OnEdit != nil && d.changed(w.events) {
		w.opt.OnEdit(w.Events())
	}

	return 1
}

// Wheel scrolls tracks, Shift pans time and Ctrl zooms around the pointer.
func (w *Timeline) Wheel(e *rasm.InputEvent) int {
	if e.Delta == 0 {
		return 0
	}

	switch {
	case rasm.EvCtrl(e):
		at := w.timeAt(e.X)
		scale := math.Pow(0.8, float64(e.Delta))
		w.SetView(at+(w.start-at)*scale, at+(w.end-at)*scale)
	case rasm.EvShift(e):
		d := (w.end - w.start) * float64(e.Delta) / 10
		w.SetView(w.start-d, w.end-d)
	default:
		first := max(0, min(w.first-e.Delta, w.tracks-w.opt.Rows))
		if first == w.first {
			return 0
		}

		w.first = first
		w.refresh()
	}

	return 1
}

func (w *Timeline) refresh() {
	if len(w.Kids) > 0 {
		w.Relayout()
	}

	w.Invalidate()
}

func (w *Timeline) timeAt(x int) float64 {
	return w.start + (w.end-w.start)*(float64(x-w.X-w.header)/float64(max(1, w.W-w.header-1)))
}

func (w *Timeline) x(at float64) int {
	f := (at - w.start) / (w.end - w.start)
	offset := math.Round(f * float64(max(0, w.W-w.header-1)))

	return w.X + w.header + int(max(-1e7, min(1e7, offset)))
}

func (w *Timeline) bounds(rd *rasm.Renderer, e Event) rasm.Rect {
	if e.Child != nil && rasm.BaseOf(e.Child).Parent != &w.Base {
		return rasm.Rect{}
	}

	row := e.Track - w.first
	end := e.Start + max(0, e.Duration)

	if row < 0 || row >= w.opt.Rows || !(e.Start <= w.end && end >= w.start) {
		return rasm.Rect{}
	}

	u := rd.Unit()
	y, bottom := w.rowBounds(rd, row)
	x := w.x(e.Start)
	width := max(3, w.x(end)-x)

	if e.Duration <= 0 {
		width = max(3, u/3)
		if e.Child != nil {
			width, _ = rasm.Natural(e.Child, rd)
		}

		x -= width / 2
	}

	if e.Child == nil && width <= max(3, u/3) {
		x = max(w.X+w.header, min(x, w.X+w.W-width))
	}

	return rasm.R(x, y+2, width, max(0, bottom-y-4))
}

func (w *Timeline) ruler(rd *rasm.Renderer) {
	u := rd.Unit()
	width := w.W - w.header
	count := max(1, width/max(1, 5*u))
	ticks := count
	step := w.opt.Step

	var first, stride float64

	if step > 0 && !math.IsInf(step, 0) {
		stride = max(step, w.round((w.end-w.start)/float64(count)))
		// Allow one rounding unit when a decimal endpoint lies on the grid.
		ceil := func(at float64) float64 {
			return math.Ceil(math.Nextafter(at/stride, math.Inf(-1)))
		}

		first = ceil(w.start)
		ticks = int(ceil(w.end) - first)
	}

	for i := range ticks {
		x := w.X + w.header + i*width/count
		at := w.timeAt(x)

		if stride > 0 {
			at = w.round((first + float64(i)) * stride)
			x = w.x(at)
		}

		s := strconv.FormatFloat(at, 'g', 5, 64)
		if w.opt.Format != nil {
			s = w.opt.Format(at)
		}

		rd.FillF(float32(x), float32(w.Y), 1, float32(w.H), rasm.RGBAAlpha(rd.Theme.Text, 0.16))
		rd.TextIn(rasm.R(x, w.Y, width/count, u), s, rd.Theme.Text, rasm.AlignLeft, false)
	}
}
