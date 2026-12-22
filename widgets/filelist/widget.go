// SPDX-License-Identifier: GPL-3.0-or-later

// Package filelist displays a sortable directory listing with inline renaming.
package filelist

import (
	"bufio"
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/core"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/internal/rename"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/dropdown"
	"github.com/emad-elsaid/rasm/widgets/search"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/toggle"
)

// Filelist displays the filtered entries of its owning browser.
type Filelist struct {
	rasm.Base
	rasm.HoverIndex
	rasm.Editing

	rasm.VerticalScroll
	browser   *Browser
	DragMode  int
	dragOrig  int
	RenameRow int
}

// New creates an independent file list with no selection.
func New() *Filelist {
	w := &Filelist{RenameRow: -1}
	rasm.InitBase(w, &w.HoverIndex, &w.VerticalScroll)

	w.browser = &Browser{List: w, Active: -1, Anchor: -1}

	return w
}

// Browser returns the directory state backing the list.
func (w *Filelist) Browser() *Browser {
	return w.browser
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
	sort  FBSort
	align int
}{
	{"Name", FBSortAlpha, rasm.AlignLeft},
	{"Date Modified", FBSortTime, rasm.AlignLeft},
	{"Size", FBSortSize, rasm.AlignRight},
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
	return len(n.browser.vis)*l.itemH + 2*l.padTop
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

	if i < len(n.browser.vis) {
		return i
	}

	return -1
}

func fbHasScroller(n *Filelist, l *fbLayout) bool {
	return fbContentH(n, l) > fbViewH(n, l)
}

