// The scroll view and the stand-alone scrollbar: content offset,
// track/thumb drag, wheel and Tk's moveto/units protocol.
// Faithful port of kit_widgets.c's ScrollView and Scrollbar.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

func scrollBarW() int {
	// V2D_SCROLL_WIDTH: 0.45 units + 2 px
	return iround(0.45*float32(Unit()) + 2*Px())
}

func (rd *Renderer) scrollContentH(n *Node) int {
	if len(n.Kids) == 0 {
		return 0
	}
	_, h := Natural(n.Kids[0], rd)
	return h
}

func (rd *Renderer) scrollMax(n *Node) int { return maxi(0, rd.scrollContentH(n)-n.H) }

func (rd *Renderer) scrollMeasure(n *Node) (int, int) {
	cw, ch := 0, 0
	if len(n.Kids) > 0 {
		cw, ch = Natural(n.Kids[0], rd)
	}
	h := n.Rows * Unit()
	if n.HeightUnits > 0 {
		h = int(n.HeightUnits * float32(Unit()))
	}
	_ = ch
	return cw + scrollBarW(), h
}

func (rd *Renderer) scrollArrange(n *Node) {
	n.Scroll = clamp(n.Scroll, 0, rd.scrollMax(n))
	if len(n.Kids) > 0 {
		Arrange(n.Kids[0], n.X, n.Y-n.Scroll, n.W-scrollBarW(), maxi(n.H, rd.scrollContentH(n)), rd)
	}
}

func scrollHit(n *Node, x, y int) *Node {
	if x >= n.X+n.W-scrollBarW() {
		return n
	}
	if len(n.Kids) > 0 {
		return Hit(n.Kids[0], x, y)
	}
	return nil
}

func (rd *Renderer) scrollThumb(n *Node) (ty, th float32) {
	ch := maxi(1, rd.scrollContentH(n))
	ms := rd.scrollMax(n)
	th = fmaxf(float32(Unit()), float32(n.H)*fminf(1, float32(n.H)/float32(ch)))
	frac := float32(0)
	if ms != 0 {
		frac = float32(n.Scroll) / float32(ms)
	}
	return float32(n.Y) + (float32(n.H)-th)*frac, th
}

func (rd *Renderer) scrollSet(n *Node, v int) {
	v = clamp(v, 0, rd.scrollMax(n))
	if v != n.Scroll {
		n.Scroll = v
		relayout(n)
	}
}

func scrollPress(n *Node, e *InputEvent) int {
	rd := nodeRD(n)
	ty, th := rd.scrollThumb(n)
	if !(float32(e.Y) >= ty && float32(e.Y) < ty+th) { // click the track: jump
		frac := (float32(e.Y) - float32(n.Y) - th*0.5) / fmaxf(1, float32(n.H)-th)
		rd.scrollSet(n, int(clampf(frac, 0, 1)*float32(rd.scrollMax(n))))
	}
	n.DragStart = float64(n.Scroll)
	return 1
}

func scrollDrag(n *Node, e *InputEvent) int {
	rd := nodeRD(n)
	_, th := rd.scrollThumb(n)
	span := fmaxf(1, float32(n.H)-th)
	rd.scrollSet(n, int(float64(float32(n.DragStart))+float64(e.Dy)*float64(rd.scrollMax(n))/float64(span)))
	return 1
}

func scrollWheel(n *Node, e *InputEvent) int {
	if e.Mods&Ctrl != 0 {
		return 0
	}
	rd := nodeRD(n)
	old := n.Scroll
	px := e.WheelY // BK_scroll_px: the exact distance, else a step
	step := e.Delta * Unit() * 2
	if px != 0 {
		step = ScrollTake(&n.WheelRem, px)
	}
	rd.scrollSet(n, n.Scroll-step)
	atEnd := ScrollAtEnd(n.Scroll, rd.scrollMax(n), px)
	if atEnd {
		n.WheelRem = 0 // at the end it scrolls toward: the leftover is not carried
	}
	return boolInt(n.Scroll != old || (px != 0 && !atEnd))
}

func (rd *Renderer) scrollDrawTree(n *Node) {
	r := R(n.X, n.Y, n.W, n.H)
	if !rd.ClipVisible(r) {
		return
	}
	rd.ClipPush(n.X, n.Y, n.W, n.H)
	if len(n.Kids) > 0 {
		DrawTree(n.Kids[0], rd)
	}
	rd.ClipPop()
	if rd.scrollMax(n) > 0 {
		ty, th := rd.scrollThumb(n)
		bw := scrollBarW()
		w := rd.Theme.Scroll
		track := R(n.X+n.W-bw*3/4, n.Y, bw/2, n.H)
		slider := R(track.Xmin, int(ty)+1, bw/2, int(th)-2)
		if n.Hovered() {
			WidgetActiveColor(&w)
		}
		rd.WidgetScroll(&w, track, slider, n.Pressed())
	}
}

