// SPDX-License-Identifier: GPL-3.0-or-later

// Package filelist displays a sortable directory listing with inline renaming.
package filelist

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/filemodel"
)

type binding = filemodel.Link

// Filelist displays the filtered entries of its owning browser.
type Filelist struct {
	kit.Base
	kit.HoverIndex
	kit.Editing

	kit.VerticalScroll
	binding
	DragMode  int
	dragOrig  int
	RenameRow int
}

// New creates an independent file list with no selection.
func New() *Filelist {
	w := &Filelist{RenameRow: -1}
	kit.InitBase(w, &w.HoverIndex, &w.VerticalScroll)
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
	kit.BeginEdit(w, name, true)
	w.Reveal(i)
}

const fbWheelRows = 2

// -- list layout (ED_fileselect_init_layout) ---------------------------

const (
	fbColName = 0
	fbColDate = 1
	fbColSize = 2
	fbColNum  = 3
)

var fbColumns = [fbColNum]struct {
	name  string
	sort  filemodel.FBSort
	align int
}{
	{"Name", filemodel.FBSortAlpha, kit.AlignLeft},
	{"Date Modified", filemodel.FBSortTime, kit.AlignLeft},
	{"Size", filemodel.FBSortSize, kit.AlignRight},
}

type fbLayout struct {
	borderX, borderY, padTop, tileW, tileH, headerH, itemH, prvW, colPad int
	colW                                                                 [fbColNum]int
}

func fbListLayout(rd *kit.Renderer, n *Filelist) fbLayout {
	var l fbLayout
	u := rd.Unit()
	l.borderX = int(0.4 * float32(u))
	l.borderY = int(0.05 * float32(u))
	l.padTop = 2 * l.borderY

	l.tileH = kit.IRound(kit.Ceil(rd.FontSize()*1.25) * 1.4) // fontstyle_height_max * 1.4
	l.tileW = n.W - 2*l.borderX
	l.headerH = int(float32(l.tileH)*1.2) + 2*l.borderY
	l.itemH = l.tileH + 2*l.borderY

	l.prvW = int(float32(u) * 0.8)   // ICON_DEFAULT_WIDTH_SCALE
	l.colPad = int(0.5 * float32(u)) // ATTRIBUTE_COLUMN_PADDING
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
	return filemodel.Of(n).Nvis*l.itemH + 2*l.padTop
}

func fbViewH(n *Filelist, l *fbLayout) int {
	return max(0, n.H-l.headerH)
}

func fbMaxScroll(n *Filelist, l *fbLayout) int {
	return max(0, fbContentH(n, l)-fbViewH(n, l))
}

func fbViewRect(n *Filelist, l *fbLayout) kit.Rect {
	return kit.R(n.X, n.Y+l.headerH, n.W, fbViewH(n, l))
}

// fbTileRect is tile_draw_rect_get (screen space, y down).
func fbTileRect(n *Filelist, l *fbLayout, i int) kit.Rect {
	y := n.Y + l.headerH + l.padTop + l.borderY + i*l.itemH - n.Scroll

	return kit.R(n.X+l.borderX, y, l.tileW, l.tileH)
}

// RowRect returns the tile bounds for visible entry i in window coordinates.
func (n *Filelist) RowRect(i int) kit.Rect {
	l := fbListLayout(kit.RendererOf(n), n)

	return fbTileRect(n, &l, i)
}

func fbRowAt(n *Filelist, l *fbLayout, y int) int {
	rel := y - (n.Y + l.headerH + l.padTop) + n.Scroll
	i := -1
	if y >= n.Y+l.headerH && rel >= 0 {
		i = rel / l.itemH
	}
	if i < filemodel.Of(n).Nvis {
		return i
	}

	return -1
}

func fbHasScroller(n *Filelist, l *fbLayout) bool {
	return fbContentH(n, l) > fbViewH(n, l)
}

func fbScrollerRects(n *Filelist, l *fbLayout) (track, thumb kit.Rect) {
	wide := filemodel.Of(n).ScrollerHot || n.DragMode == 1
	area := fbViewRect(n, l)
	alpha := 0
	if wide {
		alpha = 255
	}

	return kit.ScrollerRects(area, n.Scroll, fbContentH(n, l), alpha)
}

// -- drawing -----------------------------------------------------------

// fbDrawName is file_draw_string with text_clip_middle_ex.
func fbDrawName(rd *kit.Renderer, rect kit.Rect, s string, col [4]uint8) {
	const ell = "…" // BLI_STR_UTF8_HORIZONTAL_ELLIPSIS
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
	rd.TextInPad(rect, buf, col, kit.AlignLeft, false, 0)
}