func fbScrollerRects(n *Filelist, l *fbLayout) (track, thumb rasm.Rect) {
	wide := n.browser.scrollerHot || n.DragMode == 1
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
	f := n.browser
	e := f.VisEntry(i)
	t := fbTileRect(n, l, i)

	f.entryDetails(e)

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

	if e.Kind != FBKindParent {
		details[fbColDate], shown[fbColDate] = e.Date, true
	}

	if e.Kind == FBKindFile {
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
	f := n.browser
	if msg := f.ConfirmText(); msg != "" {
		h := l.tileH
		rd.Fill(float32(n.X), float32(n.Y+n.H-h), float32(n.W), float32(h), rasm.ColorShade(rd.Theme.FileBack, 11))
		rd.TextOut(float32(n.X+rd.Unit()), float32(n.Y+n.H-h)+0.7*float32(rd.Unit()), msg, rd.Theme.FileText, false)

		return
	}

	onlyParent := len(f.vis) == 1 && f.VisEntry(0).Kind == FBKindParent
	if len(f.vis) > 0 && (!onlyParent || f.Err == "") {
		return
	}

	t := fbTileRect(n, l, len(f.vis))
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
	f := n.browser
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

	for i := first; i < len(w.browser.vis) && i < first+rows; i++ {
		fbDrawRow(rd, w, &l, i)
	}

	fbDrawHint(rd, w, &l)
	rd.ClipPop()
	fbDrawColumnHeader(rd, w, &l)

	if fbHasScroller(w, &l) {
		track, thumb := fbScrollerRects(w, &l)
		alpha := 0

		if w.browser.scrollerHot || w.DragMode == 1 {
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
	f := n.browser
	c := fbColumnAt(n, l, e.X)

	if c >= 0 {
		f.Invert = f.Sort == fbColumns[c].sort && !f.Invert
		f.Sort = fbColumns[c].sort
		f.FilterSort()
	}

	return 1
}

// Press ends renaming and handles selection, sorting or scrollbar input.
func (w *Filelist) Press(e *rasm.InputEvent) int {
	f := w.browser
	l := fbListLayout(rasm.RendererOf(w), w)
	fbEndRename(w)

	w.DragMode = 0
	if f.scrollerHot && fbHasScroller(w, &l) && e.Y >= w.Y+l.headerH {
		return w.pressScroller(&l, e)
	}

	if e.Y < w.Y+l.headerH {
		return fbPressHeader(w, &l, e)
	}

	i := fbRowAt(w, &l, e.Y)
	if i >= 0 {
		f.ClickSelect(i, e.Mods)

		return 1
	}

	f.SelectNone() // empty space deselects

	f.Active = -1
	f.UpdateExec()
	rasm.Invalidate(w)

	return 1
}

// Dbl opens an entry or repeats a header press.
func (w *Filelist) Dbl(e *rasm.InputEvent) int {
	f := w.browser
	l := fbListLayout(rasm.RendererOf(w), w)
	i := fbRowAt(w, &l, e.Y)

	if e.Y < w.Y+l.headerH || w.DragMode == 1 || i < 0 {
		if e.Y < w.Y+l.headerH { // a header click toggles again
			return w.Press(e)
		}

		return 1
	}

	if !f.VisEntry(i).Sel {
		f.ClickSelect(i, 0)
	}

	f.OpenEntry(i)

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
	f := n.browser
	if hot != n.Hot {
		fbDirtyRow(n, l, n.Hot)
		fbDirtyRow(n, l, hot)

		n.Hot = hot
	}

	if onScroller != f.scrollerHot {
		fbDirtyScroller(n, l)

		f.scrollerHot = onScroller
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

	f := w.browser
	if f.Self == nil {
		return 0
	}

	return f.Keymap(e)
}

// FinishEdit applies a confirmed nonempty rename and clears the edit row.
func (w *Filelist) FinishEdit(confirm bool) {
	f := w.browser
	i := w.RenameRow

	w.RenameRow = -1

	if confirm && w.Edit != nil && w.Edit.Text != "" {
		f.Rename(i, w.Edit.Text)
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
			len(w.browser.vis)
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
	f := w.browser

	f.scrollerHot = true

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

// FBMode selects which paths the browser accepts.
type FBMode int

const (
	// FBModeOpen selects existing files.
	FBModeOpen FBMode = iota
	// FBModeSave accepts a new filename or confirms an overwrite.
	FBModeSave
	// FBModeDirectory selects a folder.
	FBModeDirectory
)

// FBState tracks whether the user is browsing, has chosen paths or has cancelled.
type FBState int

const (
	// FBStateCancelled marks cancellation without accepting paths.
	FBStateCancelled FBState = -1
	// FBStateBrowsing keeps the dialog open for input.
	FBStateBrowsing FBState = 0
	// FBStateChosen makes the result paths available to the caller.
	FBStateChosen FBState = 1
)

// FBKind distinguishes files, directories and the parent entry.
type FBKind int

const (
	// FBKindFile marks a file subject to filename filters.
	FBKindFile FBKind = iota
	// FBKindDir marks a directory the user can enter.
	FBKindDir
	// FBKindParent navigates up one directory and bypasses filtering.
	FBKindParent
)

// FBSort selects the name, modification time or size column for sorting.
type FBSort int

const (
	// FBSortAlpha orders entries by name.
	FBSortAlpha FBSort = iota
	// FBSortTime orders entries by modification time.
	FBSortTime
	// FBSortSize orders entries by byte count.
	FBSortSize
)

// FBCategory identifies a places panel in display order.
type FBCategory int

const (
	// FBCatVolumes lists drives and mount points.
	FBCatVolumes FBCategory = iota
	// FBCatSystem lists home and standard user directories.
	FBCatSystem
	// FBCatBookmarks lists user-saved directories.
	FBCatBookmarks
	// FBCatRecent lists recent directories, newest first.
	FBCatRecent
)

// FBCatNum counts the places panels.
const FBCatNum = 4

// FBEntry describes one file, directory or parent row.
type FBEntry struct {
	Name   string
	Kind   FBKind
	Hidden bool
	Link   bool
	Sel    bool
	Size   int64
	Mtime  time.Time

	// cached on first draw
	HasDetails bool
	Icon       icons.Icon
	Date       string
	SizeStr    string
}

// FBPlace describes a directory shortcut in the places menu.
type FBPlace struct {
	Path  string
	Label string
	Icon  icons.Icon
}

// FBFilter is one dropdown entry.
type FBFilter struct {
	Label string
	Pats  []string
}

// Browser holds the directory and selection state shared by a browser and its file list.
type Browser struct {
	HistoryLimit, RecentLimit int
	Self                      rasm.Widget
	Mode                      FBMode
	Multiple                  bool
	State                     FBState
	Dir                       string
	ExecLabel                 string
	Err                       string
	Confirm                   string // Path armed for delete
	armedName                 string // filename field text when armed

	// Directory listing
	all []FBEntry
	vis []int // visible entries: filtered and sorted

	Active      int // visible index, -1 none
	Anchor      int
	Sort        FBSort
	Invert      bool
	Search      string
	Filters     []FBFilter
	scrollerHot bool
	today       time.Time
	yesterday   time.Time

	Back []string
	Fwd  []string

	// fsmenu
	Places        [FBCatNum][]FBPlace
	PlaceMenus    [FBCatNum]*PlaceMenu
	BookmarksPath string
	bookmarksBad  bool

	Result []string

	// parts; BHidden's value is the show-hidden setting
	BPrev, BNext, BParent, BRefresh, BNewDir *button.Button
	BCancel, BExec                           *button.Button
	Path, Fname                              *text.Text
	SearchF                                  *search.Search
	BHidden                                  *toggle.Toggle
	Side                                     *column.Column

	List     *Filelist
	FilterDD *dropdown.Dropdown

	// region rects, screen space
	RSide, RHeader, RExec rasm.Rect
}

// -- keymap ------------------------------------------------------------

type fbAction func(f *Browser, mods int)

func fbActCancel(f *Browser, mods int) {
	f.Finish(FBStateCancelled)
}

func fbActParent(f *Browser, mods int) {
	f.GoParent()
}

func fbActBack(f *Browser, mods int) {
	f.GoBack()
}

func fbActForward(f *Browser, mods int) {
	f.GoForward()
}

// ActDelete requests deletion of the active entry.
func ActDelete(f *Browser, mods int) {
	f.Delete(f.Active)
}

func fbActRefresh(f *Browser, mods int) {
	f.Reload()
}

func fbActNewFolder(f *Browser, mods int) {
	f.CreateFolder()
}

func fbActRename(f *Browser, mods int) {
	f.fbRenameBegin(f.Active)
}

func fbActActivate(f *Browser, mods int) {
	fbActivate(f)
}

func fbActBookmark(f *Browser, mods int) {
	f.fbBookmarkDir()
}

func fbActHidden(f *Browser, mods int) {
	if f.BHidden != nil {
		f.BHidden.Value = rasm.Btof(!f.ShowHidden())
		rasm.Invalidate(f.BHidden)
	}

	f.FilterSort()
}

func fbActUp(f *Browser, mods int) {
	to := 0
	if f.Active >= 0 {
		to = f.Active - 1
	}

	f.Walk(to, mods)
}

func fbActDown(f *Browser, mods int) {
	to := 0
	if f.Active >= 0 {
		to = f.Active + 1
	}

	f.Walk(to, mods)
}

func fbActHome(f *Browser, mods int) {
	f.Walk(0, mods)
}

func fbActEnd(f *Browser, mods int) {
	f.Walk(len(f.vis)-1, mods)
}

func fbActPageUp(f *Browser, mods int) {
	to := max(f.Active, 0)
	f.Walk(to-f.fbPageRows(), mods)
}

func fbActPageDown(f *Browser, mods int) {
	to := max(f.Active, 0)
	f.Walk(to+f.fbPageRows(), mods)
}

// SelectAll selects or clears eligible entries, including folders in directory mode.
func (f *Browser) SelectAll(on bool) {
	for i := 0; f.Multiple && i < len(f.vis); i++ {
		v := f.VisEntry(i)

		v.Sel = on && v.Kind != FBKindParent &&
			(f.Mode == FBModeDirectory || v.Kind == FBKindFile)
	}

	f.UpdateExec()
	rasm.Invalidate(f.List)
}

func fbActSelectAll(f *Browser, mods int) {
	f.SelectAll(true)
}

func fbActDeselectAll(f *Browser, mods int) {
	f.SelectAll(false)
}

type shortcut struct {
	Keysym string
	Mods   int
	fn     fbAction
}

// KeymapTable matches Ctrl and Alt exactly; Shift passes through.
func KeymapTable() []shortcut {
	return []shortcut{
		{"Escape", 0, fbActCancel},
		{"BackSpace", 0, fbActParent},
		{"Up", rasm.Alt, fbActParent},
		{"Left", rasm.Alt, fbActBack},
		{"Right", rasm.Alt, fbActForward},
		{"h", rasm.Ctrl, fbActHidden},
		{"b", rasm.Ctrl, fbActBookmark},
		{"r", 0, fbActRefresh},
		{"i", 0, fbActNewFolder},
		{"Delete", 0, ActDelete},
		{"F2", 0, fbActRename},
		{"Return", rasm.Ctrl, fbActRename},
		{"Return", 0, fbActActivate},
		{"KP_Enter", 0, fbActActivate},
		{"Up", 0, fbActUp},
		{"Down", 0, fbActDown},
		{"Home", 0, fbActHome},
		{"End", 0, fbActEnd},
		{"Prior", 0, fbActPageUp},
		{"Next", 0, fbActPageDown},
		{"a", 0, fbActSelectAll},
		{"a", rasm.Alt, fbActDeselectAll},
	}
}

// Keymap dispatches a browser shortcut and returns 1 if handled.
func (f *Browser) Keymap(e *rasm.InputEvent) int {
	mods := e.Mods & (rasm.Ctrl | rasm.Alt)
	if f.Confirm != "" && (!rasm.KeysymIs(e.Keysym, "Delete") || f.fbFieldText() != f.armedName) {
		f.fbConfirmCancel()

		if rasm.KeysymIs(e.Keysym, "Escape") {
			return 1
		}
	}

	for _, k := range KeymapTable() {
		if mods == k.Mods && rasm.KeysymIs(e.Keysym, k.Keysym) {
			k.fn(f, e.Mods)

			return 1
		}
	}

	return 0
}

// -- properties --------------------------------------------------------

// ApplyFile sets the filename and changes directories if the path includes a folder.
func (f *Browser) ApplyFile(v string) {
	i := len(v)
	for i > 0 && !fbOSIsSep(v[i-1]) {
		i--
	}

	name := v[i:]
	if i > 0 {
		dir := v[:i-1]
		if dir == "" {
			dir = string(fbOSSep())
		}

		f.Navigate(dir, false)
	}

	if f.Fname != nil {
		f.Fname.Text = name
		rasm.Invalidate(f.Fname)
	}

	f.UpdateExec()
}

// -- navigation and history --------------------------------------------

func fbHistoryPush(stack []string, dir string, limit int) []string {
	if limit > 0 && len(stack) >= limit {
		drop := len(stack) - limit + 1
		clear(stack[:drop])

		stack = stack[drop:]
	}

	return append(stack, dir)
}

// HistoryFree clears both directory history stacks.
func (f *Browser) HistoryFree() {
	f.Back = nil
	f.Fwd = nil
}

// GoBack visits the preceding directory in the history.
func (f *Browser) GoBack() {
	f.fbHistoryStep(&f.Back, &f.Fwd)
}

// GoForward revisits the next directory after going back.
func (f *Browser) GoForward() {
	f.fbHistoryStep(&f.Fwd, &f.Back)
}

// Navigate changes directories and optionally updates navigation history.
func (f *Browser) Navigate(dirIn string, history bool) {
	dir := dirIn
	if dir == "" {
		dir = "."
	}

	dir = PathNormalize(dir)
	f.Confirm = ""
	dir = PathSlashEnsure(dir)

	if !PathIsDir(dir) { // keep the current folder
		if f.Path != nil {
			f.Path.Text = f.Dir
			rasm.Invalidate(f.Path)
		}

		return
	}

	if history && f.Dir != "" && dir != f.Dir {
		f.Back = fbHistoryPush(f.Back, f.Dir, f.HistoryLimit)
		f.Fwd = nil
	}

	f.Dir = dir
	f.ReadDir()

	f.Active = -1
	f.Anchor = -1
	f.FilterSort()

	if f.List != nil {
		f.List.ResetView()
	}

	f.fbUpdateParts()
	rasm.Emit(f.Self, rasm.EvChange, nil, 0, 0)
}

// GoParent visits the parent directory when one exists.
func (f *Browser) GoParent() {
	if p, ok := PathParent(f.Dir); ok {
		f.Navigate(p, true)
	}
}

// Reload rescans the current directory.
func (f *Browser) Reload() {
	active, anchor := f.fbRowName(f.Active), f.fbRowName(f.Anchor)
	f.ReadDir()
	f.fbFilterSortKeep(active, anchor)
}

// -- new folder, rename, delete ----------------------------------------

// CreateFolder creates an untitled directory with a numeric suffix if needed.
func (f *Browser) CreateFolder() {
	name := "untitled"

	p := PathJoin(f.Dir, name)
	for i := 1; PathExists(p) && i < 1000; i++ {
		name = fmt.Sprintf("untitled.%03d", i)
		p = PathJoin(f.Dir, name)
	}

	if !fbOSMkdir(p) {
		f.Err = "Could not create new folder"
		rasm.Invalidate(f.List)

		return
	}

	f.Reload()
	f.fbSelectByName(name)
	f.fbRenameBegin(f.Active)
}

// Rename rejects path separators and existing names.
func (f *Browser) Rename(i int, name string) bool {
	e := f.VisEntry(i)
	if e == nil || name == e.Name {
		return false
	}

	from := PathJoin(f.Dir, e.Name)
	to := PathJoin(f.Dir, name)
	invalid := name == "." || !filepath.IsLocal(name) || filepath.Base(name) != name

	if invalid || RenameTo(from, to) != nil {
		f.Err = fmt.Sprintf("Could not rename \"%s\"", e.Name)
		rasm.Invalidate(f.List)

		return false
	}

	f.Reload()
	f.fbSelectByName(name)

	return true
}

// RenameTo renames without replacing; only a case-only rename of one entry may target an existing name.
func RenameTo(from, to string) error {
	if fbCaseOnlyRename(from, to) {
		return os.Rename(from, to)
	}

	return rename.NoReplace(from, to)
}

// fbCaseOnlyRename is whether to names the same directory entry as from, differing only in case.
func fbCaseOnlyRename(from, to string) bool {
	if from == to || filepath.Dir(from) != filepath.Dir(to) ||
		!strings.EqualFold(filepath.Base(from), filepath.Base(to)) {
		return false
	}

	sa, errA := os.Lstat(from)
	sb, errB := os.Lstat(to)

	if errA != nil || errB != nil || !os.SameFile(sa, sb) {
		return false
	}

	// two listed names are hard links, not one case-insensitive entry
	ents, err := os.ReadDir(filepath.Dir(from))
	if err != nil {
		return false
	}

	var hasFrom, hasTo bool

	for _, e := range ents {
		hasFrom = hasFrom || e.Name() == filepath.Base(from)
		hasTo = hasTo || e.Name() == filepath.Base(to)
	}

	return !hasFrom || !hasTo
}

// fbErrReason is the OS reason of an error, without the operation and path.
func fbErrReason(err error) string {
	if pe, ok := errors.AsType[*fs.PathError](err); ok {
		return pe.Err.Error()
	}

	return err.Error()
}

// Delete requires a second call on the same entry and removes symlinks without following them.
func (f *Browser) Delete(i int) bool {
	e := f.VisEntry(i)
	if e == nil || e.Kind == FBKindParent {
		return false
	}

	p := PathJoin(f.Dir, e.Name)
	if f.Confirm != p {
		f.Confirm = p
		f.armedName = f.fbFieldText()
		f.Err = ""
		rasm.Invalidate(f.List)

		return false
	}

	f.Confirm = ""
	if err := os.Remove(p); err != nil {
		f.Err = fmt.Sprintf("Could not delete \"%s\": %s", e.Name, fbErrReason(err))
		rasm.Invalidate(f.List)

		return false
	}

	f.Reload()

	return true
}

// ConfirmText is the status line of an armed delete.
func (f *Browser) ConfirmText() string {
	if f.Confirm == "" {
		return ""
	}

	return fmt.Sprintf("Press Delete again to permanently delete \"%s\" (Esc cancels)", PathBasename(f.Confirm))
}

// -- execute and cancel ------------------------------------------------

// UpdateExec labels the action "Overwrite" when saving over an existing file.
func (f *Browser) UpdateExec() {
	labels := [...]string{"Open", "Save", "Accept"}
	typed := ""

	if f.Fname != nil {
		typed = f.Fname.Text
	}

	p := PathResolve(f.Dir, typed)
	overwrite := f.Mode == FBModeSave && typed != "" && PathExists(p) && !PathIsDir(p)
	label := labels[f.Mode]

	if overwrite {
		label = "Overwrite"
	} else if f.ExecLabel != "" {
		label = f.ExecLabel
	}

	if f.BExec != nil && f.BExec.Text != label {
		f.BExec.Text = label
		rasm.Relayout(f.BExec)
	}

	rasm.Invalidate(f.BExec)
}

// Finish records the dialog state, saves successful choices in recent places and emits a submit event.
func (f *Browser) Finish(state FBState) {
	f.State = state
	if state == FBStateChosen {
		f.AddRecent(f.Dir)
		f.SaveBookmarks()
	}

	rasm.Emit(f.Self, rasm.EvSubmit, nil, float64(state), 0)
}

// Submit resolves the current choice or enters a typed directory.
func (f *Browser) Submit() {
	f.Result = nil
	if f.Mode == FBModeDirectory {
		f.fbSubmitDirectory()

		return
	}

	typed := ""
	if f.Fname != nil {
		typed = f.Fname.Text
	}

	p := PathResolve(f.Dir, typed)
	if typed != "" && PathIsDir(p) { // a typed folder: go there
		f.Fname.Text = ""
		f.Navigate(p, true)

		return
	}

	if f.fbSubmitSelection() {
		return
	}

	if typed == "" { // no name: a selected folder opens
		a := f.VisEntry(f.Active)
		if a != nil && a.Sel && a.Kind != FBKindFile {
			f.OpenEntry(f.Active)
		}

		return
	}

	if f.Mode == FBModeOpen && !PathExists(p) {
		f.Err = "File not found: " + typed
		rasm.Invalidate(f.List)

		return
	}

	f.fbChoose([]string{p})
}

// OpenEntry enters a folder or submits a file on double click.
func (f *Browser) OpenEntry(i int) {
	e := f.VisEntry(i)
	if e == nil || e.Kind == FBKindFile {
		f.Submit()

		return
	}

	p := f.Dir
	if e.Kind == FBKindParent {
		if parent, ok := PathParent(p); ok {
			p = parent
		}
	} else {
		p = PathJoin(f.Dir, e.Name)
	}

	f.Navigate(p, true)
}

// fbActivate is Return: a selected folder opens, else execute.
func fbActivate(f *Browser) {
	a := f.VisEntry(f.Active)
	if a != nil && a.Sel && a.Kind != FBKindFile && f.Mode != FBModeDirectory {
		f.OpenEntry(f.Active)
	} else {
		f.Submit()
	}
}

// VisibleCount returns the number of rows after filtering.
func (f *Browser) VisibleCount() int {
	return len(f.vis)
}

// EntriesFree clears the directory entries and visible rows.
func (f *Browser) EntriesFree() {
	f.all = nil
	f.vis = nil
}

// ReadDir loads entries from the current directory.
func (f *Browser) ReadDir() {
	f.EntriesFree()

	f.Err = ""

	now := time.Now()

	f.today = now
	f.yesterday = now.Add(-24 * time.Hour)

	if !fbOSPathIsRoot(f.Dir) {
		f.fbEntryAdd("..").Kind = FBKindParent
	}

	if !f.fbOSReadDir() {
		f.Err = "Cannot open directory"
	}
}

// VisEntry returns the entry at visible row i or nil if out of range.
func (f *Browser) VisEntry(i int) *FBEntry {
	if i >= 0 && i < len(f.vis) {
		return &f.all[f.vis[i]]
	}

	return nil
}

// ShowHidden reports whether the browser includes hidden entries.
func (f *Browser) ShowHidden() bool {
	return f.BHidden != nil && f.BHidden.Value != 0
}

// FilterIndex returns the selected filter index or zero without a selector.
func (f *Browser) FilterIndex() int {
	if f.FilterDD != nil {
		return int(f.FilterDD.Value)
	}

	return 0
}

// CountSelected returns the selection count and last selected row, excluding ".." and optionally folders.
func (f *Browser) CountSelected(filesOnly bool) (count, last int) {
	last = -1

	for i := range len(f.vis) {
		e := f.VisEntry(i)
		if !e.Sel || e.Kind == FBKindParent || (filesOnly && e.Kind != FBKindFile) {
			continue
		}

		count++

		last = i
	}

	return count, last
}

// SelectNone clears the selection.
func (f *Browser) SelectNone() {
	for i := range f.all {
		f.all[i].Sel = false
	}
}

// SearchSet stores the search text and refreshes the visible entries.
func (f *Browser) SearchSet(v string) {
	f.Search = v
	f.FilterSort()
}

// FilterSort rebuilds the visible rows using the current filters and sort order.
func (f *Browser) FilterSort() {
	f.fbFilterSortKeep(f.fbRowName(f.Active), f.fbRowName(f.Anchor))
}

// FiltersFree clears the browser's file filters.
func (f *Browser) FiltersFree() {
	f.Filters = nil
}

// FiltersSet replaces the browser's filters with parsed filter strings.
func (f *Browser) FiltersSet(v []string) {
	f.FiltersFree()

	f.Filters = make([]FBFilter, len(v))

	labels := make([]string, len(v))
	for i, s := range v {
		f.Filters[i] = ParseFilter(s)
		labels[i] = f.Filters[i].Label
	}

	if f.FilterDD != nil {
		f.FilterDD.SetItems(labels)

		f.FilterDD.Value = 0
	}
}

// ClickSelect selects a row, toggles it with Ctrl or extends from the anchor with Shift.
func (f *Browser) ClickSelect(i, mods int) {
	f.Confirm = ""

	e := f.VisEntry(i)

	if e == nil {
		return
	}

	multi := f.Multiple && e.Kind != FBKindParent

	switch {
	case multi && mods&rasm.Shift != 0 && f.Anchor >= 0:
		if mods&rasm.Ctrl == 0 {
			f.SelectNone()
		}

		f.fbSelectRange(i)
	case multi && mods&rasm.Ctrl != 0:
		e.Sel = !e.Sel
		f.Anchor = i
	default:
		f.SelectNone()

		e.Sel = true
		f.Anchor = i
	}

	f.Active = i
	f.fbSyncFilename()
	rasm.Invalidate(f.List)
}

// Walk moves the active row and extends the selection with Shift.
func (f *Browser) Walk(to, mods int) {
	if len(f.vis) == 0 {
		return
	}

	to = rasm.ClampI(to, 0, len(f.vis)-1)

	extend := f.Multiple && mods&rasm.Shift != 0

	if extend && f.Anchor < 0 {
		f.Anchor = max(f.Active, 0)
	}

	m := 0
	if extend {
		m = rasm.Shift
	}

	f.ClickSelect(to, m) // Shift keeps the anchor
	f.reveal(to)
}

// PlaceRemove removes the indexed place from its category.
func (f *Browser) PlaceRemove(cat FBCategory, i int) {
	if i < 0 || i >= len(f.Places[cat]) {
		return
	}

	f.Places[cat] = slices.Delete(f.Places[cat], i, i+1)
	f.placesChanged(cat)
}

// PlaceAdd appends or inserts a place in sorted order, skipping duplicate paths.
func (f *Browser) PlaceAdd(cat FBCategory, path, label string, icon icons.Icon, sorted bool) {
	p := PathSlashEnsure(path)
	if f.fbPlaceFind(cat, p) >= 0 {
		return
	}

	at := len(f.Places[cat])
	for sorted && at > 0 && core.StrcasecmpNatural(f.Places[cat][at-1].Path, p) > 0 {
		at--
	}

	f.fbPlaceInsert(cat, at, p, label, icon)
}

// ReadBookmarks loads saved places from the bookmarks file.
func (f *Browser) ReadBookmarks() error {
	f.bookmarksBad = false
	for _, cat := range [...]FBCategory{FBCatBookmarks, FBCatRecent} {
		if len(f.Places[cat]) > 0 {
			f.Places[cat] = nil
			f.placesChanged(cat)
		}
	}

	if f.BookmarksPath == "" {
		return nil
	}

	fp, err := os.Open(f.BookmarksPath)
	if err != nil {
		return nil
	}

	defer func() { _ = fp.Close() }()

	sc := bufio.NewScanner(fp)
	sc.Buffer(make([]byte, 4096), 1<<20)

	cat := -1
	label := ""

	for sc.Scan() {
		line := sc.Text()
		switch {
		case line == fbSections[FBCatBookmarks]:
			cat = int(FBCatBookmarks)
		case line == fbSections[FBCatRecent]:
			cat = int(FBCatRecent)
		case strings.HasPrefix(line, "!#!"): // the label of the next path
			label = line[3:]
		case cat >= 0 && line != "":
			if PathIsDir(line) { // paths that are gone are skipped
				f.PlaceAdd(FBCategory(cat), line, label, fbSectionIcons[cat], false)
			}

			label = ""
		}
	}

	if err := sc.Err(); err != nil {
		f.bookmarksBad = true // a save would drop the unread rest
		f.Err = "Could not read bookmarks"

		return err
	}

	return nil
}

// WriteBookmarks replaces the bookmarks file by renaming a temporary file.
func (f *Browser) WriteBookmarks() error {
	if f.BookmarksPath == "" {
		return nil
	}

	if f.bookmarksBad {
		return errors.New("bookmarks file was not fully read")
	}

	if err := os.MkdirAll(filepath.Dir(f.BookmarksPath), 0o750); err != nil {
		return err
	}

	var b strings.Builder

	for c := FBCatBookmarks; c <= FBCatRecent; c++ {
		b.WriteString(fbSections[c] + "\n")

		for _, p := range f.Places[c] {
			if strings.ContainsAny(p.Path, "\r\n") {
				continue
			}

			if p.Label != fbPlaceDefaultLabel(p.Path) && !strings.ContainsAny(p.Label, "\r\n") {
				b.WriteString("!#!" + p.Label + "\n")
			}

			b.WriteString(p.Path + "\n")
		}
	}

	fp, err := os.CreateTemp(filepath.Dir(f.BookmarksPath), filepath.Base(f.BookmarksPath)+".tmp*")
	if err != nil {
		return err
	}

	tmp := fp.Name()

	_, err = fp.WriteString(b.String())
	if err == nil {
		err = fp.Chmod(0o644)
	}

	if cerr := fp.Close(); err == nil {
		err = cerr
	}

	if err == nil {
		err = os.Rename(tmp, f.BookmarksPath)
	}

	if err != nil {
		_ = os.Remove(tmp)
	}

	return err
}

// SaveBookmarks writes the file and reports a failure on the browser.
func (f *Browser) SaveBookmarks() {
	if f.WriteBookmarks() != nil {
		f.Err = "Could not save bookmarks"
		rasm.Invalidate(f.List)
	}
}

// AddRecent moves the directory to the front and trims the list to its limit.
func (f *Browser) AddRecent(dir string) {
	if old := f.fbPlaceFind(FBCatRecent, dir); old >= 0 {
		f.PlaceRemove(FBCatRecent, old)
	}

	f.fbPlaceInsert(FBCatRecent, 0, dir, "", fbSectionIcons[FBCatRecent])

	for f.RecentLimit > 0 && len(f.Places[FBCatRecent]) > f.RecentLimit {
		f.PlaceRemove(FBCatRecent, len(f.Places[FBCatRecent])-1)
	}
}

// PlacesFree clears the browser's places.
func (f *Browser) PlacesFree() {
	for c := range f.Places {
		f.Places[c] = nil
	}
}

// PlacesRead loads system locations and saved bookmarks.
func (f *Browser) PlacesRead() {
	f.fbOSReadSystem()

	f.BookmarksPath = DefaultBookmarksPath()
	_ = f.ReadBookmarks()
}

func (f *Browser) fbPageRows() int {
	if f.List == nil {
		return 1
	}

	_, rows, _ := f.List.View(0)

	return max(1, rows-1)
}

// fbHistoryStep pops one history stack and pushes the current folder onto the other.
func (f *Browser) fbHistoryStep(from, to *[]string) {
	if len(*from) == 0 {
		return
	}

	*to = fbHistoryPush(*to, f.Dir, f.HistoryLimit)

	d := (*from)[len(*from)-1]

	(*from)[len(*from)-1] = ""
	*from = (*from)[:len(*from)-1]

	f.Navigate(d, false)
}

func (f *Browser) fbUpdateParts() {
	if f.Path != nil {
		f.Path.Text = f.Dir
		rasm.Invalidate(f.Path)
	}

	f.BPrev.SetEnabled(len(f.Back) > 0)
	f.BNext.SetEnabled(len(f.Fwd) > 0)
	f.BParent.SetEnabled(!fbOSPathIsRoot(f.Dir))

	for _, head := range f.PlaceMenus {
		for menu := head; menu != nil; menu = menu.next {
			menu.Menu.Invalidate()
		}
	}

	f.UpdateExec()
}

func (f *Browser) fbSelectByName(name string) {
	for k := range len(f.vis) {
		if f.VisEntry(k).Name == name {
			f.ClickSelect(k, 0)
			f.reveal(k)

			return
		}
	}
}

func (f *Browser) fbFieldText() string {
	if f.Fname == nil {
		return ""
	}

	return f.Fname.Text
}

// fbConfirmCancel drops an armed delete.
func (f *Browser) fbConfirmCancel() {
	if f.Confirm != "" {
		f.Confirm = ""
		rasm.Invalidate(f.List)
	}
}

func (f *Browser) fbChoose(paths []string) {
	f.Result = append([]string(nil), paths...)
	f.Finish(FBStateChosen)
}

// fbSubmitDirectory chooses the sole selected folder or defaults to the current directory.
func (f *Browser) fbSubmitDirectory() {
	p := f.Dir
	if count, last := f.CountSelected(false); count == 1 {
		p = PathJoin(f.Dir, f.VisEntry(last).Name)
	}

	f.fbChoose([]string{PathStripSlash(p)})
}

// fbSubmitSelection is several selected files ("multiple").
func (f *Browser) fbSubmitSelection() bool {
	n, _ := f.CountSelected(true)
	if f.Mode != FBModeOpen || !f.Multiple || n < 2 {
		return false
	}

	v := make([]string, 0, n)

	for i := range len(f.vis) {
		e := f.VisEntry(i)
		if e.Sel && e.Kind == FBKindFile {
			v = append(v, PathJoin(f.Dir, e.Name))
		}
	}

	f.fbChoose(v)

	return true
}

// shared: all file lists use the same icon precedence for overlapping extensions.
var gFileTypes = []struct {
	exts []string
	icon icons.Icon
}{
	{[]string{".py"}, icons.FileScript()},
	{[]string{
		".txt", ".glsl", ".osl", ".data", ".pov", ".ini", ".mcr", ".inc", ".fountain", ".toml",
		".md", ".json", ".c", ".h", ".cc", ".hh", ".cpp", ".rs", ".js", ".ts",
		".css", ".html", ".xml", ".yaml", ".yml", ".csv", ".log", ".cfg",
	}, icons.FileText()},
	{[]string{".ttf", ".pfb", ".otf", ".woff", ".woff2"}, icons.FileFont()},
	{[]string{".btx"}, icons.FileBlank()},
	{[]string{".vdb"}, icons.FileVolume()},
	{[]string{".zip", ".tar", ".gz", ".xz", ".bz2", ".7z", ".zst"}, icons.FileArchive()},
	{[]string{
		".abc", ".usd", ".usda", ".usdc", ".usdz", ".obj", ".mtl",
		".3ds", ".fbx", ".glb", ".gltf", ".svg", ".pdf", ".ply", ".stl",
	}, icons.File3d()},
	{[]string{
		".png", ".tga", ".bmp", ".jpg", ".jpeg", ".sgi", ".rgb", ".rgba", ".tif", ".tiff", ".tx",
		".jp2", ".j2c", ".hdr", ".dds", ".dpx", ".cin", ".exr", ".psd", ".pdd", ".psb", ".webp",
		".avif", ".gif",
	}, icons.FileImage()},
	{[]string{
		".avi", ".flc", ".mov", ".movie", ".mp4", ".m4v", ".m2v", ".m2t", ".m2ts", ".mts",
		".ts", ".mv", ".avs", ".wmv", ".ogv", ".ogg", ".r3d", ".dv", ".mpeg", ".mpg",
		".mpg2", ".vob", ".mkv", ".flv", ".divx", ".xvid", ".mxf", ".webm",
	}, icons.FileMovie()},
	{[]string{
		".wav", ".mp2", ".mp3", ".ac3", ".aac", ".flac", ".wma",
		".eac3", ".aif", ".aiff", ".m4a", ".mka", ".opus",
	}, icons.FileSound()},
}

func asciiIEq(a, b string) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range len(a) {
		if fbFold(a[i]) != fbFold(b[i]) {
			return false
		}
	}

	return true
}

func extIn(dot string, exts []string) bool {
	for _, ext := range exts {
		if asciiIEq(dot, ext) {
			return true
		}
	}

	return false
}

// FileIcon chooses an icon from the filename extension.
func FileIcon(name string) icons.Icon {
	dot := strings.LastIndexByte(name, '.')
	if dot < 0 {
		return icons.FileBlank()
	}

	suffix := name[dot:]
	if asciiIEq(suffix, ".blend") {
		return icons.FileBlend()
	}

	if len(suffix) >= 7 && suffix[:6] == ".blend" && suffix[6] >= '0' && suffix[6] <= '9' {
		return icons.FileBackup() // Numbered backups start with .blend1.
	}

	for _, t := range gFileTypes {
		if extIn(suffix, t.exts) {
			return t.icon
		}
	}

	return icons.FileBlank()
}

// -- entries -----------------------------------------------------------

func fbSameDay(a, b time.Time) bool {
	al, bl := a.In(time.Local), b.In(time.Local)

	return al.Year() == bl.Year() && al.YearDay() == bl.YearDay()
}

// fbFormatDatetime uses today and yesterday for recent dates.
func (f *Browser) fbFormatDatetime(t time.Time) string {
	lt := t.In(time.Local)
	hm := lt.Format("15:04")

	if fbSameDay(lt, f.today) {
		return "Today " + hm
	}

	if fbSameDay(lt, f.yesterday) {
		return "Yesterday " + hm
	}

	return lt.Format("02 Jan 2006 15:04")
}

func (f *Browser) fbEntryAdd(name string) *FBEntry {
	f.all = append(f.all, FBEntry{Name: name})

	return &f.all[len(f.all)-1]
}

func (f *Browser) fbCmpEntries(ia, ib int) int {
	a, b := &f.all[ia], &f.all[ib]
	if a.Kind != b.Kind { // "..", then folders, then files
		return cmp.Compare(b.Kind, a.Kind)
	}

	var r int

	switch {
	case f.Sort == FBSortTime && !a.Mtime.Equal(b.Mtime):
		r = b.Mtime.Compare(a.Mtime)
	case f.Sort == FBSortSize && a.Size != b.Size:
		r = cmp.Compare(b.Size, a.Size)
	default:
		r = core.StrcasecmpNatural(a.Name, b.Name)
	}

	if f.Invert {
		return -r
	}

	return r
}

// fbSortVisible keeps tied entries in their previous order.
func (f *Browser) fbSortVisible() {
	slices.SortStableFunc(f.vis, func(a, b int) int {
		return f.fbCmpEntries(a, b)
	})
}

func fbFold(c byte) int {
	if c >= 'A' && c <= 'Z' {
		return int(c) + 32
	}

	return int(c)
}

// fbSpecialMatch returns twice the class or escape length plus one for a match.
func fbSpecialMatch(p string, c int) int {
	if len(p) == 0 {
		return 2
	}

	if p[0] == '\\' {
		if len(p) > 1 {
			m := 0
			if fbFold(p[1]) == c {
				m = 1
			}

			return 4 + m
		}

		return 2
	}

	negate := len(p) > 1 && (p[1] == '!' || p[1] == '^')
	q := 1

	if negate {
		q = 2
	}

	first := q
	m := false

	for q < len(p) && (p[q] != ']' || q == first) {
		if p[q] == '\\' && q+1 < len(p) {
			q++
		}

		hi := fbRangeEnd(p, q)
		if fbFold(p[q]) <= c && c <= fbFold(p[hi]) {
			m = true
		}

		q = hi + 1
	}

	if q < len(p) && p[q] == ']' {
		rc := 0
		if m != negate {
			rc = 1
		}

		return (q+1)*2 + rc
	}

	if c == int('[') {
		return 3
	}

	return 2
}

// GlobMatch matches case-insensitive patterns with *, ?, character classes and backslash escapes.
func GlobMatch(p, s string) bool {
	plain := !strings.ContainsAny(p, "[\\")
	star, retry := -1, 0

	pi, si := 0, 0
	for si < len(s) {
		cp, cs := 0, fbFold(s[si])
		if pi < len(p) {
			cp = fbFold(p[pi])
		}

		k, special := 0, false
		if !plain && pi < len(p) && (p[pi] == '[' || p[pi] == '\\') {
			k = fbSpecialMatch(p[pi:], cs)
			special = k&1 != 0
		}

		switch {
		case pi < len(p) && p[pi] == '*':
			star = pi
			pi++

			retry = si
		case pi < len(p) && (p[pi] == '?' || cp == cs) && (plain || (p[pi] != '[' && p[pi] != '\\')):
			pi++

			si++
		case special:
			pi += k >> 1
			si++
		case star >= 0:
			pi = star + 1
			retry++

			si = retry
		default:
			return false
		}
	}

	for pi < len(p) && p[pi] == '*' {
		pi++
	}

	return pi == len(p)
}

func (f *Browser) fbMatchesFilter(e *FBEntry) bool {
	fi := f.FilterIndex()
	if e.Kind != FBKindFile || len(f.Filters) == 0 || fi < 0 || fi >= len(f.Filters) {
		return true
	}

	flt := &f.Filters[fi]

	matched := len(flt.Pats) == 0
	for i := 0; i < len(flt.Pats) && !matched; i++ {
		matched = GlobMatch(flt.Pats[i], e.Name)
	}

	return matched
}

// fbEntryVisible applies the active filters and an optional wildcard search.
func (f *Browser) fbEntryVisible(e *FBEntry, pat string) bool {
	return e.Kind == FBKindParent ||
		((!e.Hidden || f.ShowHidden()) &&
			(f.Mode != FBModeDirectory || e.Kind == FBKindDir) &&
			(pat == "" || GlobMatch(pat, e.Name)) && f.fbMatchesFilter(e))
}

// SearchPattern surrounds the search text with wildcards.
func SearchPattern(search string) string {
	return "*" + search + "*"
}

// fbRowName is the name of the entry at visible row i, "" without one.
func (f *Browser) fbRowName(i int) string {
	if i < 0 || i >= len(f.vis) || f.vis[i] >= len(f.all) {
		return ""
	}

	return f.all[f.vis[i]].Name
}

// fbRowOf is the visible row of the named entry, -1 when it is not shown.
func (f *Browser) fbRowOf(name string) int {
	for k := range len(f.vis) {
		if name != "" && f.VisEntry(k).Name == name {
			return k
		}
	}

	return -1
}

// fbFilterSortKeep tracks the active row and anchor by name, clearing missing entries.
func (f *Browser) fbFilterSortKeep(active, anchor string) {
	pat := ""
	if f.Search != "" {
		pat = SearchPattern(f.Search)
	}

	f.vis = make([]int, 0, len(f.all))

	for i := range f.all {
		shown := f.fbEntryVisible(&f.all[i], pat)

		f.all[i].Sel = f.all[i].Sel && shown

		if shown {
			f.vis = append(f.vis, i)
		}
	}

	f.fbSortVisible()

	f.Active = f.fbRowOf(active)
	f.Anchor = f.fbRowOf(anchor)
	rasm.Invalidate(f.List)
}

// ParseFilter splits "Label\tpattern pattern ..." and prefixes dot extensions with a wildcard.
func ParseFilter(s string) FBFilter {
	label, rest := s, s
	if before, after, ok := strings.Cut(s, "\t"); ok {
		label = before
		rest = after
	}

	flt := FBFilter{Label: label}

	for rest != "" {
		rest = strings.TrimLeft(rest, " ;,")

		n := strings.IndexAny(rest, " ;,")

		if n < 0 {
			n = len(rest)
		}

		if n > 0 {
			pat := rest[:n]
			if pat[0] == '.' {
				pat = "*" + pat
			}

			flt.Pats = append(flt.Pats, pat)
		}

		rest = rest[n:]
	}

	return flt
}

// fbSyncFilename updates the name field from the last selected file.
func (f *Browser) fbSyncFilename() {
	e := f.VisEntry(f.Active)
	selectedFile := e != nil && e.Sel && e.Kind == FBKindFile

	if f.Fname != nil && selectedFile && f.Mode != FBModeDirectory {
		f.Fname.Text = e.Name
		rasm.Invalidate(f.Fname)
	}

	f.UpdateExec()
}

func (f *Browser) fbRenameBegin(i int) {
	e := f.VisEntry(i)
	if e == nil || e.Kind == FBKindParent || f.List == nil {
		return
	}

	f.List.BeginRename(i, e.Name)
}

func fbRangeEnd(p string, q int) int {
	hi := q
	if q+1 < len(p) && p[q+1] == '-' && q+2 < len(p) && p[q+2] != ']' {
		hi = q + 2
		if p[hi] == '\\' && hi+1 < len(p) {
			hi++
		}
	}

	return hi
}

func (f *Browser) fbSelectRange(i int) {
	for k := min(f.Anchor, i); k <= max(f.Anchor, i); k++ {
		v := f.VisEntry(k)
		if v == nil {
			continue
		}

		v.Sel = v.Sel || v.Kind != FBKindParent
	}
}

// entryDetails caches the icon and detail columns on first draw.
func (f *Browser) entryDetails(e *FBEntry) {
	kindIcons := [...]icons.Icon{{}, icons.FileFolder(), icons.FileParent()}

	if e.HasDetails {
		return
	}

	var icon icons.Icon

	switch {
	case e.Kind == FBKindFile:
		icon = FileIcon(e.Name)
	case e.Kind == FBKindDir && e.Link:
		icon = icons.FolderRedirect()
	default:
		icon = kindIcons[e.Kind]
	}

	e.Icon = icon
	if e.Kind != FBKindParent {
		e.Date = f.fbFormatDatetime(e.Mtime)
	}

	if e.Kind == FBKindFile {
		e.SizeStr = core.StrFormatByteUnit(e.Size, true)
	}

	e.HasDetails = true
}

func fbOSSep() byte {
	return os.PathSeparator
}

func fbOSIsSep(c byte) bool {
	return os.IsPathSeparator(c)
}

// fbOSRootLen returns the drive prefix length, zero on POSIX.
func fbOSRootLen(p string) int {
	return len(filepath.VolumeName(p))
}

func fbOSPathIsAbsolute(p string) bool {
	return filepath.IsAbs(p)
}

func fbOSPathIsRoot(p string) bool {
	v := fbOSRootLen(p)

	return len(p) == v+1 && fbOSIsSep(p[v])
}

func fbOSGetcwd() (string, bool) {
	dir, err := os.Getwd()

	return dir, err == nil
}

// fbOSMkdir creates one directory level with mode 0777 before applying the umask.
func fbOSMkdir(p string) bool {
	return os.Mkdir(p, 0o750) == nil
}

// OSBookmarksPath locates bookmarks.txt under the user's configuration directory.
func OSBookmarksPath() string {
	if xch := os.Getenv("XDG_CONFIG_HOME"); xch != "" {
		return PathJoin(PathJoin(xch, "rasm"), "bookmarks.txt")
	}

	if home := os.Getenv("HOME"); home != "" {
		return home + "/.config/rasm/bookmarks.txt"
	}

	return ""
}

// PathSlashEnsure adds a trailing path separator if needed.
func PathSlashEnsure(p string) string {
	if p == "" || !fbOSIsSep(p[len(p)-1]) {
		return p + string(fbOSSep())
	}

	return p
}

// PathStripSlash removes trailing separators while preserving roots.
func PathStripSlash(p string) string {
	for len(p) > 1 && fbOSIsSep(p[len(p)-1]) && !fbOSPathIsRoot(p) {
		p = p[:len(p)-1]
	}

	return p
}

// PathParent returns the parent directory and reports whether one exists.
func PathParent(p string) (string, bool) {
	if fbOSPathIsRoot(p) {
		return p, false
	}

	i := len(p)
	for i > 0 && fbOSIsSep(p[i-1]) {
		i--
	}

	for i > 0 && !fbOSIsSep(p[i-1]) {
		i--
	}

	if i == 0 {
		return p, false
	}

	return p[:i], true
}

// PathJoin joins a directory and filename with a path separator.
func PathJoin(dir, file string) string {
	if len(dir) > 0 && !fbOSIsSep(dir[len(dir)-1]) {
		return dir + string(fbOSSep()) + file
	}

	return dir + file
}

// PathIsDir reports whether the path names a directory.
func PathIsDir(p string) bool {
	st, err := os.Stat(p)

	return err == nil && st.IsDir()
}

// PathExists reports whether the path resolves to an existing entry.
func PathExists(p string) bool {
	_, err := os.Stat(p)

	return err == nil
}

// PathBasename returns the last component, ignoring trailing separators.
func PathBasename(p string) string {
	n := len(p)
	for n > 1 && fbOSIsSep(p[n-1]) {
		n--
	}

	s := n
	for s > 0 && !fbOSIsSep(p[s-1]) {
		s--
	}

	return p[s:n]
}

// fbPathAbsolute expands the home directory and resolves relative paths.
func fbPathAbsolute(p string) string {
	if len(p) > 0 && p[0] == '~' && (len(p) == 1 || fbOSIsSep(p[1])) {
		if home := os.Getenv("HOME"); home != "" {
			p = home + p[1:]
		}
	}

	if !fbOSPathIsAbsolute(p) {
		if cwd, ok := fbOSGetcwd(); ok {
			p = PathJoin(cwd, p)
		}
	}

	return p
}

// PathCollapse simplifies separators, dot and parent components while preserving the root.
func PathCollapse(p string) string {
	root := fbOSRootLen(p)
	out := p[:root]

	i := root
	for i < len(p) {
		for i < len(p) && fbOSIsSep(p[i]) {
			i++
		}

		j := i
		for j < len(p) && !fbOSIsSep(p[j]) {
			j++
		}

		n := j - i
		if n == 2 && p[i] == '.' && p[i+1] == '.' {
			for len(out) > root && !fbOSIsSep(out[len(out)-1]) {
				out = out[:len(out)-1]
			}

			if len(out) > root+1 {
				out = out[:len(out)-1]
			} else {
				out = out[:root]
			}
		} else if n > 0 && (n != 1 || p[i] != '.') {
			out += string(fbOSSep()) + p[i:j]
		}

		i = j
	}

	if len(out) == root {
		out += string(fbOSSep())
	}

	return out
}

// PathNormalize returns a simplified absolute path.
func PathNormalize(p string) string {
	return PathCollapse(fbPathAbsolute(p))
}

// PathResolve resolves a typed name or path relative to dir.
func PathResolve(dir, typed string) string {
	out := typed
	if !fbOSPathIsAbsolute(typed) && (len(typed) == 0 || typed[0] != '~') {
		out = PathJoin(dir, typed)
	}

	return PathNormalize(out)
}

// fbOSReadDir reads entries synchronously, following links for metadata but retaining link identity.
func (f *Browser) fbOSReadDir() bool {
	d, err := os.Open(f.Dir)
	if err != nil {
		return false
	}

	defer func() { _ = d.Close() }()

	names, err := d.Readdirnames(-1)
	if err != nil && !errors.Is(err, io.EOF) {
		f.Err = "Error reading directory" // the listing keeps what was read
	}

	for _, name := range names {
		if name == "." || name == ".." {
			continue
		}

		full := PathJoin(f.Dir, name)
		lst, lstErr := os.Lstat(full)
		lok := lstErr == nil
		st, ok := lst, lok

		if lok && lst.Mode()&os.ModeSymlink != 0 {
			var stErr error

			st, stErr = os.Stat(full)
			ok = stErr == nil
		}

		use := st
		if !ok {
			use = lst
		}

		e := f.fbEntryAdd(name)

		e.Hidden = name[0] == '.'
		e.Link = lok && lst.Mode()&os.ModeSymlink != 0

		if ok && st.IsDir() {
			e.Kind = FBKindDir
		} else {
			e.Kind = FBKindFile
		}

		e.Mtime = time.Unix(0, 0) // Missing entries use the Unix epoch.
		if ok || lok {
			e.Size = use.Size()
			// Store modification times in whole seconds.
			e.Mtime = time.Unix(use.ModTime().Unix(), 0)
		}
	}

	return true
}

// fbUserDir is one of the six user folders, by its name in $HOME.
type fbUserDir struct {
	xdgKey, name string
	icon         icons.Icon
}

func fbUserDirsForOS() []fbUserDir {
	dirs := []fbUserDir{
		{"XDG_DESKTOP_DIR", "Desktop", icons.Desktop()},
		{"XDG_DOCUMENTS_DIR", "Documents", icons.Documents()},
		{"XDG_DOWNLOAD_DIR", "Downloads", icons.Import()},
		{"XDG_VIDEOS_DIR", "Videos", icons.FileMovie()},
		{"XDG_PICTURES_DIR", "Pictures", icons.FileImage()},
		{"XDG_MUSIC_DIR", "Music", icons.FileSound()},
	}
	if runtime.GOOS == "darwin" {
		dirs[3] = fbUserDir{"", "Movies", icons.FileMovie()}
	}

	return dirs
}

// XdgUserDirs reads user-dirs.dirs and expands $HOME/ in directory values.
func XdgUserDirs(home string) map[string]string {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		dir = home + "/.config"
	}

	fp, err := os.DirFS(dir).Open("user-dirs.dirs")
	if err != nil {
		return nil
	}

	defer func() { _ = fp.Close() }()

	dirs := map[string]string{}

	sc := bufio.NewScanner(fp)
	for sc.Scan() {
		key, v, ok := strings.Cut(sc.Text(), "=")
		if !ok || len(v) < 2 || v[0] != '"' || v[len(v)-1] != '"' {
			continue
		}

		v = v[1 : len(v)-1]
		if strings.HasPrefix(v, "$HOME/") {
			v = home + "/" + v[6:]
		}

		if _, dup := dirs[key]; !dup {
			dirs[key] = v
		}
	}

	return dirs
}

func (f *Browser) readUserDirs(home string) {
	xdg := XdgUserDirs(home)
	f.PlaceAdd(FBCatSystem, home, "Home", icons.Home(), false)

	for _, d := range fbUserDirsForOS() {
		p, ok := xdg[d.xdgKey]
		if !ok || d.xdgKey == "" {
			p = PathJoin(home, d.name)
		}

		if PathIsDir(p) {
			f.PlaceAdd(FBCatSystem, p, d.name, d.icon, false)
		}
	}
}

// dirPrefix matches prefixes ending at a directory boundary.
func dirPrefix(a, b string) bool {
	return strings.HasPrefix(a, b) && (len(a) == len(b) || a[len(b)] == '/')
}

func mountOctal(s string) bool {
	for i := range 3 {
		if s[i] < '0' || s[i] > '7' {
			return false
		}
	}

	return true
}

// MountUnescape decodes the octal escapes /proc/mounts uses.
func MountUnescape(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}

	var b strings.Builder

	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) && mountOctal(s[i+1:i+4]) {
			b.WriteByte((s[i+1]-'0')<<6 | (s[i+2]-'0')<<3 | (s[i+3] - '0'))

			i += 3

			continue
		}

		b.WriteByte(s[i])
	}

	return b.String()
}

// readVolumes lists device mounts excluding boot, EFI and snap loops, or /Volumes on macOS and / on other BSDs.
func (f *Browser) readVolumes() bool {
	found := false

	switch runtime.GOOS {
	case "linux":
		data, err := os.ReadFile("/proc/mounts")
		if err != nil {
			return false
		}

		for line := range strings.SplitSeq(string(data), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}

			fsname, dir := fields[0], MountUnescape(fields[1])
			if dirPrefix(dir, "/boot") || dirPrefix(dir, "/efi") ||
				!dirPrefix(fsname, "/dev") || strings.HasPrefix(fsname, "/dev/loop") {
				continue
			}

			f.PlaceAdd(FBCatVolumes, dir, "", icons.DiskDrive(), true)

			found = true
		}
	case "darwin":
		d, err := os.Open("/Volumes")
		if err == nil {
			defer func() { _ = d.Close() }()

			names, _ := d.Readdirnames(-1)
			for _, name := range names {
				if name == "" || name[0] == '.' {
					continue
				}

				f.PlaceAdd(FBCatVolumes, PathJoin("/Volumes", name), name, icons.DiskDrive(), true)

				found = true
			}
		}
	}

	return found
}

