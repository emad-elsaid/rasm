// SPDX-License-Identifier: GPL-3.0-or-later

// Package filelist displays a sortable directory listing with inline renaming.
package filelist

import (
	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/internal/filemodel"
)

type binding = filemodel.Link

// Filelist displays the filtered entries of its owning browser.
type Filelist struct {
	rasm.Base
	rasm.HoverIndex
	rasm.Editing

	rasm.VerticalScroll
	binding
	DragMode  int
	dragOrig  int
	RenameRow int
}

// New creates an independent file list with no selection.
func New() *Filelist {
	w := &Filelist{RenameRow: -1}
	rasm.InitBase(w, &w.HoverIndex, &w.VerticalScroll)

	w.binding = filemodel.ListLink(w)

	return w
}

// ResetView clears the scroll offset and hover row after navigation.
func (w *Filelist) ResetView() {
	w.Scroll = 0
	w.Hot = -1
}

// BeginRename opens the inline editor for row i and scrolls it into view.
func (w *Filelist) BeginRename(i int, name string) {
	w.RenameRow = i
	rasm.BeginEdit(w, name, true)
	w.Reveal(i)
}

const fbWheelRows = 2

const (
	fbColName = 0
	fbColDate = 1
	fbColSize = 2
	fbColNum  = 3
)

// shared: header clicks and row drawing must agree on column order.
var fbColumns = [fbColNum]struct {
	name  string
	sort  filemodel.FBSort
	align int
}{
	{"Name", filemodel.FBSortAlpha, rasm.AlignLeft},
	{"Date Modified", filemodel.FBSortTime, rasm.AlignLeft},
	{"Size", filemodel.FBSortSize, rasm.AlignRight},
}

type fbLayout struct {
	borderX, borderY, padTop, tileW, tileH, headerH, itemH, prvW, colPad int
	colW                                                                 [fbColNum]int
}

func fbListLayout(rd *rasm.Renderer, n *Filelist) fbLayout {
	var l fbLayout

	u := rd.Unit()

	l.borderX = int(0.4 * float32(u))
	l.borderY = int(0.05 * float32(u))
	l.padTop = 2 * l.borderY

	l.tileH = rasm.IRound(rasm.Ceil(rd.FontSize()*1.25) * 1.4) // 1.4 times the font height
	l.tileW = n.W - 2*l.borderX
	l.headerH = int(float32(l.tileH)*1.2) + 2*l.borderY
	l.itemH = l.tileH + 2*l.borderY

	l.prvW = int(float32(u) * 0.8)
	l.colPad = int(0.5 * float32(u))
	l.colW[fbColDate] = int(rd.TextWidth("30 Sep 2099 03:59", false) + 2*float32(l.colPad) + 0.5*float32(u))
	l.colW[fbColSize] = int(rd.TextWidth("098.7 MiB", false) + 2*float32(l.colPad))
	l.colW[fbColName] = l.tileW - l.colW[fbColDate] - l.colW[fbColSize]

	return l
}

func fbColumnX(n *Filelist, l *fbLayout, c int) int {
	x := n.X
	for k := range c {
		x += l.colW[k]
	}

	return x
}

func fbColumnAt(n *Filelist, l *fbLayout, x int) int {
	for c := range fbColNum {
		if x >= fbColumnX(n, l, c) && x < fbColumnX(n, l, c+1) {
			return c
		}
	}

	return -1
}

func fbContentH(n *Filelist, l *fbLayout) int {
	return filemodel.Of(n.binding).Nvis*l.itemH + 2*l.padTop
}

func fbViewH(n *Filelist, l *fbLayout) int {
	return max(0, n.H-l.headerH)
}

func fbMaxScroll(n *Filelist, l *fbLayout) int {
	return max(0, fbContentH(n, l)-fbViewH(n, l))
}

func fbViewRect(n *Filelist, l *fbLayout) rasm.Rect {
	return rasm.R(n.X, n.Y+l.headerH, n.W, fbViewH(n, l))
}

