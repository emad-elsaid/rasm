// Editor regions: the sidebar (N-panel) and the area header with its
// category tabs. Faithful port of kit/intern/kit_regions.c (Blender's
// panel_category_tabs_draw_all and ED_region_header_layout).
//
// SPDX-License-Identifier: GPL-3.0-or-later

package screen

import (
	"slices"
	"sync"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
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
	for i := range len(s) {
		h = (h ^ uint64(s[i])) * 1099511628211
	}

	for i := range len(kit.FontFamily()) {
		h = (h ^ uint64(kit.FontFamily()[i])) * 1099511628211
	}
	h = (h ^ uint64(size*64)) * 1099511628211
	h = (h ^ uint64(kit.TextMode())) * 1099511628211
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

// textRotated draws a string rotated a quarter turn clockwise (text_rotated).
func textRotated(rd *kit.Renderer, bx, by float32, s string, color [4]uint8) {
	size := rd.FontSize()
	key := rotHash(s, size, color)
	gen := gpu.TextGeneration()
	rotCacheMu.Lock()
	e := rotCache[key]
	rotCacheMu.Unlock()
	if e == nil || e.gen != gen {
		run, _ := gpu.PrepareText(kit.FontFamily(), int(kit.TextMode()&^gpu.TextLCD), size, s)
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
	x0 := kit.FloorF(bx+0.5) + float32(e.ascent) - w
	y0 := kit.FloorF(by+0.5) - float32(e.ox)
	rd.R.DrawImage(x0, y0, w, h, e.img, nil, float32(color[3])/255, 0)
}

// -- sidebar region ---------------------------------------------------

// sidebarCategories collects each child's category in order (sidebar_categories).
func sidebarCategories(n *kit.Node) []string {
	out := make([]string, 0, maxCategories)

	for _, c := range n.Kids {
		cat := c.Category
		seen := slices.Contains(out, cat)
		if !seen && len(out) < maxCategories {
			out = append(out, cat)
		}
	}

	return out
}

// sidebarActive is sidebar_active.
func sidebarActive(n *kit.Node, cats []string) string {
	if len(cats) == 0 {
		return ""
	}

	return cats[kit.ClampI(n.Current, 0, len(cats)-1)]
}

// sidebarTabsW is sidebar_tabs_w: one unit when there is more than one category.
func sidebarTabsW(rd *kit.Renderer, n *kit.Node) int {
	if len(sidebarCategories(n)) > 1 {
		return rd.Unit()
	}

	return 0
}

// inSidebarActive is in_active: a pinned panel shows whichever category is active.
func inSidebarActive(c *kit.Node, active string) bool {
	return c.Flags&kit.NFPinned != 0 || c.Category == active
}

// SidebarTabsVisible is bk_sidebar_tabs_visible.
func SidebarTabsVisible(n *kit.Node) bool {
	return kit.Is[*Sidebar](n) && sidebarTabsW(kit.RendererOf(n), n) > 0
}

// Measure sizes the active panels with margins and room for category tabs.
func (widget *Sidebar) Measure(rd *kit.Renderer) (int, int) {
	n := widget.BaseWidget()
	cats := sidebarCategories(n)
	active := sidebarActive(n, cats)
	mx, my := kit.IRound(0.4*float32(rd.Unit())), kit.IRound(0.1*float32(rd.Unit()))
	w, h := 0, my

	for _, c := range n.Kids {
		if inSidebarActive(c, active) {
			cw, ch := kit.Natural(c, rd)
			w = max(w, cw)
			h += ch + my
		}
	}

	return w + 2*mx + sidebarTabsW(rd, n), h
}

// Arrange stacks active panels and hides those in other categories.
func (s *Sidebar) Arrange(rd *kit.Renderer) {
	n := s.BaseWidget()
	cats := sidebarCategories(n)
	active := sidebarActive(n, cats)
	mx, my := kit.IRound(0.4*float32(rd.Unit())), kit.IRound(0.1*float32(rd.Unit()))
	x0 := n.X + mx
	w := n.W - 2*mx - sidebarTabsW(rd, n)

	y := n.Y + my
	for _, c := range n.Kids {
		if !inSidebarActive(c, active) {
			c.Flags &^= kit.NFVisible
			continue
		}
		c.Flags |= kit.NFVisible
		_, ch := kit.Natural(c, rd)
		kit.Arrange(c, x0, y, w, ch, rd)
		y += ch + my
	}
}

// sidebarTabRects is sidebar_tab_rects: the tab rectangles, top to bottom.
func sidebarTabRects(rd *kit.Renderer, n *kit.Node) ([]kit.Rect, []string) {
	cats := sidebarCategories(n)
	if len(cats) < 2 {
		return nil, nil
	}
	s := rd.Scale()
	px := max(1, int(s+0.5))
	padText := int(kit.FloorF(6*s+0.5)) + 2*px
	pad := int(kit.FloorF(4*s + 0.5))
	xmax := n.X + n.W
	y := n.Y + pad

	rects := make([]kit.Rect, len(cats))
	for i, cat := range cats {
		tw := int(kit.FloorF(rd.TextWidth(cat, false) + 0.5))
		rects[i] = kit.Rect{
			Xmin: xmax - sidebarTabsW(rd, n),
			Xmax: xmax - 3,
			Ymin: y,
			Ymax: y + tw + 2*padText,
		}
		y += tw + pad + 2*padText
	}

	return rects, cats
}

func sidebarTabAt(rd *kit.Renderer, n *kit.Node, x, y int) int {
	rects, _ := sidebarTabRects(rd, n)
	for i, r := range rects {
		if x >= r.Xmin && x < r.Xmax && y >= r.Ymin && y < r.Ymax {
			return i
		}
	}

	return -1
}

// Hit reserves the tab strip for the sidebar and tests panels in reverse order.
func (s *Sidebar) Hit(x, y int) *kit.Node {
	n := s.BaseWidget()
	if x >= n.X+n.W-sidebarTabsW(kit.RendererOf(n), n) {
		return n
	}

	for _, v := range slices.Backward(n.Kids) {
		if f := kit.Hit(v, x, y); f != nil {
			return f
		}
	}

	return n
}

func sidebarPress(n *kit.Node, e *kit.InputEvent) int {
	i := sidebarTabAt(kit.RendererOf(n), n, e.X, e.Y)
	if i >= 0 && i != n.Current {
		n.Current = i
		kit.Relayout(n)
		kit.Invalidate(n)
		kit.Emit(n, kit.EvChange, nil, float64(i), 0)
	}
	if i >= 0 {
		return 1
	}

	return 0
}

func sidebarWheel(n *kit.Node, e *kit.InputEvent) int {
	cats := sidebarCategories(n)
	count := len(cats)
	if e.Mods&kit.Ctrl == 0 || count < 2 {
		return 0
	}
	d := 1
	if e.Delta > 0 {
		d = count - 1
	}
	n.Current = (n.Current + d) % count
	kit.Relayout(n)
	kit.Invalidate(n)
	kit.Emit(n, kit.EvChange, nil, float64(n.Current), 0)

	return 1
}

// Draw paints the sidebar and its category tabs.
func (s *Sidebar) Draw(rd *kit.Renderer) {
	n := s.BaseWidget()
	if !regionOverlaps(n) { // region overlap: no background over the main region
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
		active := i == kit.ClampI(n.Current, 0, len(rects)-1)
		fill := kit.RGBA(rd.Theme.Tab.Inner)
		line := kit.RGBA(rd.Theme.Tab.Outline)
		if active {
			fill = kit.RGBA(rd.Theme.Tab.InnerSel)
			line = kit.RGBA(rd.Theme.Tab.OutlineSel)
		}
		x, y, w, h := r.Xmin, r.Ymin, r.W(), r.H()
		rd.R.WidgetBase(&gpu.WidgetBase{
			Rect: [4]float32{float32(x), float32(y), float32(w), float32(h)},
			Rad:  rad, Radi: rad, Corners: kit.CnrTR | kit.CnrBR,
			Inner1: fill, Inner2: fill, Outline: fill, Pixelsize: 1,
		})
		rd.R.WidgetBase(&gpu.WidgetBase{
			Rect: [4]float32{float32(x), float32(y), float32(w), float32(h)},
			Rad:  rad, Radi: rad - 1, Corners: kit.CnrTR | kit.CnrBR,
			Outline: line, Pixelsize: 1,
		})
		// disguise the outline on the panel side to join the tab to the panel
		rd.FillF(float32(x), float32(y+px), float32(px), float32(h-2*px), fill)
		vOfs := int(kit.FloorF(float32(r.Xmax-r.Xmin)*0.5 + 0.5))
		sizeOfs := int(kit.FloorF(rd.FontSize()*0.35 + 0.5))
		padText := int(kit.FloorF(6*rd.Scale()+0.5)) + 2*px
		black := [4]uint8{0, 0, 0, 128}
		bx := float32(x + vOfs - sizeOfs)
		by := float32(y + padText)
		textRotated(rd, bx-1, by, cats[i], black)
		if active {
			textRotated(rd, bx, by, cats[i], rd.Theme.Tab.TextSel)
		} else {
			textRotated(rd, bx, by, cats[i], rd.Theme.Tab.Text)
		}
	}
}

// Sidebar stacks panels by category beside a strip of tabs.
type Sidebar struct{ kit.Base }

// Press switches to the clicked category tab.
func (widget *Sidebar) Press(e *kit.InputEvent) int {
	n := widget.BaseWidget()

	return sidebarPress(n, e)
}

// Wheel cycles categories with Ctrl held when at least two are available.
func (widget *Sidebar) Wheel(e *kit.InputEvent) int {
	n := widget.BaseWidget()

	return sidebarWheel(n, e)
}

// WidgetInfo exposes a pane with a current category index.
func (*Sidebar) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "sidebar", A11yRole: kit.RolePane, Flags: kit.ClsInteractive, Caps: kit.CapCurrent}
}