func (f *Browser) fbOSReadSystem() {
	if home := os.Getenv("HOME"); home != "" {
		f.readUserDirs(home)
	}

	if !f.readVolumes() {
		f.PlaceAdd(FBCatVolumes, "/", "", icons.DiskDrive(), true)
	}
}

func (f *Browser) fbPlaceFind(cat FBCategory, path string) int {
	return slices.IndexFunc(f.Places[cat], func(p FBPlace) bool { return p.Path == path })
}

func fbPlaceDefaultLabel(path string) string {
	if fbOSPathIsRoot(path) {
		return path
	}

	return PathBasename(path)
}

func (f *Browser) placesChanged(cat FBCategory) {
	for menu := f.PlaceMenus[cat]; menu != nil; menu = menu.next {
		menu.refresh()
	}
}

func (f *Browser) fbPlaceInsert(cat FBCategory, at int, path, label string, icon icons.Icon) {
	pl := FBPlace{Path: path, Icon: icon, Label: label}
	if label == "" {
		pl.Label = fbPlaceDefaultLabel(path)
	}

	f.Places[cat] = slices.Insert(f.Places[cat], at, pl)
	f.placesChanged(cat)
}

// shared: saved and newly added places use the same section labels and icons.
var (
	fbSections     = [FBCatNum]string{"", "", "[Bookmarks]", "[Recent]"}
	fbSectionIcons = [FBCatNum]icons.Icon{{}, {}, icons.Bookmarks(), icons.FileFolder()}
)

