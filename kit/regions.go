// Editor regions: the sidebar (N-panel) and the area header with its
// category tabs. Faithful port of kit/intern/kit_regions.c (Blender's
// panel_category_tabs_draw_all and ED_region_header_layout).
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"sync"

	"github.com/emad-elsaid/bui-go/gpu"
)

// maxCategories is MAX_CATEGORIES.
const maxCategories = 32

// -- rotated text (BLF_ROTATION: tab labels) ---------------------------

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

var (
	rotCache   = map[rotKey]*rotEntry{}
	rotCacheMu sync.Mutex
)

// rotHash folds the text, size and color into a cache key (rot_hash).
func rotHash(s string, size float32, c [4]uint8) rotKey {
	h := uint64(1469598103934665603)
	for i := 0; i < len(s); i++ {
		h = (h ^ uint64(s[i])) * 1099511628211
	}
	for i := 0; i < len(settingsNow().fontFamily); i++ {
		h = (h ^ uint64(settingsNow().fontFamily[i])) * 1099511628211
	}
	h = (h ^ uint64(size*64)) * 1099511628211
	rgb := uint32(c[0])<<16 | uint32(c[1])<<8 | uint32(c[2])
	h = (h ^ uint64(rgb)) * 1099511628211
	return rotKey{s, size, uint32(h&0xffffffff) ^ uint32(h>>32)}
}

// textRotated draws a string rotated a quarter turn clockwise (text_rotated).
func (rd *Renderer) textRotated(bx, by float32, s string, color [4]uint8) {
	size := rd.FontSize()
	key := rotHash(s, size, color)
	gen := gpu.TextGeneration()
	rotCacheMu.Lock()
	e := rotCache[key]
	rotCacheMu.Unlock()
	if e == nil || e.gen != gen {
		run, _ := gpu.PrepareText(settingsNow().fontFamily, 0, size, s)
		mask, mw, mh, ox, ascent, ok := run.Mask()
		if !ok {
			return
		}
		img := &gpu.Pixmap{W: mh, H: mw, Format: gpu.PixmapARGB,
			PX: make([]uint32, mh*mw)}
		rgb := uint32(color[0])<<16 | uint32(color[1])<<8 | uint32(color[2])
		for my := 0; my < mh; my++ {
			for mx := 0; mx < mw; mx++ {
				m := uint32(mask[my*mw+mx])
				img.PX[mx*mh+(mh-1-my)] = m<<24 | ((rgb>>16)*m/255)<<16 |
					(((rgb >> 8) & 0xFF) * m / 255 << 8) | ((rgb & 0xFF) * m / 255)
			}
		}
		if len(rotCache) >= 64 {
			rotCache = map[rotKey]*rotEntry{}
		}
		e = &rotEntry{gen: gen, img: img, ox: ox, ascent: ascent}
		rotCacheMu.Lock()
		rotCache[key] = e
		rotCacheMu.Unlock()
	}
	w, h := float32(e.img.W), float32(e.img.H)
	x0 := FloorF(bx+0.5) + float32(e.ascent) - w
	y0 := FloorF(by+0.5) - float32(e.ox)
	rd.R.DrawImage(x0, y0, w, h, e.img, nil, float32(color[3])/255, 0)
}

// -- sidebar region ---------------------------------------------------

// sidebarCategories collects each child's category in order (sidebar_categories).
func sidebarCategories(n *Node) []string {
	out := make([]string, 0, maxCategories)
	for _, c := range n.Kids {
		cat := c.Category
		seen := false
		for _, k := range out {
			if k == cat {
				seen = true
				break
			}
		}
		if !seen && len(out) < maxCategories {
			out = append(out, cat)
		}
	}
	return out
}

// sidebarActive is sidebar_active.
func sidebarActive(n *Node, cats []string) string {
	if len(cats) == 0 {
		return ""
	}
	return cats[ClampI(n.Current, 0, len(cats)-1)]
}

// sidebarTabsW is sidebar_tabs_w: one unit when there is more than one category.
func sidebarTabsW(n *Node) int {
	if len(sidebarCategories(n)) > 1 {
		return Unit()
	}
	return 0
}

// inSidebarActive is in_active: a pinned panel shows whichever category is active.
func inSidebarActive(c *Node, active string) bool {
	return c.Flags&NFPinned != 0 || c.Category == active
}

// SidebarTabsVisible is bk_sidebar_tabs_visible.
func SidebarTabsVisible(n *Node) bool {
	return n.Has(CapSidebar) && sidebarTabsW(n) > 0
}

