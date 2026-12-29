// SPDX-License-Identifier: GPL-3.0-or-later

// Package timeline displays timed events and interactive widgets in parallel tracks.
package timeline

import (
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Event marks a point or a positive-duration interval on a zero-based track.
type Event struct {
	Start, Duration float64
	Track           int
	Label           string
	BackgroundColor color.NRGBA
	Child           rasm.Widget // Optional interactive content in place of the marker.
}

// Timeline displays events in caller-defined units such as frames or seconds.
type Timeline struct {
	rasm.Base
	rasm.Container

	caption text.Text

	Rows                        int // Visible tracks, default 1.
	Tracks                      []Track
	Step                        float64 // Positive values snap ruler ticks, scrubbing, range endpoints and edits.
	Editable                    bool
	NoOverlap                   bool // Reject edits that overlap other intervals on the same track.
	Format                      func(float64) string
	OnSelect                    func(int) // Primary selection, or -1 when cleared.
	OnSeek                      func(float64)
	OnRange                     func(start, end float64)
	OnEdit                      func([]Event) // Committed snapshot in original event order.
	events                      []Event
	start, end, cursor          float64
	first, trackCount, selected int
	scrubbing, showCursor       bool
	selection                   []int
	edit                        *edit
	ranging                     bool
	rangeAnchor, rangeEnd       float64
	header                      float32
	lastX, lastY                int
}

type edit struct {
	before  []Event
	preview []Event
	indices []int
	anchor  float64
	edge    int
}

// Track sets a fixed header label and a relative height in row units (default one).
type Track struct {
	Label  string
	Height int
}

// Init binds the timeline at its final address.
func (w *Timeline) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w, w.Mixed())
	w.caption.Meta.SetDecorative()

	w.Rows = max(1, w.Rows)
	w.Tracks = slices.Clone(w.Tracks)
	w.end = 1
	w.selected = -1
	w.trackCount = max(w.Rows, len(w.Tracks))
}

// ChildCount includes the caption and event widgets.
func (w *Timeline) ChildCount() int {
	return 1 + w.Members().ChildCount()
}

// Child returns the caption first, followed by event widgets.
func (w *Timeline) Child(i int) rasm.Widget {
	if i == 0 {
		return &w.caption
	}

	return w.Members().Child(i - 1)
}

// Metadata enables pointer selection and scrubbing.
func (*Timeline) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "timeline", A11yRole: a11y.RoleGroup, Flags: rasm.ClsInteractive | rasm.ClsDrags}
}

// SetEvents copies events in paint order, detaches removed children and clears selection.
func (w *Timeline) SetEvents(events []Event) {
	children := make(map[*rasm.Base]bool)

	w.events = slices.Clone(events)
	w.trackCount = max(w.Rows, len(w.Tracks))
	w.edit = nil
	w.selection = nil

	for i, e := range w.events {
		w.trackCount = max(w.trackCount, e.Track+1)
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

	for i := w.ChildCount() - 1; i >= 0; i-- {
		c := w.ChildBase(i)
		if c != &w.caption.Base && !children[c] {
			w.Remove(c)
		}
	}

	w.first = min(w.first, max(0, w.trackCount-w.Rows))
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
func (w *Timeline) View() (start, end float64) {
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

		w.first = max(0, track-w.Rows+1, min(track, w.first))
	}

	w.refresh()
}

// Layout reserves space for the ruler and the tallest visible set of tracks.
func (w *Timeline) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	units, peak := w.Rows, w.Rows
	for i := range w.Tracks {
		units += w.weight(i) - w.weight(i-w.Rows)

		peak = max(peak, units)
	}

	width, height = 20*rd.LayoutUnit(), float32(1+peak)*rd.LayoutUnit()
	if c.MinWidth != c.MaxWidth {
		return width, height
	}

	cw, ch := c.Clamp(width, height)
	view := rasm.R(0, 0, cw, ch)

	view.Xmin = w.labelWidth(rd, cw)

	for _, e := range w.events {
		if e.Child == nil || rasm.BaseOf(e.Child).Parent() != &w.Base {
			continue
		}

		r := w.bounds(rd, view, e)
		if r.W() <= 0 || r.H() <= 0 {
			rd.Omit(e.Child)

			continue
		}

		if e.Duration <= 0 {
			markerWidth := rasm.Layout(e.Child, rd, rasm.Loose(0)).PreferredWidth

			r.Xmin += (r.W() - markerWidth) / 2

			r.Xmax = r.Xmin + markerWidth
		}

		if w.Editable && r.H() > 0 {
			r.Ymin += min(rd.LayoutUnit()/3, r.H()/2)
		}

		rd.Place(rasm.Layout(e.Child, rd, rasm.Tight(r.W(), r.H())), r.Xmin, r.Ymin)
	}

	return width, height
}