// fbTileRect returns the tile bounds in screen coordinates, with y increasing downward.
func fbTileRect(n *Filelist, l *fbLayout, i int) rasm.Rect {
	y := n.Y + l.headerH + l.padTop + l.borderY + i*l.itemH - n.Scroll

	return rasm.R(n.X+l.borderX, y, l.tileW, l.tileH)
}

// RowRect returns the tile bounds for visible entry i in window coordinates.
func (n *Filelist) RowRect(i int) rasm.Rect {
	l := fbListLayout(rasm.RendererOf(n), n)

	return fbTileRect(n, &l, i)
}

func fbRowAt(n *Filelist, l *fbLayout, y int) int {
	rel := y - (n.Y + l.headerH + l.padTop) + n.Scroll
	i := -1

	if y >= n.Y+l.headerH && rel >= 0 {
		i = rel / l.itemH
	}

	if i < filemodel.Of(n.binding).Nvis {
		return i
	}

	return -1
}

func fbHasScroller(n *Filelist, l *fbLayout) bool {
	return fbContentH(n, l) > fbViewH(n, l)
}

func fbScrollerRects(n *Filelist, l *fbLayout) (track, thumb rasm.Rect) {
	wide := filemodel.Of(n.binding).ScrollerHot || n.DragMode == 1
	area := fbViewRect(n, l)
	alpha := 0

	if wide {
		alpha = 255
	}

	return n.Ctx().ScrollerRects(area, n.Scroll, fbContentH(n, l), alpha)
}

// -- drawing -----------------------------------------------------------

// fbDrawName clips long names in the middle.
func fbDrawName(rd *rasm.Renderer, rect rasm.Rect, s string, col [4]uint8) {
	const ell = "…"

	length := len(s)

	buf := s
	for keep := length - 1; keep >= 0 && rd.TextWidth(buf, false) > float32(rect.W()); keep-- {
		l := keep / 2
		rs := length - (keep - keep/2)

		for l > 0 && (s[l]&0xC0) == 0x80 {
			l--
		}

		for rs < length && (s[rs]&0xC0) == 0x80 {
			rs++
		}

		buf = s[:l] + ell + s[rs:]
	}

	rd.TextInPad(rect, buf, col, rasm.AlignLeft, false, 0)
}

func fbDrawTileBackground(rd *rasm.Renderer, r rasm.Rect, i int, selected, highlighted bool) [4]uint8 {
	w := rd.Theme.ListItem
	state := 0

	if selected {
		w.Inner, w.Outline, w.Text = w.InnerSel, w.OutlineSel, w.TextSel

		state |= rasm.STSelect
	}

	if highlighted { // hover: at least 10%
		state |= rasm.STHover

		w.Inner[3] = min(229, w.Inner[3]) + 26
	}

	w = rd.ItemState(i, w, state)

	bgF, outlineF := rasm.RGBA(w.Inner), rasm.RGBA(w.Outline)
	rad := w.Roundness * float32(rd.Unit())

	if outlineF[3] > 0 {
		rd.RoundBox(float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(r.H()), rad, rasm.CnrAll, outlineF)
	}

	if bgF[3] > 0 {
		in := 0
		if outlineF[3] > 0 {
			in = 1
		}

		rd.RoundBox(float32(r.Xmin+in), float32(r.Ymin+in), float32(r.W()-2*in), float32(r.H()-2*in),
			max(0, rad-float32(in)), rasm.CnrAll, bgF)
	}

	return w.Text
}

// fbDrawBackground shades alternating rows.
func fbDrawBackground(rd *rasm.Renderer, n *Filelist, l *fbLayout, first, rows int) {
	alt := rasm.ColorOver(rd.Theme.FileRowAlternate, rd.Theme.FileBack)
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Theme.FileBack)

	for i := first | 1; i < first+rows; i += 2 {
		rd.Fill(float32(n.X), float32(fbTileRect(n, l, i).Ymin-l.borderY), float32(n.W),
			float32(l.itemH), alt)
	}
}