// fbDrawTileBackground is draw_tile_background.
func fbDrawTileBackground(rd *kit.Renderer, r kit.Rect, selected, highlighted bool) {
	w := rd.Theme.ListItem
	bg, outline := w.Inner, w.Outline
	if selected {
		bg, outline = w.InnerSel, w.OutlineSel
	}
	bgF, outlineF := kit.RGBA(bg), kit.RGBA(outline)
	if highlighted { // hover: at least 10%
		bgF[3] = min(bgF[3]+0.1, 1.0)
	}
	rad := w.Roundness * float32(rd.Unit())
	if outlineF[3] > 0 {
		rd.RoundBox(float32(r.Xmin), float32(r.Ymin), float32(r.W()), float32(r.H()), rad, kit.CnrAll, outlineF)
	}
	if bgF[3] > 0 {
		in := 0
		if outlineF[3] > 0 {
			in = 1
		}
		rd.RoundBox(float32(r.Xmin+in), float32(r.Ymin+in), float32(r.W()-2*in), float32(r.H()-2*in),
			max(0, rad-float32(in)), kit.CnrAll, bgF)
	}
}

// fbDrawBackground is draw_background: alternating rows.
func fbDrawBackground(rd *kit.Renderer, n *Filelist, l *fbLayout, first, rows int) {
	alt := kit.ColorOver(rd.Theme.FileRowAlternate, rd.Theme.FileBack)
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Theme.FileBack)

	for i := first | 1; i < first+rows; i += 2 {
		rd.Fill(float32(n.X), float32(fbTileRect(n, l, i).Ymin-l.borderY), float32(n.W),
			float32(l.itemH), alt)
	}
}

func fbDrawRow(rd *kit.Renderer, n *Filelist, l *fbLayout, i int) {
	f := filemodel.Of(n)
	e := filemodel.VisEntry(f, i)
	t := fbTileRect(n, l, i)
	filemodel.EntryDetails(f, e)
	editing := n.Edit != nil && i == n.RenameRow
	padx := int(0.1 * float32(rd.Unit()))
	if !editing {
		fbDrawTileBackground(rd, t, e.Sel, n.Hovered() && i == n.Hot)
	}
	// file preview thumbnails are deferred with the image cache; the C list draws icons.
	alpha := float32(1)
	if e.Hidden {
		alpha = 0.5 // file_add_icon_but: hidden files at half alpha
	}
	rd.Icon(e.Icon, float32(t.Xmin+padx)+float32(l.prvW)*0.5,
		float32(t.Ymin)+float32(t.H())*0.5, nil, alpha, 0)
	tr := t // text_draw_rect_get
	tr.Xmin += l.prvW + 2*padx + 1
	tr.Xmax = t.Xmin + l.colW[fbColName] - l.borderX
	if editing {
		rd.TeDraw(n.Edit, &tr, rd.Theme.Textfield.Text)
	} else {
		col := rd.Theme.ListItem.Text
		if e.Sel {
			col = rd.Theme.ListItem.TextSel
		}
		fbDrawName(rd, tr, e.Name, col)
	}
	// draw_details_columns
	var details [fbColNum]string
	var shown [fbColNum]bool
	if e.Kind != filemodel.FBKindParent {
		details[fbColDate], shown[fbColDate] = e.Date, true
	}
	if e.Kind == filemodel.FBKindFile {
		details[fbColSize], shown[fbColSize] = e.SizeStr, true
	}

	for c := fbColDate; c < fbColNum; c++ {
		cr := kit.R(fbColumnX(n, l, c)+l.colPad, t.Ymin, l.colW[c]-2*l.colPad, t.H())
		if shown[c] {
			rd.TextInPad(cr, details[c], rd.Theme.FileText, fbColumns[c].align, false, 0)
		}
	}
}