// Placed updates interaction visibility for events on the selected tracks.
func (w *Timeline) Placed(rd *rasm.Renderer) {
	w.header = w.labelWidth(rd, w.Box().LayoutRect.W())

	for _, e := range w.events {
		if e.Child == nil || rasm.BaseOf(e.Child).Parent() != &w.Base {
			continue
		}

		r := w.bounds(rd, w.trackRect(), e)
		rasm.BaseOf(e.Child).SetLayoutHidden(r.W() <= 0 || r.H() <= 0)
	}
}

// DrawTree clips interactive children to their events above the time ruler and markers.
func (w *Timeline) DrawTree(rd *rasm.Renderer) {
	rd.ClipPush(rd.Bounds.X, rd.Bounds.Y, rd.Bounds.W, rd.Bounds.H)
	defer rd.ClipPop()

	rd.Fill(float32(rd.Bounds.X), float32(rd.Bounds.Y), float32(rd.Bounds.W), float32(rd.Bounds.H), rd.Theme.FileBack)
	w.drawHeaders(rd)
	rd.ClipPush(rd.Bounds.X+w.headerWidth(), rd.Bounds.Y, rd.Bounds.W-w.headerWidth(), rd.Bounds.H)

	defer rd.ClipPop()

	w.ruler(rd)

	if w.rangeAnchor != w.rangeEnd {
		a, b := w.Range()
		x := w.x(max(w.start, a))

		if width := w.x(min(w.end, b)) - x; width > 0 {
			rd.FillF(
				float32(x+rd.Offset().X),
				float32(rd.Bounds.Y),
				float32(width),
				float32(rd.Bounds.H),
				colors.RGBAAlpha(rd.Theme.Text, 0.16),
			)
		}
	}

	w.drawEvents(rd)

	if w.showCursor && w.cursor >= w.start && w.cursor <= w.end {
		rd.Fill(float32(w.x(w.cursor)+rd.Offset().X), float32(rd.Bounds.Y), 1, float32(rd.Bounds.H), rd.Theme.Text)
	}

	for _, c := range w.ChildBases() {
		if c != &w.caption.Base && c.Visible() {
			r := rasm.NodeRect(c).Add(rd.Offset())
			rd.ClipPush(r.Min.X, r.Min.Y, r.Dx(), r.Dy())
			rasm.DrawTree(c, rd)
			rd.ClipPop()
		}
	}
}

// Hit keeps clipped children out of the fixed header.
func (w *Timeline) Hit(x, y int) *rasm.Base {
	if x >= w.Box().X+w.headerWidth() {
		for i := w.ChildCount() - 1; i >= 0; i-- {
			child := w.ChildBase(i)
			if child.Parent() != &w.Base || child == &w.caption.Base {
				continue
			}

			if hit := rasm.Hit(child, x, y); hit != nil {
				return hit
			}
		}
	}

	return &w.Base
}

// Press selects events, starts a Shift range or scrubs empty space.
func (w *Timeline) Press(e *input.Event) int {
	w.lastX, w.lastY = e.X, e.Y
	w.scrubbing = false
	w.ranging = false
	w.edit = nil

	if e.X < w.Box().X+w.headerWidth() {
		return 0
	}

	if e.Shift() {
		w.ranging = true
		w.rangeAnchor = w.snap(w.timeAt(e.X))

		return w.Drag(e)
	}

	for i, event := range slices.Backward(w.events) {
		r := w.eventRect(rasm.RendererOf(w), event)
		if (event.Child == nil || w.Editable) && image.Pt(e.X, e.Y).In(r) {
			w.pick(i, r, e)

			return 1
		}
	}

	w.scrubbing = true

	return w.Drag(e)
}

// Drag previews an edit, extends a range or moves the playhead.
func (w *Timeline) Drag(e *input.Event) int {
	w.lastX, w.lastY = e.X, e.Y
	if w.edit != nil {
		w.preview(e)

		return 1
	}

	if w.ranging {
		w.rangeEnd = w.snap(w.timeAt(e.X))
		w.Invalidate()

		if w.OnRange != nil {
			w.OnRange(w.Range())
		}

		return 1
	}

	if !w.scrubbing {
		return 0
	}

	w.SetCursor(w.snap(w.timeAt(e.X)))

	if w.OnSeek != nil {
		w.OnSeek(w.cursor)
	}

	return 1
}