func fbDrawRow(rd *rasm.Renderer, n *Filelist, l *fbLayout, i int) {
	f := filemodel.Of(n.binding)
	e := filemodel.VisEntry(f, i)
	t := fbTileRect(n, l, i)

	filemodel.EntryDetails(f, e)

	editing := n.Edit != nil && i == n.RenameRow
	padx := int(0.1 * float32(rd.Unit()))

	var col [4]uint8

	if !editing {
		col = fbDrawTileBackground(rd, t, i, e.Sel, n.Hovered() && i == n.Hot)
	}

	alpha := float32(1)
	if e.Hidden {
		alpha = 0.5 // Hidden files use half opacity.
	}

	rd.Icon(e.Icon, float32(t.Xmin+padx)+float32(l.prvW)*0.5,
		float32(t.Ymin)+float32(t.H())*0.5, nil, alpha, 0)

	tr := t

	tr.Xmin += l.prvW + 2*padx + 1

	tr.Xmax = t.Xmin + l.colW[fbColName] - l.borderX

	if editing {
		const state = rasm.STSelect | rasm.STTextInput

		field := rasm.WidgetState(&rd.Theme.Textfield, state)
		rd.WidgetTextbut(&field, tr, state, rasm.CnrAll)
		rd.TeDraw(n.Edit, &tr, field.Text)
	} else {
		fbDrawName(rd, tr, e.Name, col)
	}

	var (
		details [fbColNum]string
		shown   [fbColNum]bool
	)

	if e.Kind != filemodel.FBKindParent {
		details[fbColDate], shown[fbColDate] = e.Date, true
	}

	if e.Kind == filemodel.FBKindFile {
		details[fbColSize], shown[fbColSize] = e.SizeStr, true
	}

	for c := fbColDate; c < fbColNum; c++ {
		cr := rasm.R(fbColumnX(n, l, c)+l.colPad, t.Ymin, l.colW[c]-2*l.colPad, t.H())
		if shown[c] {
			rd.TextInPad(cr, details[c], rd.Theme.FileText, fbColumns[c].align, false, 0)
		}
	}
}

// fbDrawHint displays an empty, filtered or error message in the first free tile.
func fbDrawHint(rd *rasm.Renderer, n *Filelist, l *fbLayout) {
	f := filemodel.Of(n.binding)
	if msg := filemodel.ConfirmText(f); msg != "" {
		h := l.tileH
		rd.Fill(float32(n.X), float32(n.Y+n.H-h), float32(n.W), float32(h), rasm.ColorShade(rd.Theme.FileBack, 11))
		rd.TextOut(float32(n.X+rd.Unit()), float32(n.Y+n.H-h)+0.7*float32(rd.Unit()), msg, rd.Theme.FileText, false)

		return
	}

	onlyParent := f.Nvis == 1 && filemodel.VisEntry(f, 0).Kind == filemodel.FBKindParent
	if f.Nvis > 0 && (!onlyParent || f.Err == "") {
		return
	}

	t := fbTileRect(n, l, f.Nvis)
	c := rd.Theme.FileText

	if f.Search == "" {
		c[3] /= 2
	}

	msg := "No items"
	if f.Err != "" {
		msg = f.Err
	} else if f.Search != "" {
		msg = "No results match the search filter"
	}

	rd.TextOut(float32(t.Xmin+rd.Unit()), float32(t.Ymin)+0.7*float32(rd.Unit()), msg, c, false)
}

