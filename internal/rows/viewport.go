// SPDX-License-Identifier: GPL-3.0-or-later

// Package rows shares scrolling and row interaction among collection widgets.
package rows

import (
	"image"
	"image/color"
	"math"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
)

// Viewport lays out, scrolls and selects rows supplied by the owning widget.
type Viewport struct {
	base        *rasm.Base
	labels      rasm.ChildList
	model       rowModel
	editable    *Editable
	Rows        int
	Hot         int
	Scroll      int
	Striped     bool
	NoScrollbar bool
	Headers     []string
}

// rowModel supplies the row data and widget-specific interactions.
type rowModel interface {
	Count() int
	RowID(row int) a11y.ID
	Text(row int) string
	Selected() int
	SelectRow(row int)
	PressRow(row int, e *input.Event) bool
	RowH() int
	DrawRow(rd *rasm.Renderer, row int, r image.Rectangle, ink color.NRGBA)
}

// Bind connects the viewport and its recycled captions to the owning widget.
func Bind(w *Viewport, owner rasm.Widget, m rowModel) {
	w.base, w.model, w.Hot = owner.BaseWidget(), m, -1
	rasm.InitBase(owner, &w.labels)
}

// RowPad returns the row inset in pixels at the current scale.
func (w *Viewport) RowPad() int {
	return rowPad(rasm.RendererOf(w.base))
}

// HoveredIndex returns the hovered row or -1.
func (w *Viewport) HoveredIndex() int {
	return w.Hot
}

// SetRows sets the requested number of rows.
func (w *Viewport) SetRows(rows int) {
	w.Rows = rows
	w.base.Relayout()
}

// SetScroll sets the first visible row, clamped on the next placement.
func (w *Viewport) SetScroll(first int) {
	w.Scroll = first
	w.base.Relayout()
	w.base.Invalidate()
}

// View reports the first row, visible count and total on axis zero.
func (w *Viewport) View(axis int) (first, vis, total int) {
	if axis == 0 {
		return w.Scroll, w.VisibleRows(), w.model.Count()
	}

	return 0, 1, 1
}

// SetView sets the first row on axis zero without clamping it.
func (w *Viewport) SetView(axis, first int) {
	if axis == 0 {
		if w.Scroll != first {
			w.base.Invalidate()
		}

		w.Scroll = first
		if first < 0 || first > w.maxScroll() {
			w.base.Relayout()
		}
	}
}

// Layout reserves eight units of width and room for the requested rows and header.
func (w *Viewport) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	line := float32(scalar.IRound(rd.RowHeight()))
	row := float32(w.model.RowH())

	if row <= 0 {
		row = line
	}

	padding := max(0.3*rd.LayoutUnit(), 2*float32(rowPad(rd)))

	height = float32(w.Rows)*row + padding

	if len(w.Headers) > 0 {
		height += line
	}

	return 8 * rd.LayoutUnit(), min(height, math.MaxInt32)
}

// Placed recycles labels for the visible rows.
func (w *Viewport) Placed(rd *rasm.Renderer) {
	w.Scroll = scalar.Clamp(w.Scroll, 0, w.maxScroll())

	count := 2 + max(0, w.base.H)/w.RowHeight()

	text.Recycle(&w.labels, count)

	if ctx := w.base.Ctx(); w.editable != nil && (ctx == nil || ctx.Focus != w.base) {
		w.editable.PlaceIME(rd)
	}
}

// Columns computes boundaries for up to 16 columns, giving the first extra width.
func Columns(n, x0, w int) [17]int {
	var xs [17]int

	n = min(n, 16)

	if n <= 1 {
		xs[0] = x0
		xs[1] = x0 + w

		return xs
	}

	var first int

	if n == 2 {
		first = w / 2
	} else {
		first = int(float32(w) * 0.4)
	}

	xs[0] = x0

	xs[1] = x0 + first
	for k := 2; k <= n; k++ {
		xs[k] = xs[1] + (w-first)*(k-1)/(n-1)
	}

	return xs
}

// PointerMove updates the hovered row and redraws on change.
func (w *Viewport) PointerMove(e *input.Event) int {
	hot := w.RowAt(e.Y)
	if hot != w.Hot {
		w.Hot = hot
		w.base.Invalidate()

		return 1
	}

	return 0
}

// Leave clears the hovered row.
func (w *Viewport) Leave() int {
	w.Hot = -1

	return 1
}