// Release commits a changed edit once.
func (w *Timeline) Release(e *input.Event) int {
	if e.X != w.lastX || e.Y != w.lastY {
		w.Drag(e)
	}

	d := w.edit

	w.edit = nil
	w.scrubbing, w.ranging = false, false

	if d != nil && w.OnEdit != nil && d.changed(w.events) {
		w.OnEdit(w.Events())
	}

	return 1
}

// Wheel scrolls tracks, Shift pans time and Ctrl zooms around the pointer.
func (w *Timeline) Wheel(e *input.Event) int {
	if e.Delta == 0 {
		return 0
	}

	switch {
	case e.Ctrl():
		at := w.timeAt(e.X)
		scale := math.Pow(0.8, float64(e.Delta))
		w.SetView(at+float64((w.start-at)*scale), at+float64((w.end-at)*scale))
	case e.Shift():
		d := (w.end - w.start) * float64(e.Delta) / 10
		w.SetView(w.start-d, w.end-d)
	default:
		first := max(0, min(w.first-e.Delta, w.trackCount-w.Rows))
		if first == w.first {
			return 0
		}

		w.first = first
		w.refresh()
	}

	return 1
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
func (w *Timeline) Range() (start, end float64) {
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

func (w *Timeline) refresh() {
	if w.ChildCount() > 1 {
		w.Relayout()
	}

	w.Invalidate()
}

func (w *Timeline) headerWidth() int {
	return scalar.IRound(w.Box().LayoutRect.Xmin+w.header) - w.Box().X
}

func (w *Timeline) labelWidth(rd *rasm.Renderer, width float32) float32 {
	var header float32

	for _, track := range w.Tracks {
		if track.Label != "" {
			header = max(header, text.PlainWidth(rd, track.Label)+rd.LayoutUnit())
		}
	}

	return min(width/3, header)
}

func (w *Timeline) trackRect() rasm.Rect {
	r := w.Box().LayoutRect

	r.Xmin += w.header

	return r
}

func (w *Timeline) timeAt(x int) float64 {
	r := w.trackRect()

	return w.start + (w.end-w.start)*float64(float32(x)-r.Xmin)/float64(max(1, r.W()-1))
}

func (w *Timeline) x(at float64) int {
	return scalar.IRound(w.layoutX(w.trackRect(), at))
}

func (w *Timeline) layoutX(r rasm.Rect, at float64) float32 {
	f := (at - w.start) / (w.end - w.start)
	offset := f * float64(max(0, r.W()-1))

	return r.Xmin + float32(max(-1e7, min(1e7, offset)))
}

func (w *Timeline) eventRect(rd *rasm.Renderer, e Event) image.Rectangle {
	r := w.bounds(rd, w.trackRect(), e)
	if e.Child != nil && e.Duration <= 0 && r.H() > 0 {
		box := rasm.BaseOf(e.Child).Box().LayoutRect

		r.Xmin, r.Xmax = box.Xmin, box.Xmax
	}

	return r.Snap()
}

func (w *Timeline) bounds(rd *rasm.Renderer, view rasm.Rect, e Event) rasm.Rect {
	if e.Child != nil && rasm.BaseOf(e.Child).Parent() != &w.Base {
		return rasm.Rect{}
	}

	row := e.Track - w.first
	end := e.Start + max(0, e.Duration)

	if row < 0 || row >= w.Rows || !(e.Start <= w.end && end >= w.start) {
		return rasm.Rect{}
	}

	u := rd.LayoutUnit()
	y, bottom := w.rowBounds(rd, view, row)
	x := w.layoutX(view, e.Start)
	width := max(3, w.layoutX(view, end)-x)

	if e.Duration <= 0 {
		width = max(3, u/3)

		x -= width / 2
	}

	if e.Child == nil && width <= max(3, u/3) {
		x = max(view.Xmin, min(x, view.Xmax-width))
	}

	return rasm.R(x, y+2, width, max(0, bottom-y-4))
}

func (w *Timeline) ruler(rd *rasm.Renderer) {
	u := rd.Unit()
	width := rd.Bounds.W - w.headerWidth()
	count := max(1, width/max(1, 5*u))
	ticks := count
	step := w.Step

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
		at := w.start + (w.end-w.start)*float64(i)/float64(count)

		if stride > 0 {
			at = w.round((first + float64(i)) * stride)
		}

		x := w.x(at) + rd.Offset().X
		s := strconv.FormatFloat(at, 'g', 5, 64)

		if w.Format != nil {
			s = w.Format(at)
		}

		rd.FillF(float32(x), float32(rd.Bounds.Y), 1, float32(rd.Bounds.H), colors.RGBAAlpha(rd.Theme.Text, 0.16))
		w.caption.Paint(rd, rasm.Pixels(x, rd.Bounds.Y, width/count, u), s, rd.Theme.Text, rasm.AlignLeft, rd.Pad())
	}
}

func (w *Timeline) snap(at float64) float64 {
	return max(w.start, min(w.end, w.round(at)))
}

func (w *Timeline) round(at float64) float64 {
	if step := w.Step; step > 0 && !math.IsInf(step, 0) {
		return math.Round(at/step) * step
	}

	return at
}

func (w *Timeline) pick(i int, r image.Rectangle, e *input.Event) {
	pos := slices.Index(w.selection, i)

	toggle := w.Editable && e.Ctrl()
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
		if pos < 0 || !w.Editable {
			w.selection = []int{i}
		}

		w.selected = i
		if w.Editable {
			w.beginEdit(i, r, e.X)
		}
	}

	w.Invalidate()

	if w.OnSelect != nil {
		w.OnSelect(w.selected)
	}
}