// fbDrawColumnHeader draws the fixed header last.
func fbDrawColumnHeader(rd *rasm.Renderer, n *Filelist, l *fbLayout) {
	f := filemodel.Of(n.binding)
	back := rasm.ColorShade(rd.Theme.FileBack, 11)
	div := rasm.ColorShade(rd.Theme.FileBack, -10)
	divc, tc := rasm.RGBA(div), rasm.RGBA(rd.Theme.FileText)
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(l.headerH), back)

	dividerPad := 0.2 * float32(l.headerH)
	for c := range fbColNum {
		sx := fbColumnX(n, l, c)
		if f.Sort == fbColumns[c].sort { // the active sort triangle, 't' when inverted
			dir := byte('v')
			if f.Invert {
				dir = 't'
			}

			rd.Tria(float32(sx+l.colW[c])-0.3*float32(rd.Unit())-float32(l.colPad)/2.0,
				float32(n.Y)+float32(l.headerH)*0.5, dir, tc, 0)
		}

		hr := rasm.R(sx+l.colPad, n.Y+l.borderY, l.colW[c]-2*l.colPad, l.headerH-l.borderY)
		rd.TextInPad(hr, fbColumns[c].name, rd.Theme.FileText, rasm.AlignLeft, false, 0)

		if c != fbColName {
			rd.R.Line(float32(sx-1), float32(n.Y)+dividerPad, float32(sx-1),
				float32(n.Y+l.headerH)-dividerPad, 1, divc)
		}
	}

	rd.R.Line(float32(n.X), float32(n.Y)+0.5, float32(n.X+n.W), float32(n.Y)+0.5, 1, divc)
	rd.R.Line(float32(n.X), float32(n.Y+l.headerH)-0.5, float32(n.X+n.W),
		float32(n.Y+l.headerH)-0.5, 1, divc)
}

// Draw clamps scrolling and paints visible entries beneath a fixed header.
func (w *Filelist) Draw(rd *rasm.Renderer) {
	l := fbListLayout(rd, w)

	w.Scroll = rasm.ClampI(w.Scroll, 0, fbMaxScroll(w, &l))

	first := max(0, (w.Scroll-l.padTop)/l.itemH)
	rows := fbViewH(w, &l)/l.itemH + 2
	v := fbViewRect(w, &l)
	rd.ClipPush(v.Xmin, v.Ymin, v.W(), v.H()) // the header draws its own back
	fbDrawBackground(rd, w, &l, first, rows)

	for i := first; i < filemodel.Of(w.binding).Nvis && i < first+rows; i++ {
		fbDrawRow(rd, w, &l, i)
	}

	fbDrawHint(rd, w, &l)
	rd.ClipPop()
	fbDrawColumnHeader(rd, w, &l)

	if fbHasScroller(w, &l) {
		track, thumb := fbScrollerRects(w, &l)
		alpha := 0

		if filemodel.Of(w.binding).ScrollerHot || w.DragMode == 1 {
			alpha = 255
		}

		alpha = rasm.IRound(rd.Tween("scroll", float32(alpha), rd.Theme.Motion.Hover))
		rd.ScrollerDraw(track, thumb, alpha, w.DragMode == 1)
	}
}

// Reveal scrolls just enough to bring row i into view.
func (n *Filelist) Reveal(i int) {
	l := fbListLayout(rasm.RendererOf(n), n)
	y := l.padTop + i*l.itemH
	vh := fbViewH(n, &l)

	if y < n.Scroll {
		n.Scroll = y
	} else if y+l.itemH > n.Scroll+vh {
		n.Scroll = y + l.itemH - vh
	}

	n.Scroll = rasm.ClampI(n.Scroll, 0, fbMaxScroll(n, &l))
	rasm.Invalidate(n)
}

// -- list input --------------------------------------------------------

func fbEndRename(n *Filelist) {
	ctx := n.Ctx()
	if n.Edit != nil && ctx != nil && ctx.Focus == &n.Base {
		ctx.FocusNode(nil)
	}
}

func fbPressHeader(n *Filelist, l *fbLayout, e *rasm.InputEvent) int {
	f := filemodel.Of(n.binding)
	c := fbColumnAt(n, l, e.X)

	if c >= 0 {
		f.Invert = f.Sort == fbColumns[c].sort && !f.Invert
		f.Sort = fbColumns[c].sort
		filemodel.FilterSort(f)
	}

	return 1
}

