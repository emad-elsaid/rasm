// SPDX-License-Identifier: GPL-3.0-or-later

package kit

// NaturalW is the width of Natural.
func NaturalW(widget Widget, rd *Renderer) int {
	n := BaseOf(widget)
	w, _ := Natural(n, rd)

	return w
}

// Natural caches the measured size for the current layout epoch and view scale.
func Natural(widget Widget, rd *Renderer) (w, h int) {
	n := BaseOf(widget)
	scale := rd.ViewScale
	if n.NatGen == int(gEpoch.Load()) && n.natScale == scale {
		return n.NatW, n.NatH
	}
	w, h = 4*rd.Unit(), rd.Unit()
	if c, ok := n.Widget.(Measurer); ok {
		ts := rd.TextScale
		rd.TextScale = 1
		if n.FontScale > 0 {
			rd.TextScale = n.FontScale
		}
		w, h = c.Measure(rd)
		rd.TextScale = ts
		if n.FontScale > 1 { // taller text needs a taller widget
			h = max(h, int(float32(h)*n.FontScale+0.5))
		}
	}
	if n.Geom != nil { // Tk width=/height=, Qt fixed size
		if n.Geom.Reqw > 0 {
			w = n.Geom.Reqw
		}
		if n.Geom.Reqh > 0 {
			h = n.Geom.Reqh
		}
	}
	n.NatW, n.NatH = w, h
	n.natScale = scale
	n.NatGen = int(gEpoch.Load())

	return n.NatW, n.NatH
}

// Arrange places the widget and delegates child placement to its layout.
func Arrange(widget Widget, x, y, w, h int, rd *Renderer) {
	n := BaseOf(widget)
	ctx := n.Ctx()
	all := ctx != nil && ctx.arrangeAll
	changed := n.X != x || n.Y != y || n.W != w || n.H != h
	if !all && !n.arrange && !changed && n.layoutScale == rd.ViewScale {
		return // nothing it places from changed
	}
	n.arrange = false
	n.layoutScale = rd.ViewScale

	if n.EventsEnabled() && changed {
		n.configured = true // reported after layout (Tk's <Configure>)
		if ctx != nil {
			ctx.configurePending = true
		}
	}

	n.X, n.Y, n.W, n.H = x, y, w, h
	if c, ok := n.Widget.(Arranger); ok {
		c.Arrange(rd)
	}
}

// ConfigurePending reports whether any context has geometry to report.
func ConfigurePending() bool {
	for _, c := range snapshotContexts() {
		if c.configurePending {
			return true
		}
	}

	return false
}

// damageMoved marks old and new bounds and computes how far the subtree draws beyond them.
func (ctx *Context) damageMoved(n *Base, shown bool, inPopup bool) int {
	shown = shown && n.Visible()
	if ctx.DragLift == n && !shown {
		ctx.damageLift()   // a hidden float still covers where it drew
		ctx.DragLift = nil // and its drag is over: no float comes back
	}
	popup := n.Meta.Flags&ClsPopup != 0
	inPopup = inPopup || popup
	now := Rect{}
	if shown {
		now = NodeRect(n)
	}
	if now != n.Shown {
		m := damageMargin(n, inPopup)
		ctx.damageGrown(n.Shown, m)
		ctx.damageGrown(now, m)
		n.Shown = now
	}
	reach := damageMargin(n, popup)

	_, drawsTree := n.Widget.(TreeDrawer)
	for _, k := range n.Kids {
		r := ctx.damageMoved(k, shown, inPopup)
		if shown && k.Visible() && !drawsTree {
			reach = max(reach, max(max(n.X-(k.X-r), (k.X+k.W+r)-(n.X+n.W)),
				max(n.Y-(k.Y-r), (k.Y+k.H+r)-(n.Y+n.H))))
		}
	}
	n.Reach = reach

	return reach
}

// adoptTheme applies the latest immutable theme on the context's own goroutine.
func (ctx *Context) adoptTheme() {
	if gen := ThemeGen(); !ctx.ThemePinned && ctx.themeSeen != int32(gen) {
		ctx.Theme = ActiveTheme()
		ctx.themeSeen = int32(gen)
		ctx.LayoutDirty = true
		ctx.FullDirty = true
	}
}