func (w *Timeline) beginEdit(i int, r image.Rectangle, x int) {
	d := &edit{before: w.Events(), indices: w.Selection(), anchor: w.timeAt(x)}
	grip := min(rasm.RendererOf(w).Unit()/4, r.Dx()/3)

	if w.events[i].Duration > 0 {
		switch {
		case x-r.Min.X < grip:
			d.edge = -1
		case r.Max.X-x <= grip:
			d.edge = 1
		}
	}

	if d.edge != 0 {
		d.indices = []int{i}
	}

	w.edit = d
}

func (w *Timeline) preview(e *input.Event) {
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

		if item.Track < 0 || item.Track >= w.trackCount {
			return
		}
	}

	if w.NoOverlap && d.overlaps(next) {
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
	if track < 0 || track >= len(w.Tracks) {
		return 1
	}

	return max(1, w.Tracks[track].Height)
}

func (w *Timeline) rowBounds(rd *rasm.Renderer, view rasm.Rect, row int) (y0, y1 float32) {
	top := view.Ymin + rd.LayoutUnit()
	height := max(0, view.Ymax-top)

	before, total := row, w.Rows
	for i := 0; i < w.Rows && w.first+i < len(w.Tracks); i++ {
		extra := w.weight(w.first+i) - 1

		total += extra

		if i < row {
			before += extra
		}
	}

	after := before + w.weight(w.first+row)

	return top + float32(before)*height/float32(total), top + float32(after)*height/float32(total)
}

func (w *Timeline) trackAt(y int) int {
	for row := range w.Rows {
		_, bottom := w.rowBounds(rasm.RendererOf(w), w.trackRect(), row)
		if y < scalar.IRound(bottom) {
			return w.first + row
		}
	}

	return w.first + w.Rows - 1
}

func (w *Timeline) drawEvents(rd *rasm.Renderer) {
	for i, e := range w.events {
		r := w.eventRect(rd, e).Add(rd.Offset())
		if r.Empty() {
			continue
		}

		if slices.Contains(w.selection, i) {
			rd.Fill(float32(r.Min.X-1), float32(r.Min.Y-1), float32(r.Dx()+2), float32(r.Dy()+2), rd.Theme.Text)
		}

		if e.Child != nil && !w.Editable {
			continue
		}

		bg := e.BackgroundColor
		if bg == (color.NRGBA{}) {
			bg = rd.Theme.Selection
		}

		rd.Fill(float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), bg)

		if e.Child == nil && e.Label != "" && r.Dx() > rd.Unit() {
			rd.ClipPush(r.Min.X, r.Min.Y, r.Dx(), r.Dy())
			w.caption.Paint(rd, r, e.Label, rd.Theme.ListItem.TextSel, rasm.AlignLeft, rd.Pad())
			rd.ClipPop()
		}
	}
}

func (w *Timeline) drawHeaders(rd *rasm.Renderer) {
	if w.headerWidth() == 0 {
		return
	}

	rd.ClipPush(rd.Bounds.X, rd.Bounds.Y, w.headerWidth(), rd.Bounds.H)

	defer rd.ClipPop()

	for row := range w.Rows {
		i := row + w.first
		if i >= len(w.Tracks) {
			break
		}

		y, bottom := w.rowBounds(rd, rd.Bounds.LayoutRect, row)
		w.caption.Paint(rd,
			rasm.R(rd.Bounds.LayoutRect.Xmin, y, w.header, bottom-y).Snap(),
			w.Tracks[i].Label,
			rd.Theme.Text,
			rasm.AlignLeft,
			rd.Pad(),
		)
	}
}
