// SPDX-License-Identifier: GPL-3.0-or-later

// Package scroll provides a vertical viewport for one child.
package scroll

import (
	"image"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
)

// Scroll provides a vertical viewport for a single child.
type Scroll struct {
	rasm.Base
	rasm.Container
	Viewport

	Content rasm.Widget
	Height  int
	probed  rasm.Rect
	width   float32
}

// Viewport shares vertical scrolling, hit testing and clipped painting across content layouts.
type Viewport struct {
	rasm.Binding

	Scroll    int
	dragStart int
	wheelRem  float32
	extent    float32
	lastThumb image.Rectangle
}

// NaturalHeight lets the content determine the initial height.
const NaturalHeight = -1

// Init binds the scroll at its final address.
func (n *Scroll) Init() {
	if n.Widget() != nil {
		return
	}

	rasm.InitBase(n, &n.Viewport, n.Component())

	if n.Height <= 0 {
		switch n.HeightUnits {
		case 0:
			n.HeightUnits = 8
		case NaturalHeight:
			n.HeightUnits = 0
		}
	}

	if n.Content != nil {
		n.Add(n.Content)

		n.Content = nil
	}
}

// Metadata returns the scroll widget's class metadata.
func (*Scroll) Metadata() rasm.Metadata {
	return rasm.Metadata{Name: "scroll", Flags: rasm.FlagInteractive}
}

// BarWidth returns the width in pixels to reserve for a vertical scrollbar.
func BarWidth(rd *rasm.Renderer) float32 {
	return 0.45*rd.LayoutUnit() + 2*rd.Px()
}

// DrawTrack paints a track and thumb with the owner's interaction state.
func DrawTrack(rd *rasm.Renderer, n *rasm.Base, track, thumb image.Rectangle) {
	color := rd.WidgetState(&rd.Theme.Scroll, rasm.StateOf(n))
	rd.DrawTrack(track, thumb, color, n.Pressed())
}

// ScrollPos returns the vertical offset in pixels.
func (n *Viewport) ScrollPos() int {
	return n.Scroll
}

// SetScroll sets the vertical offset in pixels.
func (n *Viewport) SetScroll(px int) {
	n.Scroll = px

	owner := n.OwnerBase()
	owner.Relayout()
	owner.Invalidate()
}

// SetExtent supplies the total content height for virtual viewports; zero restores child measurement.
func (n *Viewport) SetExtent(height float32) {
	if n.extent != height {
		n.extent = height
		n.OwnerBase().Relayout()
	}
}

// Layout reserves a scrollbar lane when the child exceeds the viewport.
func (n *Scroll) Layout(rd *rasm.Renderer, limits rasm.Constraints) (width, height float32) {
	available := limits.MaxWidth

	h := float32(n.Height)
	if n.Height <= 0 || n.HeightUnits > 0 {
		h = n.HeightUnits * rd.LayoutUnit()
	}

	if limits.MinWidth == limits.MaxWidth {
		return available, h
	}

	var cw, ch float32

	if kid := n.content(); kid != nil {
		cw, ch = rasm.NaturalAtWidth(kid, rd, available)
	}

	if n.extent > 0 {
		ch = n.extent
	}

	_, viewportHeight := limits.Clamp(0, h)
	if n.Geom != nil && n.Geom.Reqh > 0 {
		_, viewportHeight = limits.Clamp(0, n.Geom.Reqh)
	}

	if scalar.IRound(ch) > scalar.IRound(viewportHeight) {
		cw += BarWidth(rd)
	}

	return cw, h
}

// Placed resolves overflow using the viewport's snapped bottom edge.
func (n *Scroll) Placed(rd *rasm.Renderer) {
	if n.ChildCount() == 0 {
		n.Scroll = 0

		return
	}

	kid := n.content()
	if kid == nil {
		return
	}

	r := n.LayoutRect
	width := r.W()
	retry := n.Ctx().Reflowing() && n.probed == r

	if retry {
		width = n.width
	}

	ch := n.layoutContent(rd, kid, width)

	if !retry && n.scrollLimit(ch) > 0 {
		width = max(0, width-BarWidth(rd))
		ch = n.layoutContent(rd, kid, width)
	}

	if width < r.W() && n.scrollLimit(ch) == 0 {
		width = r.W()
		ch = n.layoutContent(rd, kid, width)
	}

	n.probed = rasm.Rect{}
	if n.Ctx().Reflowing() && n.scrollLimit(ch) > 0 {
		n.probed = r
	}

	n.width = width
	n.Scroll = scalar.Clamp(n.Scroll, 0, n.scrollLimit(ch))
	rd.Position(kid, 0, -float32(n.Scroll))
}

func (n *Scroll) layoutContent(rd *rasm.Renderer, kid *rasm.Base, width float32) float32 {
	c := rasm.Constraints{MinWidth: width, MaxWidth: width, MinHeight: n.LayoutRect.H(), MaxHeight: rasm.Unbounded}
	if n.extent > 0 {
		c = rasm.Tight(width, max(n.LayoutRect.H(), n.extent))
	}

	_, height := rasm.Layout(kid, rd, c)

	return height
}

// ViewportDamage returns the changed scrollbar lane once layout has settled.
func (n *Viewport) ViewportDamage() image.Rectangle {
	owner := n.OwnerBase()
	thumb := n.thumbBounds(rasm.RendererOf(owner))

	if thumb == n.lastThumb {
		return image.Rectangle{}
	}

	lane := n.lastThumb.Union(thumb)

	n.lastThumb = thumb
	lane.Min.Y, lane.Max.Y = owner.Y, owner.Y+owner.H

	return lane
}