func (rd *Renderer) sidebarMeasure(n *Node) (int, int) {
	cats := sidebarCategories(n)
	active := sidebarActive(n, cats)
	mx, my := IRound(0.4*float32(Unit())), IRound(0.1*float32(Unit()))
	w, h := 0, my
	for _, c := range n.Kids {
		if inSidebarActive(c, active) {
			cw, ch := Natural(c, rd)
			w = max(w, cw)
			h += ch + my
		}
	}
	return w + 2*mx + sidebarTabsW(n), h
}

func (rd *Renderer) sidebarArrange(n *Node) {
	cats := sidebarCategories(n)
	active := sidebarActive(n, cats)
	mx, my := IRound(0.4*float32(Unit())), IRound(0.1*float32(Unit()))
	x0 := n.X + mx
	w := n.W - 2*mx - sidebarTabsW(n)
	y := n.Y + my
	for _, c := range n.Kids {
		if !inSidebarActive(c, active) {
			c.Flags &^= NFVisible
			continue
		}
		c.Flags |= NFVisible
		_, ch := Natural(c, rd)
		Arrange(c, x0, y, w, ch, rd)
		y += ch + my
	}
}

// sidebarTabRects is sidebar_tab_rects: the tab rectangles, top to bottom.
func (rd *Renderer) sidebarTabRects(n *Node) ([]Rect, []string) {
	cats := sidebarCategories(n)
	if len(cats) < 2 {
		return nil, nil
	}
	s := settingsNow().scale
	px := max(1, int(s+0.5))
	padText := int(FloorF(6*s+0.5)) + 2*px
	pad := int(FloorF(4*s + 0.5))
	xmax := n.X + n.W
	y := n.Y + pad
	rects := make([]Rect, len(cats))
	for i, cat := range cats {
		tw := int(FloorF(rd.TextWidth(cat, false) + 0.5))
		rects[i] = Rect{
			Xmin: xmax - sidebarTabsW(n),
			Xmax: xmax - 3,
			Ymin: y,
			Ymax: y + tw + 2*padText,
		}
		y += tw + pad + 2*padText
	}
	return rects, cats
}

func (rd *Renderer) sidebarTabAt(n *Node, x, y int) int {
	rects, _ := rd.sidebarTabRects(n)
	for i, r := range rects {
		if x >= r.Xmin && x < r.Xmax && y >= r.Ymin && y < r.Ymax {
			return i
		}
	}
	return -1
}

func sidebarHit(n *Node, x, y int) *Node {
	if x >= n.X+n.W-sidebarTabsW(n) {
		return n
	}
	for i := len(n.Kids) - 1; i >= 0; i-- {
		if f := Hit(n.Kids[i], x, y); f != nil {
			return f
		}
	}
	return n
}

func sidebarPress(n *Node, e *InputEvent) int {
	i := RendererOf(n).sidebarTabAt(n, e.X, e.Y)
	if i >= 0 && i != n.Current {
		n.Current = i
		Relayout(n)
		Invalidate(n)
		Emit(n, EvChange, nil, float64(i), 0)
	}
	if i >= 0 {
		return 1
	}
	return 0
}

func sidebarWheel(n *Node, e *InputEvent) int {
	cats := sidebarCategories(n)
	count := len(cats)
	if e.Mods&Ctrl == 0 || count < 2 {
		return 0
	}
	d := 1
	if e.Delta > 0 {
		d = count - 1
	}
	n.Current = (n.Current + d) % count
	Relayout(n)
	Invalidate(n)
	Emit(n, EvChange, nil, float64(n.Current), 0)
	return 1
}

func (rd *Renderer) sidebarDraw(n *Node) {
	if !regionOverlaps(n) { // region overlap: no background over the main region
		rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Theme.RegionBg)
	}
	rects, cats := rd.sidebarTabRects(n)
	if len(rects) == 0 {
		return
	}
	tw := sidebarTabsW(n)
	rd.Fill(float32(n.X+n.W-tw), float32(n.Y), float32(tw), float32(n.H), rd.Theme.TabsBg)
	rad := rd.Theme.Tab.Roundness * float32(Unit())
	px := max(1, int(settingsNow().scale+0.5))
	for i, r := range rects {
		active := i == ClampI(n.Current, 0, len(rects)-1)
		fill := RGBA(rd.Theme.Tab.Inner)
		line := RGBA(rd.Theme.Tab.Outline)
		if active {
			fill = RGBA(rd.Theme.Tab.InnerSel)
			line = RGBA(rd.Theme.Tab.OutlineSel)
		}
		x, y, w, h := r.Xmin, r.Ymin, r.W(), r.H()
		rd.R.WidgetBase(&gpu.WidgetBase{
			Rect: [4]float32{float32(x), float32(y), float32(w), float32(h)},
			Rad:  rad, Radi: rad, Corners: CnrTR | CnrBR,
			Inner1: fill, Inner2: fill, Outline: fill, Pixelsize: 1,
		})
		rd.R.WidgetBase(&gpu.WidgetBase{
			Rect: [4]float32{float32(x), float32(y), float32(w), float32(h)},
			Rad:  rad, Radi: rad - 1, Corners: CnrTR | CnrBR,
			Outline: line, Pixelsize: 1,
		})
		// disguise the outline on the panel side to join the tab to the panel
		rd.FillF(float32(x), float32(y+px), float32(px), float32(h-2*px), fill)
		vOfs := int(FloorF(float32(r.Xmax-r.Xmin)*0.5 + 0.5))
		sizeOfs := int(FloorF(rd.FontSize()*0.35 + 0.5))
		padText := int(FloorF(6*settingsNow().scale+0.5)) + 2*px
		black := [4]uint8{0, 0, 0, 128}
		bx := float32(x + vOfs - sizeOfs)
		by := float32(y + padText)
		rd.textRotated(bx-1, by, cats[i], black)
		if active {
			rd.textRotated(bx, by, cats[i], rd.Theme.Tab.TextSel)
		} else {
			rd.textRotated(bx, by, cats[i], rd.Theme.Tab.Text)
		}
	}
}

