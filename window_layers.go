// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"
)

type hitMode int

type windowLayers struct {
	owner        *Context
	Root         *Base
	viewport     rootViewport
	Layers       LayerStack
	touchOverlay *Base
	Popups       PopupStack
	hoverLayer   HoverLayer

	viewsPending bool // live view subscriptions or undelivered configure events
}

const (
	pointerHit hitMode = iota
	inspectHit
	wheelHit
)

func (l *windowLayers) mountWindow(ctx *Context, w Widget) {
	l.owner = ctx
	l.Layers.ctx = ctx
	l.Popups.ctx = ctx

	root := InitWidget(w)
	if root == nil || root.parent != nil || root.ctxRoot != nil {
		return
	}

	l.Root = root
	l.Layers.AddAt(root, rootLayer)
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
	if old != nil {
		l.Layers.unlink(old)
	}

	if header != nil {
		l.Layers.AddAt(header, headerLayer)
	}

	if old != nil {
		l.detachRoot(old)
	}

	l.Layers.changed()
}

func (l *windowLayers) detachRoot(n *Base) {
	ctx := l.owner
	ctx.dropLift(n)
	ctx.forget(n)
	ctx.damageForget(n, false)

	n.ctxRoot = nil
	ctx.stopTreeMotions(n)
}

func (l *windowLayers) removeRoot(n *Base) bool {
	if n.ctxRoot == nil {
		return false
	}

	l.Layers.unlink(n)

	switch n {
	case l.Root:
		l.Root = nil
	case l.viewport.header:
		l.viewport.header = nil
	}

	return true
}

func (l *windowLayers) detachWindow() {
	for root := range l.mounted {
		if root.ctxRoot == l.owner {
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
	l.Layers.AddAt(layer, touchLayer)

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
	l.Layers.AddPassiveAt(n, hoverLayer)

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
	l.Layers.unlink(layer)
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
func (l *windowLayers) mounted(yield func(*Base, LayerPosition) bool) {
	for pos := range positionCount {
		switch pos {
		case popupLayer:
			pos = hoverLayer
		case hoverLayer:
			pos = popupLayer
		default:
		}

		if l.owner == nil || !l.Layers.visit(pos, yield) {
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

func (l *windowLayers) paintOrder(yield func(*Base, LayerPosition) bool) {
	for pos := range positionCount {
		if pos == touchLayer {
			l.touchLayer()
		}

		if l.owner == nil || !l.Layers.visit(pos, yield) {
			return
		}
	}
}

func (l *windowLayers) arrangeLayers(w, h int, rd *Renderer) {
	for layer, kind := range l.paintOrder {
		switch kind {
		case rootLayer, headerLayer:
			l.viewport.arrange(layer, rd)
		case popupLayer:
			if rd.Ctx.closed {
				return
			}

			PopupPlace(layer, w, h)
		case hoverLayer:
			if layer.Visible() {
				l.hoverLayer.PlaceHover(rd)
			}
		default:
			b := l.Layers.policy[layer].bounds
			if b == (Rect{}) {
				b = R(0, 0, float32(w), float32(h))
			}

			Arrange(layer, b.Xmin, b.Ymin, b.W(), b.H(), rd)
		}
	}
}

func (l *windowLayers) drawLayers(frame *renderFrame) {
	for layer, kind := range l.paintOrder {
		switch kind {
		case rootLayer, headerLayer:
			l.viewport.draw(layer, frame.width, frame.height, frame.renderer)
		default:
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
	return l.targetAt(x, y, grab, lift, pointerHit, BeforeRoot)
}

func (l *windowLayers) inspectAt(x, y int) *Base {
	return l.targetAt(x, y, nil, DragOverlay{}, inspectHit, BeforeRoot)
}

func (l *windowLayers) targetAt(x, y int, grab *Base, lift DragOverlay, mode hitMode, floor LayerPosition) *Base {
	ctx := l.owner
	for root, pos := range l.Layers.interactive {
		if pos < floor {
			break
		}

		if pos == rootLayer && y < ctx.HeaderHeight() || pos == touchLayer && !grab.IsWithin(root) {
			continue
		}

		target := layerTarget(root, x, y, lift, mode)
		if root.Ctx() != ctx {
			continue
		}

		blocked := mode != inspectHit && pos == popupLayer && root.Contains(x, y)
		if target != nil || pos == touchLayer || blocked {
			return target
		}
	}

	return nil
}

func layerTarget(root *Base, x, y int, lift DragOverlay, mode hitMode) *Base {
	if mode == inspectHit {
		return deepest(root, x, y)
	}

	if lift.Node.IsWithin(root) {
		if hit := lift.hit(x, y); hit != nil {
			return hit
		}
	}

	target := Hit(root, x, y)
	if target == nil && mode == wheelHit {
		target = deepest(root, x, y)
	}

	if target.IsWithin(lift.Node) {
		return nil
	}

	return target
}