// -- the stand-alone scrollbar ----------------------------------------

func sbVertical(n *Node) bool { return n.Flags&NFVertical != 0 }

func (rd *Renderer) sbMeasure(n *Node) (int, int) {
	thick := maxi(8, iround(0.5*float32(Unit())))
	if sbVertical(n) {
		return thick, 2 * Unit()
	}
	return 2 * Unit(), thick
}

// sbRects returns the track, the thumb and the track length along the axis.
func sbRects(n *Node) (track, thumb Rect, length int) {
	v := sbVertical(n)
	thick, inset := n.H, maxi(1, n.H/5)
	if v {
		thick = n.W
	}
	inset = maxi(1, thick/5)
	if v {
		track = R(n.X+inset, n.Y+1, n.W-2*inset, n.H-2)
	} else {
		track = R(n.X+1, n.Y+inset, n.W-2, n.H-2*inset)
	}
	length = track.W()
	if v {
		length = track.H()
	}
	minThumb := mini(length, iround(0.6*float32(Unit())))
	a := int(n.Value * float64(length))
	b := int(n.Factor * float64(length))
	if b-a < minThumb { // keep a grabbable thumb, centered on the view
		mid := (a + b) / 2
		a = clamp(mid-minThumb/2, 0, length-minThumb)
		b = a + minThumb
	}
	if v {
		thumb = R(track.Xmin, track.Ymin+a, track.W(), b-a)
	} else {
		thumb = R(track.Xmin+a, track.Ymin, b-a, track.H())
	}
	return track, thumb, maxi(1, length)
}

func sbMoveto(n *Node, first float64) {
	span := n.Factor - n.Value
	emit(n, EvScroll, nil, 0, clampfFloat(first, 0, 1-span))
}

func clampfFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func sbPress(n *Node, e *InputEvent) int {
	_, thumb, _ := sbRects(n)
	v := sbVertical(n)
	pos := e.X
	if v {
		pos = e.Y
	}
	t0, t1 := thumb.Xmin, thumb.Xmax
	if v {
		t0, t1 = thumb.Ymin, thumb.Ymax
	}
	n.DragStart = n.Value
	if pos < t0 || pos >= t1 { // Blender: the thumb jumps under the pointer
		track, _, ln := sbRects(n)
		base := track.Xmin
		if v {
			base = track.Ymin
		}
		span := n.Factor - n.Value
		n.DragStart = clampfFloat(float64(pos-base)/float64(ln)-span*0.5, 0, 1-span)
		sbMoveto(n, n.DragStart)
	}
	return 1
}

func sbDrag(n *Node, e *InputEvent) int {
	_, _, length := sbRects(n)
	d := e.Dx
	if sbVertical(n) {
		d = e.Dy
	}
	sbMoveto(n, n.DragStart+float64(d)/float64(length))
	return 1
}

func sbWheel(n *Node, e *InputEvent) int {
	emit(n, EvScroll, nil, 1, float64(-e.Delta))
	return 1
}

func (rd *Renderer) sbDraw(n *Node) {
	track, thumb, _ := sbRects(n)
	w := rd.Theme.Scroll
	if n.Hovered() || n.Pressed() {
		WidgetActiveColor(&w)
	}
	full := n.Value <= 0 && n.Factor >= 1
	none := Rect{}
	if full {
		rd.WidgetScroll(&w, track, none, n.Pressed())
	} else {
		rd.WidgetScroll(&w, track, thumb, n.Pressed())
	}
}

// ScrollbarSetNum is sb_set_num.
func ScrollbarSetNum(n *Node, key string, v float64) bool {
	if key != "first" && key != "last" {
		return false
	}
	v = clampfFloat(v, 0, 1)
	if key == "first" {
		if n.Value != v {
			n.Value = v
			invalidate(n)
		}
	} else if n.Factor != v {
		n.Factor = v
		invalidate(n)
	}
	return true
}

// ScrollbarGetNum is sb_get_num.
func ScrollbarGetNum(n *Node, key string) (float64, bool) {
	switch key {
	case "first":
		return n.Value, true
	case "last":
		return n.Factor, true
	}
	return 0, false
}

// tabLeaveBehaviour is the leave hook shared by tabs and sidetabs.
type tabLeaveBehaviour struct{}

func (tabLeaveBehaviour) Leave(n *Node) int { return tabsLeave(n) }

// tabsBehaviour is the horizontal tab strip.
type tabsBehaviour struct{ tabLeaveBehaviour }