// Hit routes pointer input to the scrollbar or the visible content.
func (n *Viewport) Hit(x, y int) *rasm.Base {
	owner := n.OwnerBase()
	rd := rasm.RendererOf(owner)

	if lane := n.laneWidth(rd); lane > 0 && x >= owner.X+owner.W-lane {
		return owner
	}

	for _, kid := range owner.ChildBases() {
		if hit := rasm.Hit(kid, x, y); hit != nil {
			return hit
		}
	}

	return nil
}

// Press jumps to a track click and records the starting offset for dragging.
func (n *Viewport) Press(e *input.Event) int {
	owner := n.OwnerBase()
	rd := rasm.RendererOf(owner)
	top, size := n.thumb(rd)

	if float32(e.Y) < top || float32(e.Y) >= top+size {
		frac := (float32(e.Y-owner.Y) - size/2) / max(1, float32(owner.H)-size)
		n.scrollTo(int(scalar.Clamp(frac, 0, 1) * float32(n.maxScroll())))
	}

	n.dragStart = n.Scroll

	return 1
}

// Drag translates vertical thumb movement into a content offset.
func (n *Viewport) Drag(e *input.Event) int {
	owner := n.OwnerBase()
	rd := rasm.RendererOf(owner)
	_, size := n.thumb(rd)
	delta := float64(e.Dy) * float64(n.maxScroll()) / float64(max(1, float32(owner.H)-size))
	n.scrollTo(int(float64(n.dragStart) + delta))

	return 1
}

// Wheel scrolls by pixel distance or discrete wheel steps.
func (n *Viewport) Wheel(e *input.Event) int {
	owner := n.OwnerBase()

	if e.Mods&(input.Ctrl|input.Shift) != 0 {
		return 0
	}

	rd := rasm.RendererOf(owner)
	old := n.Scroll
	px := e.WheelY // exact pixel distance if available, otherwise a step
	step := e.Delta * rd.Unit() * 2

	if px != 0 {
		step = rasm.ScrollTake(&n.wheelRem, px)
	}

	n.scrollTo(n.Scroll - step)

	atEnd := rasm.ScrollAtEnd(n.Scroll, n.maxScroll(), px)
	if atEnd {
		n.wheelRem = 0 // at the end it scrolls toward: the leftover is not carried
	}

	return scalar.Btoi(n.Scroll != old || (px != 0 && !atEnd))
}

// DrawTree clips the child to the viewport and paints the scrollbar.
func (n *Viewport) DrawTree(rd *rasm.Renderer) {
	owner := n.OwnerBase()
	r := rasm.Pixels(owner.X, owner.Y, owner.W, owner.H)

	if !rd.ClipVisible(r) {
		return
	}

	rd.ClipPush(owner.X, owner.Y, owner.W, owner.H)
	defer rd.ClipPop()

	for _, kid := range owner.ChildBases() {
		rasm.DrawTree(kid, rd)
	}

	if thumb := n.thumbBounds(rd); !thumb.Empty() {
		bw := thumb.Dx()
		track := rasm.Pixels(owner.X+owner.W-bw*3/4, owner.Y, bw/2, owner.H)
		slider := rasm.Pixels(track.Min.X, thumb.Min.Y+1, bw/2, thumb.Dy()-2)
		DrawTrack(rd, owner, track, slider)
	}
}

func (n *Viewport) content() *rasm.Base {
	for _, kid := range n.OwnerBase().ChildBases() {
		return kid
	}

	return nil
}

func (n *Viewport) contentHeight() float32 {
	if n.extent > 0 {
		return n.extent
	}

	kid := n.content()
	if kid == nil {
		return 0
	}

	return kid.LayoutRect.H()
}

func (n *Viewport) maxScroll() int {
	return n.scrollLimit(n.contentHeight())
}

func (n *Viewport) scrollLimit(height float32) int {
	owner := n.OwnerBase()

	return max(0, scalar.IRound(owner.LayoutRect.Ymin+height)-(owner.Y+owner.H))
}

// laneWidth reserves a lane only while the content scrolls.
func (n *Viewport) laneWidth(rd *rasm.Renderer) int {
	owner := n.OwnerBase()
	if n.maxScroll() > 0 {
		return owner.X + owner.W - scalar.IRound(owner.LayoutRect.Xmax-BarWidth(rd))
	}

	return 0
}

func (n *Viewport) thumb(rd *rasm.Renderer) (top, height float32) {
	owner := n.OwnerBase()
	ch := max(1, n.contentHeight())
	ms := n.maxScroll()
	th := max(rd.LayoutUnit(), float32(owner.H)*min(1, float32(owner.H)/ch))
	frac := float32(n.Scroll) / float32(max(1, ms))

	return float32(owner.Y) + (float32(owner.H)-th)*frac, th
}

func (n *Viewport) thumbBounds(rd *rasm.Renderer) image.Rectangle {
	bw := n.laneWidth(rd)
	if bw <= 0 {
		return image.Rectangle{}
	}

	owner := n.OwnerBase()
	top, height := n.thumb(rd)

	return rasm.Pixels(owner.X+owner.W-bw, int(top), bw, int(height))
}

func (n *Viewport) scrollTo(v int) {
	v = scalar.Clamp(v, 0, n.maxScroll())
	if v != n.Scroll {
		n.SetScroll(v)
	}
}
