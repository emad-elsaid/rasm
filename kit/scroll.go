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

func (rd *Renderer) scrollContentH(n *Scroll) int {
	if len(n.Kids) == 0 {
		return 0
	}
	_, h := Natural(n.Kids[0], rd)

	return h
}

func (rd *Renderer) scrollMax(n *Scroll) int {
	return max(0, rd.scrollContentH(n)-n.H)
}

// scrollLaneW reserves a lane only while the content scrolls.
func (rd *Renderer) scrollLaneW(n *Scroll) int {
	if rd.scrollMax(n) > 0 {
		return scrollBarWFor(rd)
	}

	return 0
}

// Measure reserves a scrollbar lane when the child exceeds the viewport.
func (n *Scroll) Measure(rd *Renderer) (int, int) {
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

// Arrange positions the child at the current scroll offset.
func (n *Scroll) Arrange(rd *Renderer) {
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

// Hit routes pointer input to the scrollbar or the visible content.
func (n *Scroll) Hit(x, y int) *Base {
	rd := RendererOf(n)
	if rd.scrollLaneW(n) > 0 && x >= n.X+n.W-scrollBarWFor(rd) {
		return &n.Base
	}
	if len(n.Kids) > 0 {
		return Hit(n.Kids[0], x, y)
	}

	return nil
}

func (rd *Renderer) scrollThumb(n *Scroll) (ty, th float32) {
	ch := max(1, rd.scrollContentH(n))
	ms := rd.scrollMax(n)
	th = max(float32(rd.Unit()), float32(n.H)*min(1, float32(n.H)/float32(ch)))
	frac := float32(0)
	if ms != 0 {
		frac = float32(n.Scroll) / float32(ms)
	}

	return float32(n.Y) + (float32(n.H)-th)*frac, th
}

func (rd *Renderer) scrollSet(n *Scroll, v int) {
	v = ClampI(v, 0, rd.scrollMax(n))
	if v != n.Scroll {
		n.Scroll = v
		Relayout(n)
	}
}

// Press jumps to a track click and records the starting offset for dragging.
func (n *Scroll) Press(e *InputEvent) int {
	rd := RendererOf(n)
	ty, th := rd.scrollThumb(n)
	if !(float32(e.Y) >= ty && float32(e.Y) < ty+th) { // click the track: jump
		frac := (float32(e.Y) - float32(n.Y) - th*0.5) / max(1, float32(n.H)-th)
		rd.scrollSet(n, int(ClampF(frac, 0, 1)*float32(rd.scrollMax(n))))
	}
	n.DragStart = float64(n.Scroll)

	return 1
}

// Drag translates vertical thumb movement into a content offset.
func (n *Scroll) Drag(e *InputEvent) int {
	rd := RendererOf(n)
	_, th := rd.scrollThumb(n)
	span := max(1, float32(n.H)-th)
	rd.scrollSet(n, int(float64(float32(n.DragStart))+float64(e.Dy)*float64(rd.scrollMax(n))/float64(span)))

	return 1
}

// Wheel scrolls by pixel distance or discrete wheel steps.
func (n *Scroll) Wheel(e *InputEvent) int {
	if e.Mods&Ctrl != 0 {
		return 0
	}
	rd := RendererOf(n)
	old := n.Scroll
	px := e.WheelY // BK_scroll_px: the exact distance, else a step
	step := e.Delta * rd.Unit() * 2
	if px != 0 {
		step = ScrollTake(&n.WheelRem, px)
	}
	rd.scrollSet(n, n.Scroll-step)
	atEnd := ScrollAtEnd(n.Scroll, rd.scrollMax(n), px)
	if atEnd {
		n.WheelRem = 0 // at the end it scrolls toward: the leftover is not carried
	}

	return Btoi(n.Scroll != old || (px != 0 && !atEnd))
}

// DrawTree clips the child to the viewport and paints the scrollbar.
func (n *Scroll) DrawTree(rd *Renderer) {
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

// Measure requests a two-unit track along the scrolling axis.
func (n *Scrollbar) Measure(rd *Renderer) (int, int) {
	thick := max(8, IRound(0.5*float32(rd.Unit())))
	if n.Vertical {
		return thick, 2 * rd.Unit()
	}

	return 2 * rd.Unit(), thick
}

// Press starts a drag and centers the thumb on track clicks.
func (n *Scrollbar) Press(e *InputEvent) int {
	track, thumb, ln := n.rects()
	v := n.Vertical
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
		base := track.Xmin
		if v {
			base = track.Ymin
		}
		span := n.Factor - n.Value
		n.DragStart = ClampD(float64(pos-base)/float64(ln)-span*0.5, 0, 1-span)
		n.moveTo(n.DragStart)
	}

	return 1
}

// Drag converts pointer travel to a fraction of the track length.
func (n *Scrollbar) Drag(e *InputEvent) int {
	_, _, length := n.rects()
	d := e.Dx
	if n.Vertical {
		d = e.Dy
	}
	n.moveTo(n.DragStart + float64(d)/float64(length))

	return 1
}

// Wheel emits a scroll event with the requested step count.
func (n *Scrollbar) Wheel(e *InputEvent) int {
	Emit(n, EvScroll, nil, 1, float64(-e.Delta))

	return 1
}

// Draw paints the track and hides the thumb when the full range is visible.
func (n *Scrollbar) Draw(rd *Renderer) {
	track, thumb, _ := n.rects()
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

// WidgetInfo returns the scroll widget's class metadata.
func (*Scroll) WidgetInfo() Metadata {
	return Metadata{Name: "scroll", Flags: ClsInteractive}
}

// WidgetInfo returns the scrollbar widget's class metadata.
func (*Scrollbar) WidgetInfo() Metadata {
	return Metadata{Name: "scrollbar", A11yRole: RoleScrollBar, Flags: ClsInteractive | ClsDrags}
}

// Scroll provides a vertical viewport for a single child.
type Scroll struct {
	Base
	RowCount

	VerticalScroll
	DragStart float64
	WheelRem  float32
}

// Scrollbar controls a fractional range along a horizontal or vertical track.
type Scrollbar struct {
	Base
	Scalar

	FactorValue
	Vertical  bool
	DragStart float64
}

// SetFirst sets the first visible fraction, clamped to [0, 1].
func (w *Scrollbar) SetFirst(first float64) {
	w.Stale()
	first = ClampD(first, 0, 1)
	if w.Value != first {
		w.Value = first
		Invalidate(w)
	}
}

// SetLast sets the last visible fraction, clamped to [0, 1].
func (w *Scrollbar) SetLast(last float64) {
	w.Stale()
	last = ClampD(last, 0, 1)
	if w.Factor != last {
		w.Factor = last
		Invalidate(w)
	}
}

// SetVertical switches the scrollbar axis.
func (w *Scrollbar) SetVertical(on bool) {
	w.updateStyle(&w.Vertical, on, true)
}

// rects returns the track, the thumb and the track length along the axis.
func (n *Scrollbar) rects() (track, thumb Rect, length int) {
	v := n.Vertical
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

func (n *Scrollbar) moveTo(first float64) {
	span := n.Factor - n.Value
	Emit(n, EvScroll, nil, 0, ClampD(first, 0, 1-span))
}
