// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

type windowLayers struct {
	owner        *Context
	Root         *Base
	viewport     rootViewport
	touchOverlay *Base
	Popups       PopupStack
	hoverLayer   HoverLayer

	viewsPending bool // live view subscriptions or undelivered configure events
}

type layerKind int

const (
	viewportLayer layerKind = iota
	touchLayer
	hoverLayer
	popupLayer
)

func (l *windowLayers) mountWindow(ctx *Context, w Widget) {
	l.owner = ctx
	l.Popups.ctx = ctx

	root := InitWidget(w)
	if root == nil || root.parent != nil || root.ctxRoot != nil {
		return
	}

	l.Root = root
	root.ctxRoot = ctx
	ctx.mountTree(root)
}

func (l *windowLayers) setHeader(w Widget) {
	ctx := l.owner
	if ctx == nil || ctx.closed {
		return
	}

	header := InitWidget(w)
	if ctx.closed || header == nil && BaseOf(w) != nil {
		return
	}

	old := l.viewport.header
	if header == old || header != nil && (header.parent != nil || header.ctxRoot != nil) {
		return
	}

	l.viewport.header = header
	if header != nil {
		header.ctxRoot = ctx
		ctx.mountTree(header)
	}

	if old != nil {
		ctx.dropLift(old)
		ctx.forget(old)
		ctx.damageForget(old, false)

		old.ctxRoot = nil
		ctx.stopTreeMotions(old)
	}

	ctx.LayoutDirty = true
	ctx.FullDirty = true
	ctx.Request()
}

func (l *windowLayers) removeRoot(n *Base) bool {
	switch n {
	case l.Root:
		l.Root = nil
	case l.viewport.header:
		l.viewport.header = nil
	default:
		return false
	}

	return true
}

func (l *windowLayers) detachWindow() {
	for _, root := range [...]*Base{l.Root, l.viewport.header} {
		if root != nil && root.ctxRoot == l.owner {
			l.owner.pauseVirtualFrames(root)

			root.ctxRoot = nil
		}
	}

	*l = windowLayers{}
}

func (l *windowLayers) closeOverlays() {
	l.hideTouchOverlay()
	l.dropHover(false)
	l.Popups.CloseAll()
}

func (l *windowLayers) showTouchOverlay() bool {
	l.hideTouchOverlay()

	ctx := l.owner
	if ctx == nil || !ctx.canInteract(ctx.Focus) || ctx.Modal != nil || l.Popups.Len() != 0 {
		return false
	}

	n := ctx.Focus
	provider, ok := n.widget.(TouchOverlayProvider)

	if !ok {
		return false
	}

	layer := InitWidget(provider.TouchOverlay())
	if layer == nil || layer.parent != nil || layer.ctxRoot != nil {
		return false
	}

	if ctx.Focus != n || l.touchOverlay != nil || ctx.Modal != nil || l.Popups.Len() != 0 {
		return false
	}

	l.touchOverlay = layer
	layer.parent = n
	ctx.mountTree(layer)

	ctx.LayoutDirty = true
	ctx.Request()

	return true
}

func (l *windowLayers) hideTouchOverlay() {
	layer := l.touchOverlay
	if layer == nil {
		return
	}

	ctx := l.owner

	l.touchOverlay = nil
	l.detachOverlay(layer)
	layer.Free()

	ctx.FullDirty = true
	ctx.Request()
}

func (l *windowLayers) dismissTouchForInput() {
	if !l.Popups.touchOwned() {
		l.hideTouchOverlay()
	}
}

func (l *windowLayers) touchLayer() *Base {
	layer := l.touchOverlay
	if layer == nil {
		return nil
	}

	ctx := l.owner
	blocked := l.Popups.Len() != 0 && !l.Popups.touchOwned()

	if layer.parent != ctx.Focus || ctx.Modal != nil || blocked || ctx.IME.Composing() {
		l.hideTouchOverlay()

		return nil
	}

	return layer
}

func (l *windowLayers) startHover(immediate bool) {
	ctx := l.owner
	if !l.canStartHover() {
		return
	}

	// Passive siblings can share the same interactive target.
	target, x, y := ctx.Hover, ctx.PointerX, ctx.PointerY
	current := func() bool {
		return l.canStartHover() && ctx.Hover == target && ctx.PointerX == x && ctx.PointerY == y
	}

	owner, provider := ctx.hoverTargetAt(target)
	if owner == nil || !current() || owner.Ctx() != ctx {
		return
	}

	layer := provider.HoverOverlay(owner, immediate)
	n := InitWidget(layer)

	if n == nil || n.parent != nil || n.ctxRoot != nil {
		return
	}

	if !current() || owner.Ctx() != ctx {
		n.Free()

		return
	}

	l.hoverLayer = layer
	n.parent = owner
	ctx.mountTree(n)

	if BaseOf(l.hoverLayer) == n && n.Visible() {
		layer.PlaceHover(CtxRenderer(ctx))
	}
}

func (l *windowLayers) canStartHover() bool {
	return l.owner != nil && !l.owner.closed && l.hoverLayer == nil && l.owner.Grab == nil
}

func (l *windowLayers) dropHover(popup bool) int {
	layer := BaseOf(l.hoverLayer)
	if layer == nil {
		return 0
	}

	ctx := l.owner

	l.hoverLayer = nil
	l.detachOverlay(layer)

	defer layer.Free()

	if !layer.Visible() {
		return 0
	}

	margin := layer.Reach
	if popup {
		margin = 0
	}

	ctx.damageGrown(NodeRect(layer), margin)

	return 1
}

