// SPDX-License-Identifier: GPL-3.0-or-later

// Package gridview displays selectable preview tiles.
package gridview

import (
	"slices"

	"github.com/emad-elsaid/bui-go/kit"
)

// Gridview lays out selectable previews in scrollable rows of square tiles.
type Gridview struct {
	kit.Base
	kit.HoverIndex
	kit.ChoiceItems
	kit.VerticalScroll
	kit.ItemIndex
	kit.IconItems
	Tile   float32
	colors [][4]float32
}

// GridItem describes a preview tile where Color takes precedence over Icon.
type GridItem struct {
	Label string
	Icon  string
	Color *kit.Color
}

// New is Blender's preview-tile grid; double-click or Return activates a tile.
func New(items []GridItem, value int, o Opt) *Gridview {
	widget := &Gridview{}
	kit.InitBase(
		widget,
		&widget.HoverIndex,
		&widget.ChoiceItems,
		&widget.VerticalScroll,
		&widget.ItemIndex,
		&widget.IconItems,
	)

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
	widget.SetValueInitial(float64(value))
	if o.OnChange != nil || o.OnActivate != nil {
		cb, act := o.OnChange, o.OnActivate
		kit.On(widget, kit.Handlers{
			Change: func(kit.Widget) {
				if cb != nil {
					cb(int(widget.Value))
				}
			},
			Activate: func(_ kit.Widget, index int) {
				if act != nil {
					act(index)
				}
			},
		})
	}

	return widget
}

// GridTileRect returns the tile bounds used for drawing and hit testing.
func GridTileRect(n *Gridview, i int) kit.Rect {
	if n == nil {
		return kit.Rect{}
	}

	return gridTile(n, i)
}

// GridRowCount is upstream's GridView rows of height.
func GridRowCount(n *Gridview) int {
	if n == nil {
		return 0
	}

	return int(n.HeightUnits)
}

// GridViewItems is upstream's GridView.items: label, preview icon or color.
func GridViewItems(n *Gridview) []GridItem {
	if n == nil {
		return nil
	}
	labels := n.Items

	icons := n.ItemIconsS
	colors := n.colors

	out := make([]GridItem, len(labels))
	for i, label := range labels {
		out[i].Label = label
		if i < len(icons) {
			out[i].Icon = icons[i]
		}
		if i < len(colors) && colors[i] != [4]float32{} {
			c := kit.Color(colors[i])
			out[i].Color = &c
		}
	}

	return out
}

// SetGridViewItems is upstream's items setter: labels, icons and colors.
func SetGridViewItems(n *Gridview, items []GridItem) {
	if n == nil {
		return
	}
	labels := make([]string, len(items))
	icons := make([]string, len(items))

	colors := make([][4]float32, len(items))
	for i, it := range items {
		labels[i] = it.Label
		icons[i] = it.Icon
		if it.Color != nil {
			colors[i] = [4]float32(*it.Color)
		}
	}
	n.SetItems(labels)
	n.SetIconNames(icons)
	GridviewSetColors(n, colors)
}

// SetTile sets the tile size in renderer units and requests layout.
func (w *Gridview) SetTile(tile float32) {
	w.Stale()
	w.Tile = tile
	w.Relayout()
	w.Invalidate()
}

func tilePx(n *Gridview) int {
	tile := 4.0
	if v := float64(n.Tile); v > 0 {
		tile = v
	}

	return kit.IRound(float32(tile * float64(kit.RendererOf(n).Unit())))
}

func gridCols(n *Gridview) int {
	p := kit.RendererOf(n).Pad()

	return max(1, (n.W-p)/(tilePx(n)+p))
}

func gridTile(n *Gridview, i int) kit.Rect {
	t, p, cols := tilePx(n), kit.RendererOf(n).Pad(), gridCols(n)
	gap := float32(n.W-cols*t) / float32(cols+1)
	r, c := i/cols, i%cols

	return kit.R(
		kit.IRound(float32(n.X)+gap+float32(c)*(float32(t)+gap)),
		n.Y+p+(r-n.Scroll)*(t+p),
		t,
		t,
	)
}

func gridIndexAt(n *Gridview, x, y int) int {
	for i := range len(n.Items) {
		r := gridTile(n, i)
		if x >= r.Xmin && x < r.Xmax && y >= r.Ymin && y < r.Ymax {
			return i
		}
	}

	return -1
}

func gridVisibleRows(n *Gridview) int {
	return max(1, n.H/(tilePx(n)+kit.RendererOf(n).Pad()))
}

func gridContentRows(n *Gridview) int {
	return (len(n.Items) + gridCols(n) - 1) / gridCols(n)
}

// Destroy releases the tile color buffer.
func (w *Gridview) Destroy() {
	w.colors = nil
}

// GridviewColors returns the tile colors.
func GridviewColors(n *Gridview) [][4]float32 {
	if n == nil {
		return nil
	}
	out := make([][4]float32, len(n.colors))
	copy(out, n.colors)

	return out
}

// GridviewSetColors is BK_gridview_set_colors.
func GridviewSetColors(n *Gridview, colors [][4]float32) {
	n.colors = slices.Clone(colors)
	n.Invalidate()
}

