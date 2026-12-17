// The scroll view and the stand-alone scrollbar: content offset,
// track/thumb drag, wheel and Tk's moveto/units protocol.
// Faithful port of kit_widgets.c's ScrollView and Scrollbar.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

func scrollBarWFor(rd *Renderer) int {
	// V2D_SCROLL_WIDTH: 0.45 units + 2 px
	return IRound(0.45*float32(rd.Unit()) + 2*rd.Px())
}

func (rd *Renderer) scrollContentH(n *Node) int {
	if len(n.Kids) == 0 {
		return 0
	}
	_, h := Natural(n.Kids[0], rd)

	return h
}

func (rd *Renderer) scrollMax(n *Node) int {
	return max(0, rd.scrollContentH(n)-n.H)
}

// scrollLaneW is the reserved scrollbar lane: only while the content scrolls.
// scrollArrange decides it at the full width, so the lane cannot feed back
// into its own measurement; scrollMax uses the post-squeeze height.
func (rd *Renderer) scrollLaneW(n *Node) int {
	if rd.scrollMax(n) > 0 {
		return scrollBarWFor(rd)
	}

	return 0
}

// Measure reserves a scrollbar lane when the child exceeds the viewport.
func (w *Scroll) Measure(rd *Renderer) (int, int) {
	n := w.BaseWidget()
	cw, ch := 0, 0
	if len(n.Kids) > 0 {
		cw, ch = Natural(n.Kids[0], rd)
	}
	h := n.Rows * rd.Unit()
	if n.HeightUnits > 0 {
		h = int(n.HeightUnits * float32(rd.Unit()))
	}
	lane := 0
	if ch > h {
		lane = scrollBarWFor(rd)
	}

	return cw + lane, h
}

func (rd *Renderer) scrollArrange(n *Node) {
	if len(n.Kids) == 0 {
		n.Scroll = 0

		return
	}
	kid := n.Kids[0]
	if kid.W != n.W {
		// The lane can squeeze text into wrapping: measure at the full width,
		// the widest the child gets, so the choice cannot flip with the lane.
		Arrange(kid, n.X, n.Y-n.Scroll, n.W, max(n.H, rd.scrollContentH(n)), rd)
		kid.NatGen = 0
	}
	ch := rd.scrollContentH(n)
	lane := 0
	if ch > n.H {
		lane = scrollBarWFor(rd)
	}
	if lane > 0 {
		// Squeeze first, then measure again at that width: wrapping content is
		// taller there, and the range must match the width the child is given.
		Arrange(kid, n.X, n.Y-n.Scroll, n.W-lane, max(n.H, ch), rd)
		kid.NatGen = 0
		ch = rd.scrollContentH(n)
	}
	n.Scroll = ClampI(n.Scroll, 0, max(0, ch-n.H))
	Arrange(kid, n.X, n.Y-n.Scroll, n.W-lane, max(n.H, ch), rd)
}

func scrollHit(n *Node, x, y int) *Node {
	rd := RendererOf(n)
	if rd.scrollLaneW(n) > 0 && x >= n.X+n.W-scrollBarWFor(rd) {
		return n
	}
	if len(n.Kids) > 0 {
		return Hit(n.Kids[0], x, y)
	}

	return nil
}

func (rd *Renderer) scrollThumb(n *Node) (ty, th float32) {
	ch := max(1, rd.scrollContentH(n))
	ms := rd.scrollMax(n)
	th = max(float32(rd.Unit()), float32(n.H)*min(1, float32(n.H)/float32(ch)))
	frac := float32(0)
	if ms != 0 {
		frac = float32(n.Scroll) / float32(ms)
	}

	return float32(n.Y) + (float32(n.H)-th)*frac, th
}

func (rd *Renderer) scrollSet(n *Node, v int) {
	v = ClampI(v, 0, rd.scrollMax(n))
	if v != n.Scroll {
		n.Scroll = v
		Relayout(n)
	}
}