// DefaultBookmarksPath uses $RASM_BOOKMARKS or the user's configuration directory.
func DefaultBookmarksPath() string {
	if env := os.Getenv("RASM_BOOKMARKS"); env != "" {
		return env
	}

	return OSBookmarksPath()
}

func (f *Browser) fbBookmarkDir() {
	f.PlaceAdd(FBCatBookmarks, f.Dir, "", fbSectionIcons[FBCatBookmarks], false)
	f.SaveBookmarks()
}

// PlaceMenu links a places view to the other views of its category.
type PlaceMenu struct {
	Menu     *rasm.Base
	browser  *Browser
	category FBCategory
	next     *PlaceMenu
}

// BindPlaces sets the browser category displayed by the menu.
func (m *PlaceMenu) BindPlaces(f *Browser, category FBCategory) {
	if f == nil || category < 0 || category >= FBCatNum {
		return
	}

	if f == m.browser && category == m.category {
		return
	}

	m.Destroy()

	head := &f.PlaceMenus[category]

	m.browser, m.category, m.next = f, category, *head
	*head = m
	m.refresh()
}

// Destroy stops updates from the bound places category.
func (m *PlaceMenu) Destroy() {
	if m.browser == nil {
		return
	}

	for p := &m.browser.PlaceMenus[m.category]; *p != nil; p = &(*p).next {
		if *p == m {
			*p = m.next
			m.next = nil
			m.browser = nil

			return
		}
	}
}

// InitBookmarks initializes an independent bookmarks menu.
func (m *PlaceMenu) InitBookmarks(menu *rasm.Base) {
	m.Destroy()

	m.Menu = menu

	f := &Browser{Active: -1, Anchor: -1}

	f.PlaceMenus[FBCatBookmarks] = m
	m.browser, m.category = f, FBCatBookmarks
}

// Places returns the directory state and category displayed by this menu.
func (m *PlaceMenu) Places() (*Browser, FBCategory) {
	return m.browser, m.category
}

func (f *Browser) reveal(i int) {
	if f.List != nil {
		f.List.Reveal(i)
	}
}

func (m *PlaceMenu) refresh() {
	if m.Menu.Ctx() == nil {
		m.Menu.Stale()

		return
	}

	m.Menu.Relayout()
	m.Menu.Invalidate()
}
