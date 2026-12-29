// SPDX-License-Identifier: GPL-3.0-or-later

// Package sidebar groups editor panels behind category tabs.
package sidebar

import (
	"image"
	"image/color"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/text"
)

// Sidebar stacks panels by category beside a strip of tabs.
type Sidebar struct {
	rasm.Base
	rasm.Container

	Content  []rasm.Widget
	OnChange func(index int)
	Current  int
	caption  text.Text
}

// Init binds the sidebar at its final address.
func (n *Sidebar) Init() {
	if n.Widget() != nil {
		return
	}

	rasm.InitBase(n, n.Mixed())
	n.caption.Meta.SetDecorative()

	for _, child := range n.Content {
		n.Add(child)
	}

	n.Content = nil
	rasm.On(n, rasm.Handlers{Change: func(rasm.Widget) {
		if n.OnChange != nil {
			n.OnChange(n.Current)
		}
	}})
}

// ChildCount includes the category caption after the panels.
func (n *Sidebar) ChildCount() int {
	return n.Members().ChildCount() + 1
}

// Child returns a panel or the trailing category caption.
func (n *Sidebar) Child(i int) rasm.Widget {
	if i == n.Members().ChildCount() {
		return &n.caption
	}

	return n.Members().Child(i)
}

// SetCurrent sets the active category index without notifying the change handler.
func (n *Sidebar) SetCurrent(i int) {
	n.Current = i
	n.Relayout()
	n.Invalidate()
}

// Metadata exposes a pane with a current category index.
func (*Sidebar) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "sidebar", A11yRole: a11y.RolePane, Flags: rasm.ClsInteractive}
}

// -- sidebar region ---------------------------------------------------

// sidebarCategories collects child categories in order.
func sidebarCategories(n *Sidebar) []string {
	var out []string

	seen := make(map[string]bool)

	for _, c := range n.ChildBases() {
		if c == &n.caption.Base {
			continue
		}

		cat := sidebarCategory(c)
		if !seen[cat] {
			seen[cat] = true
			out = append(out, cat)
		}
	}

	return out
}

func sidebarActive(n *Sidebar, cats []string) string {
	if len(cats) == 0 {
		return ""
	}

	return cats[scalar.Clamp(n.Current, 0, len(cats)-1)]
}

// sidebarTabsW reserves one unit when there is more than one category.
func sidebarTabsW(rd *rasm.Renderer, n *Sidebar) float32 {
	if len(sidebarCategories(n)) > 1 {
		return rd.LayoutUnit()
	}

	return 0
}

// Pinned panels remain visible across categories.
func inSidebarActive(c *rasm.Base, active string) bool {
	p := rasm.As[*panel.Panel](c)

	return p != nil && p.Pinned || sidebarCategory(c) == active
}

// TabsVisible reports whether the sidebar displays a category strip.
func (n *Sidebar) TabsVisible() bool {
	return n != nil && sidebarTabsW(rasm.RendererOf(n), n) > 0
}

// Layout includes active panels and the category strip.
func (n *Sidebar) Layout(rd *rasm.Renderer, c rasm.Constraints) (width, height float32) {
	l := n.panelLayout(rd)

	return l.Layout(rd, c, n.panels(false)...)
}

// Placed updates visibility for the active category.
func (n *Sidebar) Placed(*rasm.Renderer) {
	n.panels(true)
}

// sidebarTabRects returns tab rectangles from top to bottom.
func sidebarTabRects(rd *rasm.Renderer, n *Sidebar) ([]image.Rectangle, []string) {
	cats := sidebarCategories(n)
	if len(cats) < 2 {
		return nil, nil
	}

	s := rd.Scale()
	px := max(1, int(s+0.5))
	padText := int(scalar.FloorF(6*s+0.5)) + 2*px
	pad := int(scalar.FloorF(4*s + 0.5))
	xmax := n.Box().X + n.Box().W
	y := n.Box().Y + pad

	rects := make([]image.Rectangle, len(cats))
	for i, cat := range cats {
		tw := int(scalar.FloorF(text.PlainWidth(rd, cat) + 0.5))

		rects[i] = image.Rectangle{
			Min: image.Pt(xmax-scalar.IRound(sidebarTabsW(rd, n)), y),
			Max: image.Pt(xmax-3, y+tw+2*padText),
		}

		y += tw + pad + 2*padText
	}

	return rects, cats
}

func sidebarTabAt(rd *rasm.Renderer, n *Sidebar, x, y int) int {
	rects, _ := sidebarTabRects(rd, n)
	for i, r := range rects {
		if x >= r.Min.X && x < r.Max.X && y >= r.Min.Y && y < r.Max.Y {
			return i
		}
	}

	return -1
}

// Hit reserves the tab strip for the sidebar and tests panels in reverse order.
func (n *Sidebar) Hit(x, y int) *rasm.Base {
	if x >= n.Box().X+n.Box().W-scalar.IRound(sidebarTabsW(rasm.RendererOf(n), n)) {
		return &n.Base
	}

	for i := n.ChildCount() - 1; i >= 0; i-- {
		v := n.ChildBase(i)
		if v.Parent() != &n.Base || v == &n.caption.Base {
			continue
		}

		if f := rasm.Hit(v, x, y); f != nil {
			return f
		}
	}

	return &n.Base
}