// Press dispatches heading clicks and row selection unless a rename is active.
func (w *Viewport) Press(e *input.Event) int {
	if w.editable != nil && w.editable.Edit != nil {
		return 1
	}

	if w.HeaderHeight() != 0 && e.Y < w.base.Y+w.Top() { // Handle column headings separately.
		ncols := min(16, len(w.Headers))
		xs := Columns(ncols, w.base.X+w.RowPad(), w.base.W-2*w.RowPad()-w.BarWidth())

		for k := range ncols {
			if e.X >= xs[k] && e.X < xs[k+1] {
				rasm.Emit(w.base, rasm.EvClick, nil, float64(k), 0)

				break
			}
		}

		return 1
	}

	ops := w.model
	i := w.RowAt(e.Y)

	if i >= 0 && !ops.PressRow(i, e) {
		w.clickSelect(i, e)
	}

	return 1
}

// StepBy moves toward earlier rows for positive steps and reveals the selection.
func (w *Viewport) StepBy(dir int) {
	ops := w.model
	count := ops.Count()

	if count == 0 {
		return
	}

	i := ops.Selected()
	ops.SelectRow(scalar.Clamp(i-dir, 0, count-1))

	if w.SelectionMode() >= 2 { // extended / single: the keyboard moves the selection
		w.editable.actions.ResetMarks()
		w.editable.actions.Mark(ops.Selected(), true)
		rasm.Emit(w.base, rasm.EvChange, nil, float64(ops.Selected()), 0)
	}

	w.ScrollIntoView()
}

// Wheel scrolls by rows or moves the selection with Ctrl.
func (w *Viewport) Wheel(e *input.Event) int {
	if e.Shift() {
		return 0
	}

	if e.Ctrl() {
		dir := -1
		if e.Delta > 0 {
			dir = 1
		}

		w.StepBy(dir)

		return 1
	}

	ns := scalar.Clamp(w.Scroll-e.Delta, 0, w.maxScroll())
	if ns != w.Scroll {
		w.Scroll = ns
		w.base.Invalidate()

		return 1
	}

	return 0
}

// Key handles row navigation and inline editing shortcuts.
func (w *Viewport) Key(e *input.Event) int {
	if a := w.editable; a != nil && a.Edit != nil {
		return textfield.EditKey(w.base, a.Edit, e)
	}

	ops := w.model

	if input.KeysymIs(e.Keysym, "Up") || input.KeysymIs(e.Keysym, "Down") {
		dir := -1
		if input.KeysymIs(e.Keysym, "Up") {
			dir = 1
		}

		w.StepBy(dir)

		return 1
	}

	if (input.KeysymIs(e.Keysym, "Home") || input.KeysymIs(e.Keysym, "End")) && ops.Count() != 0 {
		row := ops.Count() - 1
		if input.KeysymIs(e.Keysym, "Home") {
			row = 0
		}

		ops.SelectRow(row)
		w.ScrollIntoView()

		return 1
	}

	if w.editable != nil && input.KeysymIs(e.Keysym, "F2") && ops.Selected() >= 0 {
		w.editable.BeginRename(ops.Selected())

		return 1
	}

	if rasm.ValueKey(w.base, e) {
		return 1
	}

	return 0
}

// DrawTree paints the visible rows.
func (w *Viewport) DrawTree(rd *rasm.Renderer) {
	box := rd.Theme.Box

	if w.Striped {
		box.Inner = rd.Theme.FileBack
	}

	if !w.base.Enabled() {
		colors.ScaleAlpha(0.5, &box.Inner)
	}

	rd.Box(rasm.NodeRect(w.base), w.base.Corners, &box)

	p, rh, sb, count := w.RowPad(), w.RowHeight(), w.BarWidth(), w.model.Count()

	sel := w.model.Selected()

	rd.ClipPush(w.base.X+1, w.base.Y+1, w.base.W-2, w.base.H-2)
	w.drawHeaders(rd, w.base.X+p, w.base.W-2*p-sb)

	if w.Striped {
		w.drawTreeStripes(rd, rh)
	}

	for i := w.Scroll; i < count; i++ {
		y := w.RowY(i)
		if y >= w.base.Y+w.base.H {
			break
		}

		row := rasm.Pixels(w.base.X+p, y, w.base.W-2*p-sb, rh)

		tc := DrawItem(rd, i, row, w.rowState(i, sel))
		if a := w.editable; a != nil && a.Edit != nil && i == a.RenameRow {
			textfield.DrawEdit(a.Edit, rd, &row, rd.Theme.ListItem.Text)
		} else {
			w.model.DrawRow(rd, i, row, tc)
		}
	}

	rd.ClipPop()

	if sb != 0 { // thin scrollbar
		top := w.Top()
		trackH := w.base.H - p - top
		vis := w.VisibleRows()
		th := max(float32(rd.Unit())*0.6, float32(trackH)*float32(vis)/float32(count))
		ty := float32(w.base.Y+top) + (float32(trackH)-th)*float32(w.Scroll)/float32(max(1, count-vis))
		c := colors.RGBA(rd.Theme.Scroll.Item)
		rd.RoundBox(
			float32(w.base.X+w.base.W-sb)-float32(p)*0.5,
			ty,
			float32(sb)*0.6,
			th,
			float32(sb)*0.3,
			rasm.CnrAll,
			c,
		)
	}
}