func (l *windowLayers) detachOverlay(layer *Base) {
	ctx := l.owner
	ctx.forget(layer)

	layer.parent = nil
	ctx.stopTreeMotions(layer)
}

func (l *windowLayers) releaseLayer(n *Base) {
	switch n {
	case l.touchOverlay:
		l.hideTouchOverlay()
	case BaseOf(l.hoverLayer):
		l.dropHover(false)
	case l.owner.Modal:
		l.owner.EndModal()
	default:
		if i := l.Popups.Index(n); i >= 0 {
			l.Popups.CloseAfter(l.Popups.At(i - 1))
		}
	}
}

func (l *windowLayers) dismissOriginalHover(hover *Base) {
	if hover != nil && BaseOf(l.hoverLayer) == hover {
		l.dropHover(false)
	}
}

func (l *windowLayers) forgetHover(subtree *Base) {
	if layer := BaseOf(l.hoverLayer); layer != nil && layer.parent.IsWithin(subtree) {
		l.dropHover(false)
	}
}

func (l *windowLayers) forgetOverlays(subtree *Base, suppression bool) {
	l.forgetHover(subtree)

	if suppression && !subtree.layoutHidden {
		return
	}

	if layer := l.touchOverlay; layer != nil && layer.parent.IsWithin(subtree) {
		l.hideTouchOverlay()
	}
}

func (l *windowLayers) hasOverlays() bool {
	return l.touchOverlay != nil || l.hoverLayer != nil || l.Popups.Len() != 0
}

// Layers draw independently of their anchors' clips.
func (l *windowLayers) layerRoot(n *Base) bool {
	return n == l.touchOverlay || n == BaseOf(l.hoverLayer) || l.Popups.Index(n) >= 0
}

// mounted preserves frame order, with passive hover before the popup stack.
func (l *windowLayers) mounted(yield func(*Base, layerKind) bool) {
	if l.Root != nil && !yield(l.Root, viewportLayer) {
		return
	}

	if header := l.viewport.header; header != nil && !yield(header, viewportLayer) {
		return
	}

	if l.touchOverlay != nil && !yield(l.touchOverlay, touchLayer) {
		return
	}

	if hover := BaseOf(l.hoverLayer); hover != nil && !yield(hover, hoverLayer) {
		return
	}

	for p := range l.Popups.active {
		if !yield(p, popupLayer) {
			return
		}
	}
}

func (l *windowLayers) notifications() []notify {
	if !l.viewsPending {
		return nil
	}

	l.viewsPending = false

	var changed []notify

	for root, kind := range l.mounted {
		ready := kind != touchLayer || root.W > 0 && root.H > 0

		changed = appendNotifications(changed, root, &l.viewsPending, ready)
	}

	return changed
}

func (l *windowLayers) damageLayers(window image.Rectangle) {
	ctx := l.owner
	for root, kind := range l.mounted {
		if ctx.closed {
			return
		}

		if kind != hoverLayer {
			ctx.damageMoved(root, true, kind == popupLayer, window, window)
		}
	}
}

// The viewport places and paints its header even when there is no scrolling root.
func (l *windowLayers) paintOrder(yield func(*Base, layerKind) bool) {
	if !yield(l.Root, viewportLayer) {
		return
	}

	if layer := l.touchLayer(); layer != nil && !yield(layer, touchLayer) {
		return
	}

	for p := range l.Popups.active {
		if !yield(p, popupLayer) {
			return
		}
	}

	if hover := BaseOf(l.hoverLayer); hover != nil {
		yield(hover, hoverLayer)
	}
}

func (l *windowLayers) arrangeLayers(w, h int, rd *Renderer) {
	for layer, kind := range l.paintOrder {
		switch kind {
		case viewportLayer:
			l.viewport.arrange(layer, rd)
		case touchLayer:
			Arrange(layer, 0, 0, float32(w), float32(h), rd)
		case popupLayer:
			if rd.Ctx.closed {
				return
			}

			PopupPlace(layer, w, h)
		case hoverLayer:
			if layer.Visible() {
				l.hoverLayer.PlaceHover(rd)
			}
		}
	}
}

func (l *windowLayers) drawLayers(frame *renderFrame) {
	for layer, kind := range l.paintOrder {
		if kind == viewportLayer {
			l.viewport.draw(layer, frame.width, frame.height, frame.renderer)
		} else {
			DrawTree(layer, frame.renderer)
		}
	}
}

func (l *windowLayers) popupAt(x, y int, except *Base) *Base {
	for p := range l.Popups.frontToBack {
		if p != except && p.Contains(x, y) {
			return p
		}
	}

	return nil
}

func (l *windowLayers) hitAt(x, y int, grab *Base, lift DragOverlay) *Base {
	if p := l.popupAt(x, y, nil); p != nil {
		return Hit(p, x, y)
	}

	if layer := l.touchOverlay; layer != nil && grab.IsWithin(layer) {
		return Hit(layer, x, y)
	}

	if lift.Node == nil || y < scalar.IRound(l.viewport.headerH) && !lift.Node.IsWithin(l.viewport.header) {
		return l.viewport.hit(l.Root, x, y)
	}

	if hit := lift.hit(x, y); hit != nil {
		return hit
	}

	under := l.viewport.hit(l.Root, x, y)
	if under.IsWithin(lift.Node) {
		return nil
	}

	return under
}

func (l *windowLayers) inspectAt(x, y int) *Base {
	for p := range l.Popups.frontToBack {
		if n := deepest(p, x, y); n != nil {
			return n
		}
	}

	if header := l.viewport.header; header != nil && header.Contains(x, y) {
		return deepest(header, x, y)
	}

	return l.viewport.deepest(l.Root, x, y)
}
