// SPDX-License-Identifier: GPL-3.0-or-later

// Package gridview displays selectable preview tiles.
package gridview

import (
	"image"
	"image/color"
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
	rasm.Base
	rasm.ChangeHook

	Tiles       []GridItem
	OnChange    func(index int)
	OnActivate  func(index int)
	labels      rasm.ChildList
	Hot, Scroll int
	Items       []string // Read-only while mounted; replace tiles with SetItems.
	ItemIcons   []icons.Icon
	Value       float64
	NoUndo      bool
	Tile        float32
	colors      []color.NRGBA
}

// GridItem shows Color when its alpha is positive and Icon otherwise.
type GridItem struct {
	Label string
	Icon  icons.Icon
	Color *color.NRGBA
}

// Init binds the gridview at its final address.
func (w *Gridview) Init() {
	if w.Widget() != nil {
		return
	}

	rasm.InitBase(w, &w.labels)

	w.Hot = -1
	if w.Tile <= 0 {
		w.Tile = 4
	}

	if w.HeightUnits <= 0 {
		w.HeightUnits = 2
	}

	value := w.Value
	w.SetTiles(w.Tiles)

	w.Tiles = nil
	w.SetValueSilent(value)
	rasm.On(w, rasm.Handlers{
		Change: func(rasm.Widget) {
			if w.OnChange != nil {
				w.OnChange(int(w.Value))
			}
		},
		Activate: func(_ rasm.Widget, index int) {
			if w.OnActivate != nil {
				w.OnActivate(index)
			}
		},
	})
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

// TileRect returns the tile bounds used for drawing and hit testing.
func (w *Gridview) TileRect(i int) image.Rectangle {
	if w == nil {
		return image.Rectangle{}
	}

	return gridTile(w, i)
}

// RowCount returns the grid height in tile rows.
func (w *Gridview) RowCount() int {
	if w == nil {
		return 0
	}

	return int(w.HeightUnits)
}

// TileItems returns the tiles with their labels, preview icons or colors.
func (w *Gridview) TileItems() []GridItem {
	if w == nil {
		return nil
	}

	labels := w.Items

	marks := w.ItemIcons

	out := make([]GridItem, len(labels))
	for i, label := range labels {
		out[i].Label = label
		if i < len(marks) {
			out[i].Icon = marks[i]
		}

		if i < len(w.colors) && w.colors[i] != (color.NRGBA{}) {
			out[i].Color = new(w.colors[i])
		}
	}

	return out
}

// SetTiles replaces the tile labels, icons and colors.
func (w *Gridview) SetTiles(items []GridItem) {
	if w == nil {
		return
	}

	labels := make([]string, len(items))
	marks := make([]icons.Icon, len(items))

	w.colors = make([]color.NRGBA, len(items))
	for i, it := range items {
		labels[i] = it.Label
		marks[i] = it.Icon

		if it.Color != nil {
			w.colors[i] = *it.Color
		}
	}

	w.SetItems(labels)
	w.SetIcons(marks)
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

	return max(1, (n.Box().W-p)/(tilePx(n)+p))
}

func gridTile(n *Gridview, i int) image.Rectangle {
	t, p, cols := tilePx(n), rasm.RendererOf(n).Pad(), gridCols(n)
	gap := float32(n.Box().W-cols*t) / float32(cols+1)
	r, c := i/cols, i%cols

	return rasm.Pixels(
		scalar.IRound(float32(n.Box().X)+gap+float32(c)*(float32(t)+gap)),
		n.Box().Y+p+(r-n.Scroll)*(t+p),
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
	return max(1, n.Box().H/(tilePx(n)+rasm.RendererOf(n).Pad()))
}

func gridContentRows(n *Gridview) int {
	return (len(n.Items) + gridCols(n) - 1) / gridCols(n)
}

// Destroy releases the tile color buffer.
func (w *Gridview) Destroy() {
	w.colors = nil
}

// Colors returns a copy of the tile colors.
func (w *Gridview) Colors() []color.NRGBA {
	if w == nil {
		return nil
	}

	out := make([]color.NRGBA, len(w.colors))
	copy(out, w.colors)

	return out
}

// SetColors copies the tile colors and schedules a redraw.
func (w *Gridview) SetColors(palette []color.NRGBA) {
	w.colors = slices.Clone(palette)
	w.Invalidate()
}

// Layout reserves two columns and HeightUnits padded rows.
func (w *Gridview) Layout(rd *rasm.Renderer, _ rasm.Constraints) (width, height float32) {
	t, p := w.tileSize(rd), rd.LayoutPad()

	return t*2 + 3*p, w.HeightUnits*(t+p) + p
}

// Placed clamps the scroll offset and recycles the visible labels.
func (w *Gridview) Placed(*rasm.Renderer) {
	w.Scroll = scalar.Clamp(w.Scroll, 0, max(0, gridContentRows(w)-gridVisibleRows(w)))

	count := (gridVisibleRows(w) + 1) * gridCols(w)

	text.Recycle(&w.labels, min(len(w.Items), count))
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

// DrawTree paints visible tile previews and labels.
func (w *Gridview) DrawTree(rd *rasm.Renderer) {
	r := rd.Bounds.Pixels()
	box := rd.Theme.Box
	rd.Box(r, rd.Bounds.Corners, &box)
	rd.ClipPush(rd.Bounds.X+1, rd.Bounds.Y+1, rd.Bounds.W-2, rd.Bounds.H-2)

	uu := float32(rd.Unit())

	first, end := w.visibleTiles()
	for i := first; i < min(end, first+w.labels.ChildCount()); i++ {
		t := gridTile(w, i).Add(rd.Offset())
		if t.Max.Y < rd.Bounds.Y || t.Min.Y > rd.Bounds.Y+rd.Bounds.H {
			continue
		}

		sel := i == int(w.Value)
		hot := i == w.Hot && w.Hovered()
		st := scalar.Btoi(sel) * rasm.STSelect

		style := rasm.WidgetState(&rd.Theme.ListItem, st)
		if !sel {
			style.Inner = rd.Theme.Text

			if hot {
				st |= rasm.STHover

				style.Inner.A = 28
			} else {
				style.Inner.A = 11
			}
		}

		style = rd.ItemState(i, style, st)
		rd.Box(t, rasm.CnrAll, &style)

		pad := 0.35 * uu
		pw, ph := float32(t.Dx())-2*pad, float32(t.Dy())-2*pad-uu

		if i < len(w.colors) && w.colors[i].A > 0 {
			fill := colors.RGBA(w.colors[i])
			rd.RoundBox(float32(t.Min.X)+pad, float32(t.Min.Y)+pad, pw, ph, 0.2*uu, rasm.CnrAll, fill)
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

		caption := rasm.As[*text.Text](w.labels.Child(i - first))
		caption.Paint(rd, lr, w.Items[i], col, rasm.AlignCenter, rd.Pad())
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

// Metadata exposes the selectable tiles as a list box.
func (w *Gridview) Metadata() rasm.Metadata {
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
	rows := max(0, (w.Box().H-pad+step-1)/step)

	return first, min(len(w.Items), first+cols*rows)
}

func (w *Gridview) tileSize(rd *rasm.Renderer) float32 {
	if w.Tile > 0 {
		return w.Tile * rd.LayoutUnit()
	}

	return 4 * rd.LayoutUnit()
}