// Press ends renaming and handles selection, sorting or scrollbar input.
func (w *Filelist) Press(e *rasm.InputEvent) int {
	f := filemodel.Of(w.binding)
	l := fbListLayout(rasm.RendererOf(w), w)
	fbEndRename(w)

	w.DragMode = 0
	if f.ScrollerHot && fbHasScroller(w, &l) && e.Y >= w.Y+l.headerH {
		return w.pressScroller(&l, e)
	}

	if e.Y < w.Y+l.headerH {
		return fbPressHeader(w, &l, e)
	}

	i := fbRowAt(w, &l, e.Y)
	if i >= 0 {
		filemodel.ClickSelect(f, i, e.Mods)

		return 1
	}

	filemodel.SelectNone(f) // empty space deselects

	f.Active = -1
	filemodel.UpdateExec(f)
	rasm.Invalidate(w)

	return 1
}

// Dbl opens an entry or repeats a header press.
func (w *Filelist) Dbl(e *rasm.InputEvent) int {
	f := filemodel.Of(w.binding)
	l := fbListLayout(rasm.RendererOf(w), w)
	i := fbRowAt(w, &l, e.Y)

	if e.Y < w.Y+l.headerH || w.DragMode == 1 || i < 0 {
		if e.Y < w.Y+l.headerH { // a header click toggles again
			return w.Press(e)
		}

		return 1
	}

	if !filemodel.VisEntry(f, i).Sel {
		filemodel.ClickSelect(f, i, 0)
	}

	filemodel.OpenEntry(f, i)

	return 1
}

// Drag updates the scroll offset during a scrollbar drag.
func (w *Filelist) Drag(e *rasm.InputEvent) int {
	l := fbListLayout(rasm.RendererOf(w), w)
	vh := max(1, fbViewH(w, &l))

	if w.DragMode != 1 {
		return 0
	}

	w.Scroll = rasm.ClampI(int(float64(w.dragOrig)+float64(e.Dy)*float64(fbContentH(w, &l))/float64(vh)), 0,
		fbMaxScroll(w, &l))
	rasm.Invalidate(w)

	return 1
}

// Release ends scrollbar dragging and requests a redraw.
func (w *Filelist) Release(e *rasm.InputEvent) int {
	w.DragMode = 0
	rasm.Invalidate(w)

	return 1
}

// fbScrollerEdge is the left edge of the strip the scroller can cover.
func fbScrollerEdge(n *Filelist) int {
	rd := rasm.RendererOf(n)

	return n.X + n.W - int(0.45*float32(rd.Unit())+2*rd.Px()) - int(0.3*float32(rd.Unit()))
}

func fbDirtyRow(n *Filelist, l *fbLayout, i int) {
	ctx := n.Ctx()
	v := fbViewRect(n, l)
	y := fbTileRect(n, l, i).Ymin - l.borderY

	if ctx != nil && i >= 0 {
		ctx.DirtyRect(rasm.Rect{Xmin: n.X, Ymin: max(y, v.Ymin), Xmax: n.X + n.W, Ymax: min(y+l.itemH, v.Ymax)})
	}
}

func fbDirtyScroller(n *Filelist, l *fbLayout) {
	ctx := n.Ctx()
	v := fbViewRect(n, l)

	if ctx != nil {
		ctx.DirtyRect(rasm.Rect{Xmin: fbScrollerEdge(n), Ymin: v.Ymin, Xmax: v.Xmax, Ymax: v.Ymax})
	}
}

// fbSetHover redraws only the affected rows and scroller.
func fbSetHover(n *Filelist, l *fbLayout, hot int, onScroller bool) {
	f := filemodel.Of(n.binding)
	if hot != n.Hot {
		fbDirtyRow(n, l, n.Hot)
		fbDirtyRow(n, l, hot)

		n.Hot = hot
	}

	if onScroller != f.ScrollerHot {
		fbDirtyScroller(n, l)

		f.ScrollerHot = onScroller
	}
}

func fbListMove(n *Filelist, e *rasm.InputEvent) int {
	l := fbListLayout(rasm.RendererOf(n), n)
	onScroller := fbHasScroller(n, &l) && e.Y >= n.Y+l.headerH && e.X >= fbScrollerEdge(n)
	hot := -1

	if !onScroller {
		hot = fbRowAt(n, &l, e.Y)
	}

	fbSetHover(n, &l, hot, onScroller)

	return 0
}