// Measure reserves two columns and HeightUnits padded rows.
func (w *Gridview) Measure(rd *kit.Renderer) (int, int) {
	t, p := tilePx(w), kit.RendererOf(w).Pad()
	width := t*2 + 3*p
	h := int(float32(w.HeightUnits)*float32(t+p) + float32(p))

	return width, h
}

// PointerMove invalidates the grid when the hovered tile changes.
func (w *Gridview) PointerMove(e *kit.InputEvent) int {
	hot := gridIndexAt(w, e.X, e.Y)
	if hot != w.Hot {
		w.Hot = hot
		w.Invalidate()

		return 1
	}

	return 0
}

// Press selects the tile under the pointer.
func (w *Gridview) Press(e *kit.InputEvent) int {
	if i := gridIndexAt(w, e.X, e.Y); i >= 0 {
		w.SetValue(float64(i))
	}

	return 1
}

// Dbl selects and activates the double-clicked tile.
func (w *Gridview) Dbl(e *kit.InputEvent) int {
	if i := gridIndexAt(w, e.X, e.Y); i >= 0 {
		w.SetValue(float64(i))
		w.Activate()
	}

	return 1
}

// Wheel scrolls by rows or steps the selection with Ctrl.
func (w *Gridview) Wheel(e *kit.InputEvent) int {
	if kit.EvCtrl(e) {
		dir := -1
		if e.Delta > 0 {
			dir = 1
		}
		w.SetValue(float64(kit.ClampI(int(w.Value)-dir, 0, len(w.Items)-1)))

		return 1
	}
	ns := kit.ClampI(w.Scroll-e.Delta, 0, max(0, gridContentRows(w)-gridVisibleRows(w)))
	if ns != w.Scroll {
		w.Scroll = ns
		w.Invalidate()

		return 1
	}

	return 0
}

// Key moves by tile or row with arrow keys and reveals the selection.
func (w *Gridview) Key(e *kit.InputEvent) int {
	move := 0

	switch {
	case kit.KeysymIs(e.Keysym, "Left"):
		move = -1
	case kit.KeysymIs(e.Keysym, "Right"):
		move = 1
	case kit.KeysymIs(e.Keysym, "Up"):
		move = -gridCols(w)
	case kit.KeysymIs(e.Keysym, "Down"):
		move = gridCols(w)
	}
	if move != 0 && len(w.Items) != 0 {
		w.SetValue(float64(kit.ClampI(int(w.Value)+move, 0, len(w.Items)-1)))
		r := int(w.Value) / gridCols(w)
		vis := gridVisibleRows(w)
		w.Scroll = min(max(w.Scroll, r-vis+1), r)

		return 1
	}
	if kit.ValueKey(w, e) {
		return 1
	}

	return 0
}

// Draw paints visible tile previews and labels.
func (grid *Gridview) Draw(rd *kit.Renderer) {
	r := kit.NodeRect(grid)
	box := rd.Theme.Box
	rd.WidgetBox(&box, r, grid.Corners, nil)
	rd.ClipPush(grid.X+1, grid.Y+1, grid.W-2, grid.H-2)
	uu := float32(rd.Unit())

	for i := range len(grid.Items) {
		t := gridTile(grid, i)
		if t.Ymax < grid.Y || t.Ymin > grid.Y+grid.H {
			continue
		}
		sel := i == int(grid.Value)
		hot := i == grid.Hot && grid.Hovered()
		st := 0
		if sel {
			st = kit.STSelect
		}
		w := kit.WidgetState(&rd.Theme.ListItem, st)
		if !sel {
			// preview tiles keep a subtle background (BUT_ICON_PREVIEW)
			w.Inner[0], w.Inner[1], w.Inner[2] = rd.Theme.Text[0], rd.Theme.Text[1], rd.Theme.Text[2]
			if hot {
				w.Inner[3] = 28
			} else {
				w.Inner[3] = 11
			}
		}
		rd.WidgetListItemBut(&w, t, 0)
		pad := 0.35 * uu
		pw, ph := float32(t.W())-2*pad, float32(t.H())-2*pad-uu
		if i < len(grid.colors) && grid.colors[i][3] > 0 {
			rd.RoundBox(float32(t.Xmin)+pad, float32(t.Ymin)+pad, pw, ph, 0.2*uu, kit.CnrAll, grid.colors[i])
		} else {
			icon := grid.ItemIconAt(i)
			rd.Icon(icon, float32(t.Xmin)+float32(t.W())*0.5,
				float32(t.Ymin)+pad+ph*0.5, nil, 1, min(pw, ph)*0.6)
		}
		lr := kit.R(t.Xmin, t.Ymax-int(1.15*uu), t.W(), int(uu))
		col := rd.Theme.ListItem.Text
		if sel {
			col = rd.Theme.ListItem.TextSel
		}
		rd.TextIn(lr, grid.Items[i], col, kit.AlignCenter, false)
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
	w.SetValue(float64(kit.ClampI(int(w.Value)-dir, 0, max(0, len(w.Items)-1))))
}

// Activate emits an activation event with the current tile index.
func (w *Gridview) Activate() {
	kit.Emit(w, kit.EvActivate, nil, w.Value, 0)
}

// WidgetInfo exposes the selectable tiles as a list box.
func (w *Gridview) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "gridview", Flags: kit.ClsInteractive | kit.ClsValue, A11yRole: kit.RoleListBox}
}
