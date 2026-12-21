// SPDX-License-Identifier: GPL-3.0-or-later

// Package sidebar groups editor panels behind category tabs.
package sidebar

import (
	"slices"
	"sync"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/panel"
)

// Sidebar stacks panels by category beside a strip of tabs.
type Sidebar struct {
	rasm.Base
	rasm.Selection
}

// New groups panels by category and selects the initial tab.
func New(o Opt, children ...rasm.Widget) *Sidebar {
	w := &Sidebar{}
	rasm.InitBase(w, &w.Selection)
	o.Apply(w)

	for _, p := range children {
		w.Add(p)
	}

	if o.Current != 0 {
		w.SetCurrent(o.Current)
	}

	if o.OnChange != nil {
		cb := o.OnChange

		rasm.On(w, rasm.Handlers{Change: func(source rasm.Widget) { cb(rasm.As[*Sidebar](source).Current) }})
	}

	return w
}

// WidgetInfo exposes a pane with a current category index.
func (*Sidebar) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "sidebar", A11yRole: rasm.RolePane, Flags: rasm.ClsInteractive, Caps: rasm.CapCurrent}
}

type rotKey struct {
	text string
	size float32
	rgb  uint32
}

type rotEntry struct {
	gen    uint
	img    *gpu.Pixmap
	ox     int
	ascent int
}

// shared: sidebars reuse rotated label rasters for matching text and style.
var (
	rotCache   = map[rotKey]*rotEntry{}
	rotCacheMu sync.Mutex
)

// rotHash combines the text, size and color into a cache key.
func rotHash(s, family string, size float32, c [4]uint8) rotKey {
	h := uint64(1469598103934665603)
	for i := range len(s) {
		h = (h ^ uint64(s[i])) * 1099511628211
	}

	for i := range len(family) {
		h = (h ^ uint64(family[i])) * 1099511628211
	}

	h = (h ^ uint64(size*64)) * 1099511628211
	h = (h ^ uint64(rasm.TextMode())) * 1099511628211

	rgb := uint32(c[0])<<16 | uint32(c[1])<<8 | uint32(c[2])

	h = (h ^ uint64(rgb)) * 1099511628211

	return rotKey{s, size, uint32(h&0xffffffff) ^ uint32(h>>32)}
}

// rotCachePut stores an entry, dropping the whole cache first when it is full.
func rotCachePut(key rotKey, e *rotEntry) {
	rotCacheMu.Lock()
	defer rotCacheMu.Unlock()

	if len(rotCache) >= 64 {
		rotCache = map[rotKey]*rotEntry{}
	}

	rotCache[key] = e
}

// textRotated draws text a quarter turn clockwise.
func textRotated(rd *rasm.Renderer, bx, by float32, s string, color [4]uint8) {
	size := rd.FontSize()
	key := rotHash(s, rd.FontFamily(), size, color)
	gen := gpu.TextGeneration()

	rotCacheMu.Lock()

	e := rotCache[key]
	rotCacheMu.Unlock()

	if e == nil || e.gen != gen {
		run, _ := gpu.PrepareText(rd.FontFamily(), int(rasm.TextMode()&^gpu.TextLCD), size, s)
		mask, mw, mh, ox, ascent, ok := run.Mask()

		if !ok {
			return
		}

		img := &gpu.Pixmap{
			W: mh, H: mw, Format: gpu.PixmapARGB,
			PX: make([]uint32, mh*mw),
		}
		rgb := uint32(color[0])<<16 | uint32(color[1])<<8 | uint32(color[2])

		for my := range mh {
			for mx := range mw {
				m := uint32(mask[my*mw+mx])

				img.PX[mx*mh+(mh-1-my)] = m<<24 | ((rgb>>16)*m/255)<<16 |
					(((rgb >> 8) & 0xFF) * m / 255 << 8) | ((rgb & 0xFF) * m / 255)
			}
		}

		e = &rotEntry{gen: gen, img: img, ox: ox, ascent: ascent}
		rotCachePut(key, e)
	}

	w, h := float32(e.img.W), float32(e.img.H)
	x0 := rasm.FloorF(bx+0.5) + float32(e.ascent) - w
	y0 := rasm.FloorF(by+0.5) - float32(e.ox)
	rd.R.DrawImage(x0, y0, w, h, e.img, nil, float32(color[3])/255, 0)
}

// -- sidebar region ---------------------------------------------------