// Leave clears row and scrollbar hover highlights.
func (w *Filelist) Leave() int {
	l := fbListLayout(rasm.RendererOf(w), w)
	fbSetHover(w, &l, -1, false)

	return 0
}

// Wheel scrolls two rows per step and returns zero at a blocked edge.
func (w *Filelist) Wheel(e *rasm.InputEvent) int {
	if rasm.EvShift(e) {
		return 0
	}

	l := fbListLayout(rasm.RendererOf(w), w)
	ns := rasm.ClampI(w.Scroll-e.Delta*l.itemH*fbWheelRows, 0, fbMaxScroll(w, &l))

	if ns == w.Scroll {
		return 0
	}

	w.Scroll = ns
	rasm.Invalidate(w) // first, so the hover rows below merge into it
	fbListMove(w, e)

	return 1
}

// Key routes keystrokes to the rename field while editing.
func (w *Filelist) Key(e *rasm.InputEvent) int {
	if w.Edit != nil {
		return rasm.EditKey(w, e)
	}

	f := filemodel.Of(w.binding)
	if f.Self == nil {
		return 0
	}

	return filemodel.Keymap(f, e)
}

// FinishEdit applies a confirmed nonempty rename and clears the edit row.
func (w *Filelist) FinishEdit(confirm bool) {
	f := filemodel.Of(w.binding)
	i := w.RenameRow

	w.RenameRow = -1

	if confirm && w.Edit != nil && w.Edit.Text != "" {
		filemodel.Rename(f, i, w.Edit.Text)
	}

	rasm.Invalidate(w)
}

// CursorAt requests a text cursor only during renaming.
func (w *Filelist) CursorAt(x, y int) int {
	if w.Edit != nil {
		return rasm.CursorText
	}

	return rasm.CursorDefault
}

// Measure returns the pixel size of a 16 by 8 UI unit listing.
func (w *Filelist) Measure(rd *rasm.Renderer) (int, int) {
	return 16 * rd.Unit(), 8 * rd.Unit()
}

// View returns the first row, visible row count and total row count for axis zero.
func (w *Filelist) View(axis int) (first, visible, total int) {
	l := fbListLayout(rasm.RendererOf(w), w)
	if axis == 0 {
		return w.Scroll / max(1, l.itemH), fbViewH(w, &l) / max(1, l.itemH),
			filemodel.Of(w.binding).Nvis
	}

	return 0, 1, 1
}

// SetView scrolls axis zero to a row, clamped to the listing bounds.
func (w *Filelist) SetView(axis, first int) {
	l := fbListLayout(rasm.RendererOf(w), w)
	if axis == 0 {
		w.Scroll = rasm.ClampI(first*l.itemH, 0, fbMaxScroll(w, &l))
		rasm.Invalidate(w)
	}
}

// PointerMove tracks row and scrollbar hover.
func (w *Filelist) PointerMove(e *rasm.InputEvent) int {
	return fbListMove(w, e)
}

// WidgetInfo identifies the interactive directory listing.
func (w *Filelist) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "filelist", Flags: rasm.ClsInteractive}
}

func (w *Filelist) pressScroller(l *fbLayout, e *rasm.InputEvent) int {
	f := filemodel.Of(w.binding)

	f.ScrollerHot = true

	track, thumb := fbScrollerRects(w, l)
	vh := max(1, fbViewH(w, l))

	if e.Y < thumb.Ymin || e.Y >= thumb.Ymax {
		t := float32(e.Y-track.Ymin) / float32(vh) * float32(fbContentH(w, l))

		w.Scroll = rasm.ClampI(int(t-float32(vh)*0.5), 0, fbMaxScroll(w, l))
	}

	w.DragMode = 1
	w.dragOrig = w.Scroll
	rasm.Invalidate(w)

	return 1
}