var sidebarClass *Class

// -- area header (ED_region_header_layout) ----------------------------

// headerH is HEADERY: 20 + HEADER_PADDING_Y (6), scaled.
// HeaderH is the scaled header band height.
func HeaderH() int { return IRound(26 * settingsNow().scale) }

func isHeaderSpacer(c *Node) bool {
	return c.Has(CapSeparator) && c.Weight > 0
}

func (rd *Renderer) areaheaderMeasure(n *Node) (int, int) {
	gap := IRound(0.2 * float32(Unit()))
	w := IRound(8*settingsNow().scale) * 2
	for _, c := range n.Kids {
		if c.Visible() && !isHeaderSpacer(c) {
			cw := NaturalW(c, rd)
			w += cw + gap
		}
	}
	return w, HeaderH()
}

// areaheaderArrange places items from UI_HEADER_OFFSET, left to right;
// spacers (layout.separator_spacer) share the spare width.
func (rd *Renderer) areaheaderArrange(n *Node) {
	gap, ofs := IRound(0.2*float32(Unit())), IRound(8*settingsNow().scale)
	used, spacers := 0, 0
	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		if isHeaderSpacer(c) {
			spacers++
			continue
		}
		cw := NaturalW(c, rd)
		used += cw + gap
	}
	spare := max(0, n.W-2*ofs-used)
	y := n.Y + (n.H-Unit())/2
	x := n.X + ofs
	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		if isHeaderSpacer(c) {
			sw := 0
			if spacers > 0 {
				sw = spare / spacers
			}
			Arrange(c, x, y, sw, Unit(), rd)
			x += sw
			continue
		}
		cw := NaturalW(c, rd)
		Arrange(c, x, y, cw, Unit(), rd)
		x += cw + gap
	}
}

func (rd *Renderer) areaheaderDraw(n *Node) {
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Theme.AreaHeader)
}

var areaheaderClass *Class

// sidebarBehaviour is the sidebar class.
type sidebarBehaviour struct{}

func (sidebarBehaviour) ClassName() string { return "sidebar" }
func (sidebarBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.sidebarMeasure(n)
}
func (sidebarBehaviour) Arrange(rd *Renderer, n *Node)    { rd.sidebarArrange(n) }
func (sidebarBehaviour) Draw(rd *Renderer, n *Node)       { rd.sidebarDraw(n) }
func (sidebarBehaviour) Hit(n *Node, x, y int) *Node      { return sidebarHit(n, x, y) }
func (sidebarBehaviour) Press(n *Node, e *InputEvent) int { return sidebarPress(n, e) }
func (sidebarBehaviour) Wheel(n *Node, e *InputEvent) int { return sidebarWheel(n, e) }

// areaheaderBehaviour is the area header class.
type areaheaderBehaviour struct{}

func (areaheaderBehaviour) ClassName() string { return "areaheader" }
func (areaheaderBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.areaheaderMeasure(n)
}
func (areaheaderBehaviour) Arrange(rd *Renderer, n *Node) { rd.areaheaderArrange(n) }
func (areaheaderBehaviour) Draw(rd *Renderer, n *Node)    { rd.areaheaderDraw(n) }

func init() {
	sidebarClass = NewClass(sidebarBehaviour{}, ClassMeta{A11yRole: RolePane, Flags: ClsInteractive, Caps: CapSidebar})
	areaheaderClass = NewClass(areaheaderBehaviour{}, ClassMeta{A11yRole: RoleToolbar, Caps: CapAreaHeader})
	RegisterClass(sidebarClass)
	RegisterClass(areaheaderClass)
}