func (tabsBehaviour) ClassName() string { return "tabs" }
func (tabsBehaviour) A11yItem(n *Node, i int, r *A11yNode) bool {
	return a11yTabsItem(n, i, r)
}
func (tabsBehaviour) A11yDo(n *Node, item, action int) int {
	return a11yTabsDo(n, item, action)
}
func (tabsBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.tabsMeasure(n)
}
func (tabsBehaviour) Arrange(rd *Renderer, n *Node) { rd.tabsArrange(n) }
func (tabsBehaviour) Draw(rd *Renderer, n *Node)    { rd.tabsDraw(n) }
func (tabsBehaviour) DrawTree(rd *Renderer, n *Node) {
	rd.tabsDrawTree(n)
}
func (tabsBehaviour) Hit(n *Node, x, y int) *Node      { return tabsHit(n, x, y) }
func (tabsBehaviour) Press(n *Node, e *InputEvent) int { return tabsPress(n, e) }
func (tabsBehaviour) Move(n *Node, e *InputEvent) int  { return tabsMove(n, e) }
func (tabsBehaviour) Wheel(n *Node, e *InputEvent) int { return tabsWheel(n, e) }

// sidetabsBehaviour is the vertical tab strip.
type sidetabsBehaviour struct{ tabLeaveBehaviour }

func (sidetabsBehaviour) ClassName() string { return "sidetabs" }
func (sidetabsBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.sidetabsMeasure(n)
}
func (sidetabsBehaviour) Arrange(rd *Renderer, n *Node) { rd.sidetabsArrange(n) }
func (sidetabsBehaviour) Draw(rd *Renderer, n *Node)    { rd.sidetabsDraw(n) }
func (sidetabsBehaviour) Hit(n *Node, x, y int) *Node   { return sidetabsHit(n, x, y) }
func (sidetabsBehaviour) Press(n *Node, e *InputEvent) int {
	return sidetabsPress(n, e)
}
func (sidetabsBehaviour) Move(n *Node, e *InputEvent) int {
	return sidetabsMove(n, e)
}
func (sidetabsBehaviour) Wheel(n *Node, e *InputEvent) int {
	return sidetabsWheel(n, e)
}

// scrollBehaviour is the scroll view.
type scrollBehaviour struct{}

func (scrollBehaviour) ClassName() string { return "scroll" }
func (scrollBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.scrollMeasure(n)
}
func (scrollBehaviour) Arrange(rd *Renderer, n *Node) { rd.scrollArrange(n) }
func (scrollBehaviour) DrawTree(rd *Renderer, n *Node) {
	rd.scrollDrawTree(n)
}
func (scrollBehaviour) Hit(n *Node, x, y int) *Node      { return scrollHit(n, x, y) }
func (scrollBehaviour) Press(n *Node, e *InputEvent) int { return scrollPress(n, e) }
func (scrollBehaviour) Drag(n *Node, e *InputEvent) int  { return scrollDrag(n, e) }
func (scrollBehaviour) Wheel(n *Node, e *InputEvent) int { return scrollWheel(n, e) }

// scrollbarBehaviour is the stand-alone scrollbar.
type scrollbarBehaviour struct{}

func (scrollbarBehaviour) ClassName() string { return "scrollbar" }
func (scrollbarBehaviour) Init(n *Node) {
	n.Flags |= NFVertical // Tk's default orient
	n.Value = 0
	n.Factor = 1
}
func (scrollbarBehaviour) Measure(rd *Renderer, n *Node) (int, int) {
	return rd.sbMeasure(n)
}
func (scrollbarBehaviour) Draw(rd *Renderer, n *Node)       { rd.sbDraw(n) }
func (scrollbarBehaviour) Press(n *Node, e *InputEvent) int { return sbPress(n, e) }
func (scrollbarBehaviour) Drag(n *Node, e *InputEvent) int  { return sbDrag(n, e) }
func (scrollbarBehaviour) Wheel(n *Node, e *InputEvent) int { return sbWheel(n, e) }
func (scrollbarBehaviour) SetNum(n *Node, key string, v float64) bool {
	return ScrollbarSetNum(n, key, v)
}
func (scrollbarBehaviour) GetNum(n *Node, key string) (float64, bool) {
	return ScrollbarGetNum(n, key)
}

func init() {
	tabsClass = NewClass(tabsBehaviour{}, ClassMeta{
		Name: "tabs", A11yRole: RoleTabList, Flags: ClsInteractive,
	})
	RegisterClass(tabsClass)
	RegisterClass(NewClass(sidetabsBehaviour{}, ClassMeta{
		Name: "sidetabs", A11yRole: RoleTabList, Flags: ClsInteractive,
	}))
	RegisterClass(NewClass(scrollBehaviour{}, ClassMeta{Name: "scroll", Flags: ClsInteractive}))
	RegisterClass(NewClass(scrollbarBehaviour{}, ClassMeta{
		Name: "scrollbar", A11yRole: RoleScrollBar, Flags: ClsInteractive | ClsDrags,
	}))
}

var tabsClass *Class