// -- area header (ED_region_header_layout) ----------------------------

// HeaderH returns the default renderer’s scaled 26-pixel header height.
func HeaderH() int {
	return scaledHeaderHeight(kit.RendererOf(nil))
}

func scaledHeaderHeight(rd *kit.Renderer) int {
	return kit.IRound(26 * rd.Scale())
}

func isHeaderSpacer(c *kit.Node) bool {
	return kit.Is[*kit.Separator](c) && c.Weight > 0
}

// Measure counts visible controls and gaps at the scaled header height.
func (widget *Areaheader) Measure(rd *kit.Renderer) (int, int) {
	n := widget.BaseWidget()
	gap := kit.IRound(0.2 * float32(rd.Unit()))
	w := kit.IRound(8*rd.Scale()) * 2

	for _, c := range n.Kids {
		if c.Visible() && !isHeaderSpacer(c) {
			cw := kit.NaturalW(c, rd)
			w += cw + gap
		}
	}

	return w, scaledHeaderHeight(rd)
}

// areaheaderArrange places items from UI_HEADER_OFFSET, left to right;
// spacers (layout.separator_spacer) share the spare width.
func areaheaderArrange(rd *kit.Renderer, n *kit.Node) {
	gap, ofs := kit.IRound(0.2*float32(rd.Unit())), kit.IRound(8*rd.Scale())
	used, spacers := 0, 0

	for _, c := range n.Kids {
		if !c.Visible() {
			continue
		}
		if isHeaderSpacer(c) {
			spacers++
			continue
		}
		cw := kit.NaturalW(c, rd)
		used += cw + gap
	}
	spare := max(0, n.W-2*ofs-used)
	y := n.Y + (n.H-rd.Unit())/2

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
			kit.Arrange(c, x, y, sw, rd.Unit(), rd)
			x += sw
			continue
		}
		cw := kit.NaturalW(c, rd)
		kit.Arrange(c, x, y, cw, rd.Unit(), rd)
		x += cw + gap
	}
}

// Draw fills the header band with the theme background.
func (widget *Areaheader) Draw(rd *kit.Renderer) {
	n := widget.BaseWidget()
	rd.Fill(float32(n.X), float32(n.Y), float32(n.W), float32(n.H), rd.Theme.AreaHeader)
}

// Areaheader lays out a toolbar with flexible spacers in an area header.
type Areaheader struct{ kit.Base }

// Arrange shares spare width equally among visible spacers.
func (widget *Areaheader) Arrange(r *kit.Renderer) {
	n := widget.BaseWidget()
	areaheaderArrange(r, n)
}

// WidgetInfo exposes the header as a toolbar.
func (*Areaheader) WidgetInfo() kit.Metadata {
	return kit.Metadata{Name: "areaheader", A11yRole: kit.RoleToolbar}
}

func init() {
}