// RowLabel returns the visible row's child, with -1 reserved for the header.
func (w *Viewport) RowLabel(row int) *text.Text {
	if row < 0 {
		return rasm.As[*text.Text](w.labels.Child(0))
	}

	return rasm.As[*text.Text](w.labels.Child(1 + row - w.Scroll))
}

// SetNoScrollbar hides the scrollbar and reclaims its layout space.
func (w *Viewport) SetNoScrollbar(on bool) {
	w.base.Stale()

	if w.NoScrollbar == on {
		return
	}

	w.NoScrollbar = on

	w.base.Relayout()
	w.base.Invalidate()
}

// SetHeaders replaces the column headings and reserves a header row when nonempty.
func (w *Viewport) SetHeaders(headers []string) {
	w.Headers = append([]string(nil), headers...)
	w.base.Relayout()
	w.base.Invalidate()
}

// SelectionMode reports the row selection policy; tables always use a single active row.
func (w *Viewport) SelectionMode() int {
	if w.editable == nil {
		return 0
	}

	return w.editable.SelMode
}

// A11yItem exposes a visible row with the role of its data view.
func (w *Viewport) A11yItem(i int, r *a11y.Node) bool {
	ops := w.model
	row := w.Scroll + i

	if i < 0 || i >= w.VisibleRows() || row < 0 || row >= ops.Count() {
		return false
	}

	switch w.base.Meta.A11yRole {
	case a11y.RoleTree:
		r.Role = a11y.RoleTreeItem
	case a11y.RoleTable:
		r.Role = a11y.RoleRow
	default:
		r.Role = a11y.RoleListBoxOption
	}

	r.ID = ops.RowID(row)
	r.Name = ops.Text(row)
	r.Flags = a11y.Selectable | a11y.Clickable

	if w.selectedRow(row, ops.Selected()) {
		r.Flags |= a11y.Selected
	}

	r.X = float32(w.base.X)
	r.Y = float32(w.RowY(row))
	r.W = float32(w.base.W - w.BarWidth())
	r.H = float32(w.RowHeight())

	return true
}

// A11yDo selects a row relative to the first visible row on an accessibility click.
func (w *Viewport) A11yDo(item, action int) int {
	if item < 0 || item >= w.VisibleRows() || action != a11y.Click {
		return 0
	}

	row := w.Scroll + item
	if row < 0 || row >= w.model.Count() {
		return 0
	}

	w.clickSelect(row, &input.Event{})

	return 1
}

// RowHeight returns the configured row height or a text-fitting default.
func (w *Viewport) RowHeight() int {
	h := w.model.RowH()
	if h > 0 {
		return h
	}

	rd := rasm.RendererOf(w.base)

	return scalar.IRound(rd.RowHeight())
}

// HeaderHeight returns the space reserved for column labels.
func (w *Viewport) HeaderHeight() int {
	if len(w.Headers) > 0 {
		rd := rasm.RendererOf(w.base)

		return scalar.IRound(rd.RowHeight())
	}

	return 0
}

// Top returns the first row offset from the top of the view.
func (w *Viewport) Top() int {
	return w.RowPad() + w.HeaderHeight()
}

// VisibleRows returns the number of full rows in the viewport.
func (w *Viewport) VisibleRows() int {
	return max(1, (w.base.H-w.RowPad()-w.Top())/w.RowHeight())
}

// RowAt returns the index at a screen coordinate or -1.
func (w *Viewport) RowAt(y int) int {
	if y < w.base.Y+w.Top() {
		return -1
	}

	i := (y-w.base.Y-w.Top())/w.RowHeight() + w.Scroll
	if i >= 0 && i < w.model.Count() {
		return i
	}

	return -1
}

// RowY returns the top of the row in screen coordinates.
func (w *Viewport) RowY(row int) int {
	return w.base.Y + w.Top() + (row-w.Scroll)*w.RowHeight()
}

// BarWidth returns the width reserved for the scrollbar.
func (w *Viewport) BarWidth() int {
	if w.NoScrollbar {
		return 0
	}

	if w.model.Count() > w.VisibleRows() {
		return scalar.IRound(0.3 * float32(rasm.RendererOf(w.base).Unit()))
	}

	return 0
}

// ScrollIntoView reveals the selected row if it exists.
func (w *Viewport) ScrollIntoView() {
	w.ScrollRowIntoView(w.model.Selected())
}

