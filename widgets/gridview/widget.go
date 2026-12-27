// SPDX-License-Identifier: GPL-3.0-or-later

// Package gridview displays selectable preview tiles.
package gridview

import (
	"image"
	"math"
	"slices"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Gridview lays out selectable previews in scrollable rows of square tiles.
type Gridview struct {
	labels []*text.Text
	rasm.Base
	children rasm.Container
	rasm.ChangeHook
	Hot, Scroll int
	Items       []string // Read-only while mounted; replace tiles with SetItems.
	ItemIcons   []icons.Icon
	Value       float64
	NoUndo      bool
	Tile        float32
	colors      [][4]float32
}

// GridItem describes a preview tile where Color takes precedence over Icon.
type GridItem struct {
	Label string
	Icon  icons.Icon
	Color *colors.Color
}

// New builds a preview grid where double-click or Return activates a tile.
func New(items []GridItem, value int, o Opt) *Gridview {
	widget := &Gridview{Hot: -1}
	rasm.InitBase(widget, widget.children.Component())

	o.Apply(widget)

	tile, rows := o.Tile, o.Rows
	if tile <= 0 {
		tile = 4
	}

	if rows <= 0 {
		rows = 2
	}

	widget.SetTile(float32(tile))
	widget.SetHeight(float32(rows))
	SetGridViewItems(widget, items)
	widget.SetValueSilent(float64(value))

	if o.OnChange != nil || o.OnActivate != nil {
		cb, act := o.OnChange, o.OnActivate

		rasm.On(widget, rasm.Handlers{
			Change: func(rasm.Widget) {
				if cb != nil {
					cb(int(widget.Value))
				}
			},
			Activate: func(_ rasm.Widget, index int) {
				if act != nil {
					act(index)
				}
			},
		})
	}

	return widget
}

// HoveredIndex returns the hovered tile or -1.
func (w *Gridview) HoveredIndex() int {
	return w.Hot
}

// SetScroll sets the first visible tile row.
func (w *Gridview) SetScroll(row int) {
	w.Scroll = row
	w.Relayout()
	w.Invalidate()
}

// SetItems replaces the labels and silently clamps the selected tile.
func (w *Gridview) SetItems(items []string) {
	w.Items = slices.Clone(items)
	w.Value = min(w.Value, float64(max(0, len(items)-1)))
	w.Relayout()
	w.Invalidate()
}

// SetIcons copies the preview icons in tile order.
func (w *Gridview) SetIcons(items []icons.Icon) {
	w.ItemIcons = slices.Clone(items)
	w.Relayout()
	w.Invalidate()
}

// ItemIconAt returns the tile's preview or the zero icon.
func (w *Gridview) ItemIconAt(i int) icons.Icon {
	if i < 0 || i >= len(w.ItemIcons) {
		return icons.Icon{}
	}

	return w.ItemIcons[i]
}

// ItemText returns the tile label or an empty string outside the grid.
func (w *Gridview) ItemText(i int) string {
	if i < 0 || i >= len(w.Items) {
		return ""
	}

	return w.Items[i]
}

// Bounds reports the zero lower bound and unit step of a tile selection.
func (*Gridview) Bounds() (lo, hi, step float64, hasMin, hasMax bool) {
	return 0, 0, 1, true, false
}

// ScalarValue returns the selected tile index.
func (w *Gridview) ScalarValue() float64 {
	return w.Value
}

// SetValueSilent selects a tile without notifying listeners.
func (w *Gridview) SetValueSilent(value float64) {
	rasm.StoreScalar(&w.Base, &w.Value, math.Round(max(0, value)), false, w.NoUndo)
}

// SetValue notifies listeners when the selected tile changes.
func (w *Gridview) SetValue(value float64) {
	rasm.StoreScalar(&w.Base, &w.Value, math.Round(max(0, value)), true, w.NoUndo)
}

// GridTileRect returns the tile bounds used for drawing and hit testing.
func GridTileRect(n *Gridview, i int) image.Rectangle {
	if n == nil {
		return image.Rectangle{}
	}

	return gridTile(n, i)
}

// GridRowCount returns the grid height in tile rows.
func GridRowCount(n *Gridview) int {
	if n == nil {
		return 0
	}

	return int(n.HeightUnits)
}

// Items returns the tiles with their labels, preview icons or colors.
func Items(n *Gridview) []GridItem {
	if n == nil {
		return nil
	}

	labels := n.Items

	marks := n.ItemIcons

	out := make([]GridItem, len(labels))
	for i, label := range labels {
		out[i].Label = label
		if i < len(marks) {
			out[i].Icon = marks[i]
		}

		if i < len(n.colors) && n.colors[i] != [4]float32{} {
			out[i].Color = new(colors.Color(n.colors[i]))
		}
	}

	return out
}

// SetGridViewItems replaces the tile labels, icons and colors.
func SetGridViewItems(n *Gridview, items []GridItem) {
	if n == nil {
		return
	}

	labels := make([]string, len(items))
	marks := make([]icons.Icon, len(items))

	palette := make([][4]float32, len(items))
	for i, it := range items {
		labels[i] = it.Label
		marks[i] = it.Icon

		if it.Color != nil {
			palette[i] = [4]float32(*it.Color)
		}
	}

	n.SetItems(labels)
	n.SetIcons(marks)
	SetColors(n, palette)
}

// SetTile sets the tile size in renderer units and requests layout.
func (w *Gridview) SetTile(tile float32) {
	w.Stale()

	w.Tile = tile
	w.Relayout()
	w.Invalidate()
}

func tilePx(n *Gridview) int {
	return scalar.IRound(n.tileSize(rasm.RendererOf(n)))
}

func gridCols(n *Gridview) int {
	p := rasm.RendererOf(n).Pad()

	return max(1, (n.W-p)/(tilePx(n)+p))
}

func gridTile(n *Gridview, i int) image.Rectangle {
	t, p, cols := tilePx(n), rasm.RendererOf(n).Pad(), gridCols(n)
	gap := float32(n.W-cols*t) / float32(cols+1)
	r, c := i/cols, i%cols

	return rasm.Pixels(
		scalar.IRound(float32(n.X)+gap+float32(c)*(float32(t)+gap)),
		n.Y+p+(r-n.Scroll)*(t+p),
		t,
		t,
	)
}

func gridIndexAt(n *Gridview, x, y int) int {
	first, end := n.visibleTiles()
	for i := first; i < end; i++ {
		r := gridTile(n, i)
		if x >= r.Min.X && x < r.Max.X && y >= r.Min.Y && y < r.Max.Y {
			return i
		}
	}

	return -1
}

func gridVisibleRows(n *Gridview) int {
	return max(1, n.H/(tilePx(n)+rasm.RendererOf(n).Pad()))
}

func gridContentRows(n *Gridview) int {
	return (len(n.Items) + gridCols(n) - 1) / gridCols(n)
}

// Destroy releases the tile color buffer.
func (w *Gridview) Destroy() {
	w.colors = nil
}

// Colors returns the tile colors.
func Colors(n *Gridview) [][4]float32 {
	if n == nil {
		return nil
	}

	out := make([][4]float32, len(n.colors))
	copy(out, n.colors)

	return out
}

// SetColors copies the tile colors and schedules a redraw.
func SetColors(n *Gridview, palette [][4]float32) {
	n.colors = slices.Clone(palette)
	n.Invalidate()
}

// Measure reserves two columns and HeightUnits padded rows.
func (w *Gridview) Measure(rd *rasm.Renderer) (width, height float32) {
	t, p := w.tileSize(rd), rd.LayoutPad()

	return t*2 + 3*p, w.HeightUnits*(t+p) + p
}

// PointerMove invalidates the grid when the hovered tile changes.
func (w *Gridview) PointerMove(e *input.Event) int {
	hot := gridIndexAt(w, e.X, e.Y)
	if hot != w.Hot {
		w.Hot = hot
		w.Invalidate()

		return 1
	}

	return 0
}

// Press selects the tile under the pointer.
func (w *Gridview) Press(e *input.Event) int {
	if i := gridIndexAt(w, e.X, e.Y); i >= 0 {
		w.SetValue(float64(i))
	}

	return 1
}

// Dbl selects and activates the double-clicked tile.
func (w *Gridview) Dbl(e *input.Event) int {
	if i := gridIndexAt(w, e.X, e.Y); i >= 0 {
		w.SetValue(float64(i))
		w.Activate()
	}

	return 1
}

// Wheel scrolls by rows or steps the selection with Ctrl.
func (w *Gridview) Wheel(e *input.Event) int {
	if e.Shift() {
		return 0
	}

	if e.Ctrl() {
		dir := -1
		if e.Delta > 0 {
			dir = 1
		}

		w.SetValue(float64(scalar.Clamp(int(w.Value)-dir, 0, len(w.Items)-1)))

		return 1
	}

	ns := scalar.Clamp(w.Scroll-e.Delta, 0, max(0, gridContentRows(w)-gridVisibleRows(w)))
	if ns != w.Scroll {
		w.Scroll = ns
		w.Invalidate()

		return 1
	}

	return 0
}

// Key moves by tile or row with arrow keys and reveals the selection.
func (w *Gridview) Key(e *input.Event) int {
	move := 0

	switch {
	case input.KeysymIs(e.Keysym, "Left"):
		move = -1
	case input.KeysymIs(e.Keysym, "Right"):
		move = 1
	case input.KeysymIs(e.Keysym, "Up"):
		move = -gridCols(w)
	case input.KeysymIs(e.Keysym, "Down"):
		move = gridCols(w)
	}

	if move != 0 && len(w.Items) != 0 {
		w.SetValue(float64(scalar.Clamp(int(w.Value)+move, 0, len(w.Items)-1)))

		r := int(w.Value) / gridCols(w)
		vis := gridVisibleRows(w)

		w.Scroll = scalar.Clamp(w.Scroll, r-vis+1, r)

		return 1
	}

	if rasm.ValueKey(w, e) {
		return 1
	}

	return 0
}

// Arrange reserves captions for visible tiles including the partial row.
func (w *Gridview) Arrange(rd *rasm.Renderer) {
	w.Scroll = scalar.Clamp(w.Scroll, 0, max(0, gridContentRows(w)-gridVisibleRows(w)))

	count := (gridVisibleRows(w) + 1) * gridCols(w)

	w.labels = text.Recycle(rd, &w.children, w.labels, min(len(w.Items), count))
}

// DrawTree paints visible tile previews and labels.
func (w *Gridview) DrawTree(rd *rasm.Renderer) {
	r := rasm.NodeRect(w)
	box := rd.Theme.Box
	rd.Box(r, w.Corners, &box)
	rd.ClipPush(w.X+1, w.Y+1, w.W-2, w.H-2)

	uu := float32(rd.Unit())

	first, end := w.visibleTiles()
	for i := first; i < min(end, first+len(w.labels)); i++ {
		t := gridTile(w, i)
		if t.Max.Y < w.Y || t.Min.Y > w.Y+w.H {
			continue
		}

		sel := i == int(w.Value)
		hot := i == w.Hot && w.Hovered()
		st := scalar.Btoi(sel) * rasm.STSelect

		style := rasm.WidgetState(&rd.Theme.ListItem, st)
		if !sel {
			style.Inner[0], style.Inner[1], style.Inner[2] = rd.Theme.Text[0], rd.Theme.Text[1], rd.Theme.Text[2]

			if hot {
				st |= rasm.STHover

				style.Inner[3] = 28
			} else {
				style.Inner[3] = 11
			}
		}

		style = rd.ItemState(i, style, st)
		rd.Box(t, rasm.CnrAll, &style)

		pad := 0.35 * uu
		pw, ph := float32(t.Dx())-2*pad, float32(t.Dy())-2*pad-uu

		if i < len(w.colors) && w.colors[i][3] > 0 {
			rd.RoundBox(float32(t.Min.X)+pad, float32(t.Min.Y)+pad, pw, ph, 0.2*uu, rasm.CnrAll, w.colors[i])
		} else {
			icon := w.ItemIconAt(i)
			rd.Icon(icon, float32(t.Min.X)+float32(t.Dx())*0.5,
				float32(t.Min.Y)+pad+ph*0.5, nil, 1, min(pw, ph)*0.6)
		}

		lr := rasm.Pixels(t.Min.X, t.Max.Y-int(1.15*uu), t.Dx(), int(uu))
		col := rd.Theme.ListItem.Text

		if sel {
			col = rd.Theme.ListItem.TextSel
		}

		caption := w.labels[i-first]
		caption.Plain(lr, w.Items[i], col, rasm.AlignCenter, rd.Pad())
		rasm.DrawTree(caption, rd)
	}

	rd.ClipPop()
}

// ToText returns the selected label or an empty string for an invalid index.
func (w *Gridview) ToText() (string, bool) {
	return w.ItemText(int(w.Value)), true
}

// Leave clears the hovered tile.
func (w *Gridview) Leave() int {
	w.Hot = -1

	return 1
}

// StepBy moves toward earlier items for positive steps and clamps at the ends.
func (w *Gridview) StepBy(dir int) {
	w.SetValue(float64(scalar.Clamp(int(w.Value)-dir, 0, max(0, len(w.Items)-1))))
}

// Activate emits an activation event with the current tile index.
func (w *Gridview) Activate() {
	rasm.Emit(w, rasm.EvActivate, nil, w.Value, 0)
}

// WidgetInfo exposes the selectable tiles as a list box.
func (w *Gridview) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "gridview", Flags: rasm.ClsInteractive | rasm.ClsValue, A11yRole: a11y.RoleListBox}
}