// sidebarCategories collects child categories in order.
func sidebarCategories(n *Sidebar) []string {
	var out []string

	seen := make(map[string]bool)

	for _, c := range n.Kids {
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

	return cats[rasm.ClampI(n.Current, 0, len(cats)-1)]
}

// sidebarTabsW reserves one unit when there is more than one category.
func sidebarTabsW(rd *rasm.Renderer, n *Sidebar) int {
	if len(sidebarCategories(n)) > 1 {
		return rd.Unit()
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

// Measure sizes the active panels with margins and room for category tabs.
func (n *Sidebar) Measure(rd *rasm.Renderer) (int, int) {
	cats := sidebarCategories(n)
	active := sidebarActive(n, cats)
	mx, my := rasm.IRound(0.4*float32(rd.Unit())), rasm.IRound(0.1*float32(rd.Unit()))
	w, h := 0, my

	for _, c := range n.Kids {
		if inSidebarActive(c, active) {
			cw, ch := rasm.Natural(c, rd)

			w = max(w, cw)

			h += ch + my
		}
	}

	return w + 2*mx + sidebarTabsW(rd, n), h
}

// Arrange stacks active panels and hides those in other categories.
func (n *Sidebar) Arrange(rd *rasm.Renderer) {
	cats := sidebarCategories(n)
	active := sidebarActive(n, cats)
	mx, my := rasm.IRound(0.4*float32(rd.Unit())), rasm.IRound(0.1*float32(rd.Unit()))
	x0 := n.X + mx
	w := n.W - 2*mx - sidebarTabsW(rd, n)

	y := n.Y + my
	for _, c := range n.Kids {
		shown := inSidebarActive(c, active)
		c.SetLayoutVisible(shown)

		if !shown {
			continue
		}

		_, ch := rasm.Natural(c, rd)
		rasm.Arrange(c, x0, y, w, ch, rd)

		y += ch + my
	}
}

// sidebarTabRects returns tab rectangles from top to bottom.
func sidebarTabRects(rd *rasm.Renderer, n *Sidebar) ([]rasm.Rect, []string) {
	cats := sidebarCategories(n)
	if len(cats) < 2 {
		return nil, nil
	}

	s := rd.Scale()
	px := max(1, int(s+0.5))
	padText := int(rasm.FloorF(6*s+0.5)) + 2*px
	pad := int(rasm.FloorF(4*s + 0.5))
	xmax := n.X + n.W
	y := n.Y + pad

	rects := make([]rasm.Rect, len(cats))
	for i, cat := range cats {
		tw := int(rasm.FloorF(rd.TextWidth(cat, false) + 0.5))

		rects[i] = rasm.Rect{
			Xmin: xmax - sidebarTabsW(rd, n),
			Xmax: xmax - 3,
			Ymin: y,
			Ymax: y + tw + 2*padText,
		}

		y += tw + pad + 2*padText
	}

	return rects, cats
}

func sidebarTabAt(rd *rasm.Renderer, n *Sidebar, x, y int) int {
	rects, _ := sidebarTabRects(rd, n)
	for i, r := range rects {
		if x >= r.Xmin && x < r.Xmax && y >= r.Ymin && y < r.Ymax {
			return i
		}
	}

	return -1
}

// Hit reserves the tab strip for the sidebar and tests panels in reverse order.
func (n *Sidebar) Hit(x, y int) *rasm.Base {
	if x >= n.X+n.W-sidebarTabsW(rasm.RendererOf(n), n) {
		return &n.Base
	}

	for _, v := range slices.Backward(n.Kids) {
		if f := rasm.Hit(v, x, y); f != nil {
			return f
		}
	}

	return &n.Base
}

// Press switches to the clicked category tab.
func (n *Sidebar) Press(e *rasm.InputEvent) int {
	i := sidebarTabAt(rasm.RendererOf(n), n, e.X, e.Y)
	if i >= 0 && i != n.Current {
		n.Current = i
		rasm.Relayout(n)
		rasm.Invalidate(n)
		rasm.Emit(n, rasm.EvChange, nil, float64(i), 0)
	}

	if i >= 0 {
		return 1
	}

	return 0
}

// Wheel cycles categories with Ctrl held when at least two are available.
func (n *Sidebar) Wheel(e *rasm.InputEvent) int {
	cats := sidebarCategories(n)
	count := len(cats)

	if e.Mods&rasm.Ctrl == 0 || count < 2 {
		return 0
	}

	d := 1
	if e.Delta > 0 {
		d = count - 1
	}

	n.Current = (n.Current + d) % count
	rasm.Relayout(n)
	rasm.Invalidate(n)
	rasm.Emit(n, rasm.EvChange, nil, float64(n.Current), 0)

	return 1
}

// Draw paints the sidebar and its category tabs.
func (n *Sidebar) Draw(rd *rasm.Renderer) {
	if !regionOverlaps(&n.Base) { // region overlap: no background over the main region
		rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Theme.RegionBg)
	}

	rects, cats := sidebarTabRects(rd, n)
	if len(rects) == 0 {
		return
	}

	tw := sidebarTabsW(rd, n)
	rd.Fill(float32(n.X+n.W-tw), float32(n.Y), float32(tw), float32(n.H), rd.Theme.TabsBg)

	rad := rd.Theme.Tab.Roundness * float32(rd.Unit())
	px := max(1, int(rd.Scale()+0.5))

	for i, r := range rects {
		active := i == rasm.ClampI(n.Current, 0, len(rects)-1)
		style := rd.Theme.Tab

		if active {
			style.Inner, style.Outline, style.Text = style.InnerSel, style.OutlineSel, style.TextSel
		}

		style = rd.ItemState(i, style, rasm.Btoi(active)*rasm.STSelect)

		fill, line := rasm.RGBA(style.Inner), rasm.RGBA(style.Outline)
		x, y, w, h := r.Xmin, r.Ymin, r.W(), r.H()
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

		vOfs := int(rasm.FloorF(float32(r.Xmax-r.Xmin)*0.5 + 0.5))
		sizeOfs := int(rasm.FloorF(rd.FontSize()*0.35 + 0.5))
		padText := int(rasm.FloorF(6*rd.Scale()+0.5)) + 2*px
		black := [4]uint8{0, 0, 0, 128}
		bx := float32(x + vOfs - sizeOfs)
		by := float32(y + padText)
		textRotated(rd, bx-1, by, cats[i], black)
		textRotated(rd, bx, by, cats[i], style.Text)
	}
}

func sidebarCategory(w *rasm.Base) string {
	if c, ok := w.Widget.(interface{ SidebarCategory() string }); ok {
		return c.SidebarCategory()
	}

	return ""
}

func regionOverlaps(n *rasm.Base) bool {
	if n.Parent == nil {
		return false
	}

	a, ok := n.Parent.Widget.(interface{ RegionOverlaps(*rasm.Base) bool })

	return ok && a.RegionOverlaps(n)
}