// Press switches to the clicked category tab.
func (n *Sidebar) Press(e *input.Event) int {
	i := sidebarTabAt(rasm.RendererOf(n), n, e.X, e.Y)
	if i >= 0 && i != n.Current {
		n.SetCurrent(i)
		rasm.Emit(n, rasm.EvChange, nil, float64(i), 0)
	}

	if i >= 0 {
		return 1
	}

	return 0
}

// Wheel cycles categories with Ctrl held when at least two are available.
func (n *Sidebar) Wheel(e *input.Event) int {
	cats := sidebarCategories(n)
	count := len(cats)

	if e.Mods&input.Ctrl == 0 || count < 2 {
		return 0
	}

	d := 1
	if e.Delta > 0 {
		d = count - 1
	}

	n.SetCurrent((n.Current + d) % count)
	rasm.Emit(n, rasm.EvChange, nil, float64(n.Current), 0)

	return 1
}

// Draw paints the sidebar and its category tabs.
func (n *Sidebar) Draw(rd *rasm.Renderer) {
	if !regionOverlaps(&n.Base) { // region overlap: no background over the main region
		rd.Background = rd.Theme.RegionBg
		rd.Fill(float32(rd.Bounds.X), float32(rd.Bounds.Y), float32(rd.Bounds.W), float32(rd.Bounds.H), rd.Background)
	}

	rects, cats := sidebarTabRects(rd, n)
	if len(rects) == 0 {
		return
	}

	tw := scalar.IRound(sidebarTabsW(rd, n))
	rd.Fill(
		float32(rd.Bounds.X+rd.Bounds.W-tw),
		float32(rd.Bounds.Y),
		float32(tw),
		float32(rd.Bounds.H),
		rd.Theme.TabsBg,
	)

	rad := rd.Theme.Tab.Roundness * float32(rd.Unit())
	px := max(1, int(rd.Scale()+0.5))

	for i, r := range rects {
		r = r.Add(rd.Offset())

		active := i == scalar.Clamp(n.Current, 0, len(rects)-1)
		style := rd.Theme.Tab

		if active {
			style.Inner, style.Outline, style.Text = style.InnerSel, style.OutlineSel, style.TextSel
		}

		style = rd.ItemState(i, style, scalar.Btoi(active)*rasm.STSelect)

		fill, line := colors.RGBA(style.Inner), colors.RGBA(style.Outline)
		x, y, w, h := r.Min.X, r.Min.Y, r.Dx(), r.Dy()
		rd.R.WidgetBase(&gpu.WidgetBase{
			Rect: [4]float32{float32(x), float32(y), float32(w), float32(h)},
			Rad:  rad, Radi: rad, Corners: rasm.CnrTR | rasm.CnrBR,
			Inner1: fill, Inner2: fill, Outline: fill, Pixelsize: 1,
		})
		rd.R.WidgetBase(&gpu.WidgetBase{
			Rect: [4]float32{float32(x), float32(y), float32(w), float32(h)},
			Rad:  rad, Radi: rad - 1, Corners: rasm.CnrTR | rasm.CnrBR,
			Outline: line, Pixelsize: 1,
		})
		// disguise the outline on the panel side to join the tab to the panel
		rd.FillF(float32(x), float32(y+px), float32(px), float32(h-2*px), fill)

		vOfs := int(scalar.FloorF(float32(r.Max.X-r.Min.X)*0.5 + 0.5))
		sizeOfs := int(scalar.FloorF(rd.FontSize()*0.35 + 0.5))
		padText := int(scalar.FloorF(6*rd.Scale()+0.5)) + 2*px
		black := color.NRGBA{0, 0, 0, 128}
		bx := float32(x + vOfs - sizeOfs)
		by := float32(y + padText)
		n.caption.PaintRotated(rd, bx-1, by, cats[i], black)
		n.caption.PaintRotated(rd, bx, by, cats[i], style.Text)
	}
}

func sidebarCategory(w *rasm.Base) string {
	if c, ok := w.Widget().(interface{ SidebarCategory() string }); ok {
		return c.SidebarCategory()
	}

	return ""
}

func regionOverlaps(n *rasm.Base) bool {
	if n.Parent() == nil {
		return false
	}

	a, ok := n.ParentWidget().(interface{ RegionOverlaps(child *rasm.Base) bool })

	return ok && a.RegionOverlaps(n)
}

func (n *Sidebar) panels(place bool) []*rasm.Base {
	active := sidebarActive(n, sidebarCategories(n))

	var children []*rasm.Base

	for _, c := range n.ChildBases() {
		if c == &n.caption.Base {
			continue
		}

		shown := inSidebarActive(c, active)
		if place {
			c.SetLayoutVisible(shown)
		}

		if shown {
			children = append(children, c)
		}
	}

	return children
}

func (n *Sidebar) panelLayout(rd *rasm.Renderer) flex.Layouter {
	mx, my := rd.LayoutPad(), 0.1*rd.LayoutUnit()

	return flex.Layouter{
		Direction: flex.Column,
		GapUnits:  0.1,
		Insets:    flex.Insets{Left: mx, Right: mx + sidebarTabsW(rd, n), Top: my, Bottom: my},
	}
}