// A11yItem describes one visible tile relative to the first visible row.
func (w *Gridview) A11yItem(i int, node *a11y.Node) bool {
	first, end := w.visibleTiles()
	if i < 0 || i >= end-first {
		return false
	}

	index := first + i
	r := gridTile(w, index).Intersect(rasm.NodeRect(w))

	node.ID = a11y.ItemID(&w.Items[0], index)
	node.Role = a11y.RoleListBoxOption
	node.Name = w.Items[index]
	node.Flags = a11y.Selectable | a11y.Clickable

	if index == int(w.Value) {
		node.Flags |= a11y.Selected
	}

	node.X, node.Y = float32(r.Min.X), float32(r.Min.Y)
	node.W, node.H = float32(r.Dx()), float32(r.Dy())

	return !r.Empty()
}

// A11yDo selects a visible tile.
func (w *Gridview) A11yDo(i, action int) int {
	first, end := w.visibleTiles()
	if action != a11y.Click || i < 0 || i >= end-first {
		return 0
	}

	w.SetValue(float64(first + i))

	return 1
}

func (w *Gridview) visibleTiles() (start, end int) {
	cols := gridCols(w)
	first := max(0, w.Scroll*cols)
	pad := rasm.RendererOf(w).Pad()
	step := max(1, tilePx(w)+pad)
	rows := max(0, (w.H-pad+step-1)/step)

	return first, min(len(w.Items), first+cols*rows)
}

func (w *Gridview) tileSize(rd *rasm.Renderer) float32 {
	if w.Tile > 0 {
		return w.Tile * rd.LayoutUnit()
	}

	return 4 * rd.LayoutUnit()
}