// fbDrawHint is draw_hint: "No items" / filter / error, in the first free tile.
func fbDrawHint(rd *kit.Renderer, n *Filelist, l *fbLayout) {
	f := filemodel.Of(n)
	if msg := filemodel.ConfirmText(f); msg != "" {
		h := l.tileH
		rd.Fill(float32(n.X), float32(n.Y+n.H-h), float32(n.W), float32(h), kit.ColorShade(rd.Theme.FileBack, 11))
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

// fbDrawColumnHeader is draw_fixed_header_background + the column header,
// drawn last.
func fbDrawColumnHeader(rd *kit.Renderer, n *Filelist, l *fbLayout) {
	f := filemodel.Of(n)
	back := kit.ColorShade(rd.Theme.FileBack, 11)
	div := kit.ColorShade(rd.Theme.FileBack, -10)
	divc, tc := kit.RGBA(div), kit.RGBA(rd.Theme.FileText)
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
		hr := kit.R(sx+l.colPad, n.Y+l.borderY, l.colW[c]-2*l.colPad, l.headerH-l.borderY)
		rd.TextInPad(hr, fbColumns[c].name, rd.Theme.FileText, kit.AlignLeft, false, 0)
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
func (w *Filelist) Draw(rd *kit.Renderer) {
	l := fbListLayout(rd, w)
	w.Scroll = kit.ClampI(w.Scroll, 0, fbMaxScroll(w, &l))
	first := max(0, (w.Scroll-l.padTop)/l.itemH)
	rows := fbViewH(w, &l)/l.itemH + 2
	v := fbViewRect(w, &l)
	rd.ClipPush(v.Xmin, v.Ymin, v.W(), v.H()) // the header draws its own back
	fbDrawBackground(rd, w, &l, first, rows)

	for i := first; i < filemodel.Of(w).Nvis && i < first+rows; i++ {
		fbDrawRow(rd, w, &l, i)
	}
	fbDrawHint(rd, w, &l)
	rd.ClipPop()
	fbDrawColumnHeader(rd, w, &l)
	if fbHasScroller(w, &l) {
		track, thumb := fbScrollerRects(w, &l)
		alpha := 0
		if filemodel.Of(w).ScrollerHot || w.DragMode == 1 {
			alpha = 255
		}
		rd.ScrollerDraw(track, thumb, alpha, w.DragMode == 1)
	}
}

// -- selection (file_select, file_walk_select) -------------------------

// Reveal scrolls just enough to bring row i into view.
func (n *Filelist) Reveal(i int) {
	l := fbListLayout(kit.RendererOf(n), n)
	y := l.padTop + i*l.itemH
	vh := fbViewH(n, &l)
	if y < n.Scroll {
		n.Scroll = y
	} else if y+l.itemH > n.Scroll+vh {
		n.Scroll = y + l.itemH - vh
	}
	n.Scroll = kit.ClampI(n.Scroll, 0, fbMaxScroll(n, &l))
	kit.Invalidate(n)
}

// -- list input --------------------------------------------------------

// fbEndRename is end_rename: file_params_rename_end.
func fbEndRename(n *Filelist) {
	ctx := n.Ctx()
	if n.Edit != nil && ctx != nil && ctx.Focus == &n.Base {
		ctx.FocusNode(nil)
	}
}

// fbPressHeader is file_column_sort_ui_context.
func fbPressHeader(n *Filelist, l *fbLayout, e *kit.InputEvent) int {
	f := filemodel.Of(n)
	c := fbColumnAt(n, l, e.X)
	if c >= 0 {
		f.Invert = f.Sort == fbColumns[c].sort && !f.Invert
		f.Sort = fbColumns[c].sort
		filemodel.FilterSort(f)
	}

	return 1
}

// Press ends renaming and handles selection, sorting or scrollbar input.
func (w *Filelist) Press(e *kit.InputEvent) int {
	f := filemodel.Of(w)
	l := fbListLayout(kit.RendererOf(w), w)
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
	kit.Invalidate(w)

	return 1
}

// Dbl opens an entry or repeats a header press.
func (w *Filelist) Dbl(e *kit.InputEvent) int {
	f := filemodel.Of(w)
	l := fbListLayout(kit.RendererOf(w), w)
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
func (w *Filelist) Drag(e *kit.InputEvent) int {
	l := fbListLayout(kit.RendererOf(w), w)
	vh := max(1, fbViewH(w, &l))
	if w.DragMode != 1 {
		return 0
	}
	w.Scroll = kit.ClampI(int(float64(w.dragOrig)+float64(e.Dy)*float64(fbContentH(w, &l))/float64(vh)), 0,
		fbMaxScroll(w, &l))
	kit.Invalidate(w)

	return 1
}

// Release ends scrollbar dragging and requests a redraw.
func (w *Filelist) Release(e *kit.InputEvent) int {
	w.DragMode = 0
	kit.Invalidate(w)

	return 1
}

// fbScrollerEdge is the left edge of the strip the scroller can cover.
func fbScrollerEdge(n *Filelist) int {
	rd := kit.RendererOf(n)

	return n.X + n.W - int(0.45*float32(rd.Unit())+2*rd.Px()) - int(0.3*float32(rd.Unit()))
}

func fbDirtyRow(n *Filelist, l *fbLayout, i int) {
	ctx := n.Ctx()
	v := fbViewRect(n, l)
	y := fbTileRect(n, l, i).Ymin - l.borderY
	if ctx != nil && i >= 0 {
		ctx.DirtyRect(kit.Rect{Xmin: n.X, Ymin: max(y, v.Ymin), Xmax: n.X + n.W, Ymax: min(y+l.itemH, v.Ymax)})
	}
}

func fbDirtyScroller(n *Filelist, l *fbLayout) {
	ctx := n.Ctx()
	v := fbViewRect(n, l)
	if ctx != nil {
		ctx.DirtyRect(kit.Rect{Xmin: fbScrollerEdge(n), Ymin: v.Ymin, Xmax: v.Xmax, Ymax: v.Ymax})
	}
}

// fbSetHover is set_hover: only the rows and scroller that change redraw.
func fbSetHover(n *Filelist, l *fbLayout, hot int, onScroller bool) {
	f := filemodel.Of(n)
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

func fbListMove(n *Filelist, e *kit.InputEvent) int {
	l := fbListLayout(kit.RendererOf(n), n)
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
	l := fbListLayout(kit.RendererOf(w), w)
	fbSetHover(w, &l, -1, false)

	return 0
}

// Wheel scrolls two rows per step and returns zero at a blocked edge.
func (w *Filelist) Wheel(e *kit.InputEvent) int {
	l := fbListLayout(kit.RendererOf(w), w)
	ns := kit.ClampI(w.Scroll-e.Delta*l.itemH*fbWheelRows, 0, fbMaxScroll(w, &l))
	if ns == w.Scroll {
		return 0
	}
	w.Scroll = ns
	kit.Invalidate(w) // first, so the hover rows below merge into it
	fbListMove(w, e)

	return 1
}

// Key is list_key: keys go to the rename field while editing.
func (w *Filelist) Key(e *kit.InputEvent) int {
	if w.Edit != nil {
		return kit.EditKey(w, e)
	}

	f := filemodel.Of(w)
	if f.Self == nil {
		return 0
	}

	return filemodel.Keymap(f, e)
}

// FinishEdit applies a confirmed nonempty rename and clears the edit row.
func (w *Filelist) FinishEdit(confirm bool) {
	f := filemodel.Of(w)
	i := w.RenameRow
	w.RenameRow = -1
	if confirm && w.Edit != nil && w.Edit.Text != "" {
		filemodel.Rename(f, i, w.Edit.Text)
	}
	kit.Invalidate(w)
}

// CursorAt requests a text cursor only during renaming.
func (w *Filelist) CursorAt(x, y int) int {
	if w.Edit != nil {
		return kit.CursorText
	}

	return kit.CursorDefault
}

// Measure returns the pixel size of a 16 by 8 UI unit listing.
func (w *Filelist) Measure(rd *kit.Renderer) (int, int) {
	return 16 * rd.Unit(), 8 * rd.Unit()
}

// View is the Tk-style yview in rows.
func (w *Filelist) View(axis int) (first, visible, total int) {
	l := fbListLayout(kit.RendererOf(w), w)
	if axis == 0 {
		return w.Scroll / max(1, l.itemH), fbViewH(w, &l) / max(1, l.itemH),
			filemodel.Of(w).Nvis
	}

	return 0, 1, 1
}

// SetView scrolls axis zero to a row, clamped to the listing bounds.
func (w *Filelist) SetView(axis, first int) {
	l := fbListLayout(kit.RendererOf(w), w)
	if axis == 0 {
		w.Scroll = kit.ClampI(first*l.itemH, 0, fbMaxScroll(w, &l))
		kit.Invalidate(w)
	}
}

// PointerMove tracks row and scrollbar hover.
func (w *Filelist) PointerMove(e *kit.InputEvent) int {
	return fbListMove(w, e)
}

// WidgetInfo identifies the interactive directory listing.
func (w *Filelist) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "filelist", Flags: kit.ClsInteractive}
}

func (w *Filelist) pressScroller(l *fbLayout, e *kit.InputEvent) int {
	f := filemodel.Of(w)
	f.ScrollerHot = true
	track, thumb := fbScrollerRects(w, l)
	vh := max(1, fbViewH(w, l))
	if e.Y < thumb.Ymin || e.Y >= thumb.Ymax {
		t := float32(e.Y-track.Ymin) / float32(vh) * float32(fbContentH(w, l))
		w.Scroll = kit.ClampI(int(t-float32(vh)*0.5), 0, fbMaxScroll(w, l))
	}
	w.DragMode = 1
	w.dragOrig = w.Scroll
	kit.Invalidate(w)

	return 1
}