// Layout updates dirty geometry and tracks damage from moved nodes.
func (ctx *Context) Layout() {
	ctx.adoptTheme()
	rd := ctx.RD
	if rd != nil {
		if frame := rd.currentFrame(); frame != nil {
			rd = frame
		}
		rd.Ctx = ctx
		rd.Theme = ctx.ThemeSnapshot()
	}
	if !ctx.LayoutDirty {
		return
	}
	track := ctx.regionTrack()
	oldContent, oldScroll, oldHeader := ctx.ContentH, ctx.ScrollY, ctx.HeaderH
	w, h := ctx.WinW, ctx.WinH
	hh := 0
	if ctx.Header != nil {
		_, hh = Natural(ctx.Header, rd)
	}
	ctx.HeaderH = hh
	ch := 0
	if ctx.Root != nil {
		_, ch = Natural(ctx.Root, rd)
	}
	ctx.ContentH = ch
	viewH := h - hh
	ctx.ScrollY = ClampI(ctx.ScrollY, 0, max(0, ch-viewH))
	// a measure epoch change arranges everything, rect or no
	ctx.arrangeAll = ctx.ArrangeEpoch != int(gEpoch.Load())
	ctx.ArrangeEpoch = int(gEpoch.Load())
	if ctx.Root != nil {
		Arrange(ctx.Root, 0, hh-ctx.ScrollY, w, max(ch, viewH), rd)
	}
	if ctx.Header != nil {
		Arrange(ctx.Header, 0, 0, w, hh, rd)
	}

	for _, p := range ctx.Popups {
		PopupPlace(p, w, h)
	}
	ctx.arrangeAll = false
	ctx.LayoutDirty = false
	if oldContent != ch || oldScroll != ctx.ScrollY || oldHeader != hh {
		ctx.damageGrown(track, 0) // the thumb moved
		ctx.damageGrown(ctx.regionTrack(), 0)
	}

	for _, r := range []*Base{ctx.Root, ctx.Header} {
		if r != nil {
			ctx.damageMoved(r, true, false)
		}
	}

	for _, p := range ctx.Popups {
		ctx.damageMoved(p, true, false)
	}
}

type stackWidget interface {
	Widget
	StackState() *StackLayout
}

// StackOpt configures the spacing, padding and alignment of a stack.
type StackOpt struct {
	Opt
	Align   bool // join the children into one block
	Spacing *int // gap in px; nil keeps the theme gap
	Padding int  // inside padding in px
}

// InitStack initializes a stack, applies shared options and attaches its children in order.
func InitStack[T stackWidget](w T, o StackOpt, children []Widget) T {
	n := InitBase(w, w.StackState())
	o.Apply(n)
	layout := w.StackState()
	if o.Align {
		layout.SetAlign(true)
	}
	if o.Spacing != nil {
		layout.SetSpacing(*o.Spacing)
	}
	if o.Padding != 0 {
		layout.SetPadding(o.Padding)
	}

	for _, c := range children {
		n.Add(c)
	}

	return w
}

// Gap returns the gap in pixels, using theme spacing unless overridden.
func (s *StackLayout) Gap(row bool) int {
	if s.Align {
		return 0
	}
	if s.Spacing >= 0 {
		return s.Spacing
	}
	rd := RendererOf(s.owner)
	if row || s.owner.Has(CapSplit) {
		return rd.SpaceX()
	}

	return rd.SpaceY()
}

// IsHorizontalStack reports whether n lays its children left to right: a
// row, or a split (which arranges like a row).
func IsHorizontalStack(widget Widget) bool {
	n := BaseOf(widget)

	return n != nil && (n.Has(CapRow) || n.Has(CapSplit))
}

// JoinCorners rounds only the exposed ends of an aligned stack.
func (s *StackLayout) JoinCorners(i, count, first, last int) int {
	if !s.Align || count == 1 {
		return s.owner.Corners
	}
	c := 0
	if i == 0 {
		c |= first
	}
	if i == count-1 {
		c |= last
	}

	return c & s.owner.Corners
}