// Press jumps to a track click and records the starting offset for dragging.
func (w *Scroll) Press(e *InputEvent) int {
	n := w.BaseWidget()
	rd := RendererOf(n)
	ty, th := rd.scrollThumb(n)
	if !(float32(e.Y) >= ty && float32(e.Y) < ty+th) { // click the track: jump
		frac := (float32(e.Y) - float32(n.Y) - th*0.5) / max(1, float32(n.H)-th)
		rd.scrollSet(n, int(ClampF(frac, 0, 1)*float32(rd.scrollMax(n))))
	}
	scrollOf(n).DragStart = float64(n.Scroll)

	return 1
}

// Drag translates vertical thumb movement into a content offset.
func (w *Scroll) Drag(e *InputEvent) int {
	n := w.BaseWidget()
	rd := RendererOf(n)
	_, th := rd.scrollThumb(n)
	span := max(1, float32(n.H)-th)
	rd.scrollSet(n, int(float64(float32(scrollOf(n).DragStart))+float64(e.Dy)*float64(rd.scrollMax(n))/float64(span)))

	return 1
}

func scrollWheel(n *Node, e *InputEvent) int {
	if e.Mods&Ctrl != 0 {
		return 0
	}
	rd := RendererOf(n)
	old := n.Scroll
	px := e.WheelY // BK_scroll_px: the exact distance, else a step
	step := e.Delta * rd.Unit() * 2
	if px != 0 {
		step = ScrollTake(&scrollOf(n).WheelRem, px)
	}
	rd.scrollSet(n, n.Scroll-step)
	atEnd := ScrollAtEnd(n.Scroll, rd.scrollMax(n), px)
	if atEnd {
		scrollOf(n).WheelRem = 0 // at the end it scrolls toward: the leftover is not carried
	}

	return Btoi(n.Scroll != old || (px != 0 && !atEnd))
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
	if rd.scrollLaneW(n) > 0 {
		ty, th := rd.scrollThumb(n)
		bw := scrollBarWFor(rd)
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

func sbVertical(n *Node) bool {
	return n.Flags&NFVertical != 0
}

// Measure requests a two-unit track along the scrolling axis.
func (w *Scrollbar) Measure(rd *Renderer) (int, int) {
	n := w.BaseWidget()
	thick := max(8, IRound(0.5*float32(rd.Unit())))
	if sbVertical(n) {
		return thick, 2 * rd.Unit()
	}

	return 2 * rd.Unit(), thick
}

// sbRects returns the track, the thumb and the track length along the axis.
func sbRects(n *Node) (track, thumb Rect, length int) {
	v := sbVertical(n)
	thick := n.H
	if v {
		thick = n.W
	}
	inset := max(1, thick/5)
	if v {
		track = R(n.X+inset, n.Y+1, n.W-2*inset, n.H-2)
	} else {
		track = R(n.X+1, n.Y+inset, n.W-2, n.H-2*inset)
	}
	length = track.W()
	if v {
		length = track.H()
	}
	minThumb := min(length, IRound(0.6*float32(RendererOf(n).Unit())))
	a := int(n.Value * float64(length))
	b := int(n.Factor * float64(length))
	if b-a < minThumb { // keep a grabbable thumb, centered on the view
		mid := (a + b) / 2
		a = ClampI(mid-minThumb/2, 0, length-minThumb)
		b = a + minThumb
	}
	if v {
		thumb = R(track.Xmin, track.Ymin+a, track.W(), b-a)
	} else {
		thumb = R(track.Xmin+a, track.Ymin, b-a, track.H())
	}

	return track, thumb, max(1, length)
}

func sbMoveto(n *Node, first float64) {
	span := n.Factor - n.Value
	Emit(n, EvScroll, nil, 0, ClampD(first, 0, 1-span))
}

// Press starts a drag and centers the thumb on track clicks.
func (w *Scrollbar) Press(e *InputEvent) int {
	n := w.BaseWidget()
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
	scrollbarOf(n).DragStart = n.Value
	if pos < t0 || pos >= t1 { // Blender: the thumb jumps under the pointer
		track, _, ln := sbRects(n)
		base := track.Xmin
		if v {
			base = track.Ymin
		}
		span := n.Factor - n.Value
		scrollbarOf(n).DragStart = ClampD(float64(pos-base)/float64(ln)-span*0.5, 0, 1-span)
		sbMoveto(n, scrollbarOf(n).DragStart)
	}

	return 1
}

// Drag converts pointer travel to a fraction of the track length.
func (w *Scrollbar) Drag(e *InputEvent) int {
	n := w.BaseWidget()
	_, _, length := sbRects(n)
	d := e.Dx
	if sbVertical(n) {
		d = e.Dy
	}
	sbMoveto(n, scrollbarOf(n).DragStart+float64(d)/float64(length))

	return 1
}

func sbWheel(n *Node, e *InputEvent) int {
	Emit(n, EvScroll, nil, 1, float64(-e.Delta))

	return 1
}

// Draw paints the track and hides the thumb when the full range is visible.
func (sb *Scrollbar) Draw(rd *Renderer) {
	n := sb.BaseWidget()
	track, thumb, _ := sbRects(n)
	color := rd.Theme.Scroll
	if n.Hovered() || n.Pressed() {
		WidgetActiveColor(&color)
	}
	full := n.Value <= 0 && n.Factor >= 1
	none := Rect{}
	if full {
		rd.WidgetScroll(&color, track, none, n.Pressed())
	} else {
		rd.WidgetScroll(&color, track, thumb, n.Pressed())
	}
}

// ScrollbarSetNum is sb_set_num.
func ScrollbarSetNum(n *Node, key string, v float64) bool {
	if key != "first" && key != "last" {
		return false
	}
	v = ClampD(v, 0, 1)
	if key == "first" {
		if n.Value != v {
			n.Value = v
			Invalidate(n)
		}
	} else if n.Factor != v {
		n.Factor = v
		Invalidate(n)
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

// WidgetInfo returns the scroll widget's class metadata.
func (*Scroll) WidgetInfo() Metadata {
	return Metadata{Name: "scroll", Flags: ClsInteractive}
}

// WidgetInfo returns the scrollbar widget's class metadata.
func (*Scrollbar) WidgetInfo() Metadata {
	return Metadata{Name: "scrollbar", A11yRole: RoleScrollBar, Flags: ClsInteractive | ClsDrags}
}

// Arrange positions the child at the current scroll offset.
func (w *Scroll) Arrange(rd *Renderer) {
	n := w.BaseWidget()
	rd.scrollArrange(n)
}

// DrawTree clips the child to the viewport and paints the scrollbar.
func (w *Scroll) DrawTree(rd *Renderer) {
	n := w.BaseWidget()
	rd.scrollDrawTree(n)
}

// Hit routes pointer input to the scrollbar or the visible content.
func (w *Scroll) Hit(x, y int) *Node {
	n := w.BaseWidget()

	return scrollHit(n, x, y)
}

// Wheel scrolls by pixel distance or discrete wheel steps.
func (w *Scroll) Wheel(e *InputEvent) int {
	return scrollWheel(w.BaseWidget(), e)
}

// Scroll provides a vertical viewport for a single child.
type Scroll struct {
	Base
	DragStart float64
	WheelRem  float32
}

// Scrollbar controls a fractional range along a horizontal or vertical track.
type Scrollbar struct {
	Base
	DragStart float64
}

// Wheel emits a scroll event with the requested step count.
func (w *Scrollbar) Wheel(e *InputEvent) int {
	n := w.BaseWidget()

	return sbWheel(n, e)
}

// SetNum sets the first or last visible fraction, clamped to [0, 1].
func (w *Scrollbar) SetNum(key string, v float64) bool {
	n := w.BaseWidget()

	return ScrollbarSetNum(n, key, v)
}

// GetNum returns the first or last visible fraction for a recognized key.
func (w *Scrollbar) GetNum(key string) (float64, bool) {
	n := w.BaseWidget()

	return ScrollbarGetNum(n, key)
}

func scrollOf(n *Node) *Scroll {
	return n.Widget.(*Scroll)
}

func scrollbarOf(n *Node) *Scrollbar {
	return n.Widget.(*Scrollbar)
}