// ScrollRowIntoView reveals a row without changing the selection and ignores out-of-range indices.
func (w *Viewport) ScrollRowIntoView(i int) {
	if i < 0 {
		return
	}

	count := w.model.Count()
	if i >= count {
		return
	}

	vis := w.VisibleRows()

	w.Scroll = scalar.Clamp(w.Scroll, 0, max(0, count-vis))

	if i < w.Scroll {
		w.Scroll = i
	} else if i >= w.Scroll+vis {
		w.Scroll = i - vis + 1
	}

	w.base.Invalidate()
}

func (w *Viewport) maxScroll() int {
	return max(0, w.model.Count()-w.VisibleRows())
}

func (w *Viewport) drawHeaders(rd *rasm.Renderer, x0, width int) {
	hh := w.HeaderHeight()

	if hh == 0 {
		return
	}

	h, ok := w.model.(interface {
		DrawHeader(rd *rasm.Renderer, bounds image.Rectangle)
	})
	if ok {
		h.DrawHeader(rd, rasm.Pixels(x0, w.base.Y+w.RowPad(), width, hh))

		return
	}

	ncols := min(16, len(w.Headers))
	xs := Columns(ncols, x0, width)
	line := colors.RGBAAlpha(rd.Theme.Text, 0.12)
	y := w.base.Y + w.RowPad()
	rd.FillF(float32(x0), float32(y+hh-1), float32(width), 1, line)

	tc := rd.Theme.Text

	tc.A = 170

	for k := range ncols {
		r := rasm.Pixels(xs[k], y, xs[k+1]-xs[k], hh)
		caption := w.RowLabel(-1)
		caption.Paint(rd, r, w.Headers[k], tc, rasm.AlignLeft, rd.Pad())

		if k != 0 {
			rd.FillF(float32(xs[k]), float32(y+3), 1, float32(hh-6), line)
		}
	}
}

func (w *Viewport) rowState(row, sel int) int {
	st := 0

	if w.selectedRow(row, sel) {
		st |= rasm.STSelect
	}

	if row == w.Hot && w.base.Hovered() {
		st |= rasm.STHover
	}

	if !w.base.Enabled() {
		st |= rasm.STDisabled
	}

	return st
}

func (w *Viewport) selectedRow(row, sel int) bool {
	if w.SelectionMode() != 0 {
		return w.editable.actions.RowMarked(row)
	}

	return row == sel
}

// clickSelect applies browse, multiple or extended selection rules.
func (w *Viewport) clickSelect(row int, e *input.Event) {
	ops := w.model
	selMode := w.SelectionMode()

	if selMode == 0 {
		ops.SelectRow(row)

		return
	}

	marks := w.editable.actions

	active := ops.Selected()
	switch {
	case selMode == 3: // single, shown with marks (can be cleared)
		marks.ResetMarks()
		marks.Mark(row, true)
	case selMode == 1 || e.Ctrl():
		marks.Mark(row, !marks.RowMarked(row))
	case e.Shift() && active >= 0:
		marks.ResetMarks()

		for r := min(active, row); r <= max(active, row); r++ {
			marks.Mark(r, true)
		}
	default:
		marks.ResetMarks()
		marks.Mark(row, true)
	}

	if !e.Shift() {
		ops.SelectRow(row) // the active row (Shift keeps the anchor)
	}

	w.base.Invalidate()
	rasm.Emit(w.base, rasm.EvChange, nil, float64(row), 0)
}

// Alternating row colors continue below the last item.
func (w *Viewport) drawTreeStripes(rd *rasm.Renderer, rh int) {
	bg := colors.RGBA(rd.Theme.FileRowAlternate)

	start := w.RowY(w.Scroll | 1)
	for y := start; y < w.base.Y+w.base.H; y += 2 * rh {
		rd.FillF(float32(w.base.X), float32(y), float32(w.base.W), float32(rh), bg)
	}
}

// DrawItem paints a transitioning row and returns its current text color.
func DrawItem(rd *rasm.Renderer, key any, rect image.Rectangle, state int) color.NRGBA {
	w := rasm.WidgetState(&rd.Theme.ListItem, state&rasm.STSelect)
	listHover(&w, state)

	if state&rasm.STSelect != 0 {
		w.Text = w.TextSel
	}

	if state&rasm.STDisabled != 0 {
		colors.ScaleAlpha(0.5, &w.Text)
	}

	w = rd.ItemState(key, w, state)
	rd.Box(rect, rasm.CnrAll, &w)

	return w.Text
}

func listHover(w *theme.WCol, state int) {
	if state&rasm.STHover != 0 {
		colors.BlendRGB(&w.Inner, &w.Text, 0.2)

		if state&rasm.STSelect != 0 {
			w.Inner.A = 255
		} else {
			w.Inner.A = 20
		}
	}
}

func rowPad(rd *rasm.Renderer) int {
	return scalar.IRound(0.15 * float32(rd.Unit()))
}
