// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import "image"

type hitMode int

type windowLayers struct {
	owner    *Context
	viewport rootViewport
	Layers   LayerStack
	Popups   PopupStack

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

	l.Layers.AddAt(w, LayerRoot)
}

func (l *windowLayers) acceptsLayer(pos LayerPosition, n, anchor *Base, passive bool) bool {
	ctx := l.owner

	switch pos {
	case LayerRoot, LayerHeader:
		return anchor == nil && l.Layers.Len(pos) == 0
	case LayerTouch:
		return !passive && anchor != nil && anchor == ctx.Focus && l.Layers.Len(pos) == 0 &&
			ctx.Modal == nil && l.Popups.Len() == 0
	case LayerHover:
		_, places := n.widget.(HoverLayer)

		return places && passive && anchor != nil && l.canStartHover()
	case LayerPopup:
		return !passive && l.Popups.canAnchor(anchor)
	default:
		return true
	}
}

func (l *windowLayers) layerMounted(pos LayerPosition, n *Base) {
	ctx := l.owner

	switch pos {
	case LayerPopup:
		l.Popups.opened(n)
	case LayerHover:
		placeHover(n, CtxRenderer(ctx))
	case LayerTouch:
		ctx.LayoutDirty = true
		ctx.Request()
	default:
		l.Layers.changed()
	}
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

	old := ctx.Header()
	if header == old || header != nil && (header.parent != nil || header.ctxRoot != nil) {
		return
	}

	if old != nil {
		l.Layers.unlink(old)
	}

	if header != nil {
		l.Layers.AddAt(header, LayerHeader)
	}

	if old != nil {
		l.detachRoot(old)
	}

	if header == nil {
		l.Layers.changed()
	}
}

func (l *windowLayers) detachRoot(n *Base) {
	ctx := l.owner
	ctx.dropLift(n)
	ctx.forget(n)
	ctx.damageForget(n, false)

	n.ctxRoot = nil
	n.parent = nil
	ctx.stopTreeMotions(n)
}

func (l *windowLayers) removeRoot(n *Base) bool {
	if n.ctxRoot == nil {
		return false
	}

	l.Layers.unlink(n)

	return true
}

func (l *windowLayers) detachWindow() {
	for root := range l.mounted {
		l.owner.pauseVirtualFrames(root)

		root.ctxRoot = nil
		root.parent = nil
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

	if ctx.Focus != n || ctx.Modal != nil || l.Popups.Len() != 0 {
		return false
	}

	return l.Layers.AddAt(layer, LayerTouch, n)
}

func (l *windowLayers) hideTouchOverlay() {
	layer := l.Layers.At(LayerTouch, 0)
	if layer == nil {
		return
	}

	ctx := l.owner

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
	layer := l.Layers.At(LayerTouch, 0)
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

	l.Layers.AddPassiveAt(n, LayerHover, owner)
}

func (l *windowLayers) canStartHover() bool {
	return l.owner != nil && !l.owner.closed && l.owner.HoverLayer() == nil && l.owner.Grab == nil
}

func (l *windowLayers) dropHover(popup bool) int {
	layer := l.Layers.At(LayerHover, 0)
	if layer == nil {
		return 0
	}

	ctx := l.owner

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
	case l.Layers.At(LayerTouch, 0):
		l.hideTouchOverlay()
	case l.Layers.At(LayerHover, 0):
		l.dropHover(false)
	case l.owner.Modal:
		l.owner.EndModal()
	default:
		if i := l.Popups.Index(n); i >= 0 {
			l.Popups.CloseAfter(l.Popups.At(i - 1))
		} else if l.Layers.Remove(n) {
			n.Free()
		}
	}
}

func (l *windowLayers) dismissOriginalHover(hover *Base) {
	if hover != nil && l.Layers.At(LayerHover, 0) == hover {
		l.dropHover(false)
	}
}

func (l *windowLayers) forgetHover(subtree *Base) {
	if layer := l.Layers.At(LayerHover, 0); layer != nil && layer.parent.IsWithin(subtree) {
		l.dropHover(false)
	}
}

func (l *windowLayers) forgetOverlays(subtree *Base, suppression bool) {
	l.forgetHover(subtree)

	if suppression && !subtree.layoutHidden {
		return
	}

	if layer := l.Layers.At(LayerTouch, 0); layer != nil && layer.parent.IsWithin(subtree) {
		l.hideTouchOverlay()
	}

	for root := range l.Layers.AppRoots {
		if root.parent.IsWithin(subtree) {
			l.Layers.Remove(root)
		}
	}
}

func (l *windowLayers) hasOverlays() bool {
	return l.Layers.Len(LayerTouch)+l.Layers.Len(LayerHover)+l.Popups.Len() != 0
}

// Layers draw independently of their anchors' clips.
func (l *windowLayers) layerRoot(n *Base) bool {
	_, i := l.Layers.Position(n)

	return i >= 0
}

// mounted preserves frame order, with passive hover before the popup stack.
func (l *windowLayers) mounted(yield func(*Base, LayerPosition) bool) {
	l.Layers.walk(framePosition, func(item layer, pos LayerPosition) bool { return yield(item.root, pos) })
}

func (l *windowLayers) notifications() []notify {
	if !l.viewsPending {
		return nil
	}

	l.viewsPending = false

	var changed []notify

	for root, kind := range l.mounted {
		ready := kind != LayerTouch || root.W > 0 && root.H > 0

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

		if kind != LayerHover {
			ctx.damageMoved(root, true, kind == LayerPopup, window, window)
		}
	}
}

func (l *windowLayers) paintOrder(yield func(layer, LayerPosition) bool) {
	l.Layers.walk(nil, func(item layer, pos LayerPosition) bool {
		if pos == LayerTouch && l.touchLayer() != item.root {
			return true
		}

		return yield(item, pos)
	})
}

func (l *windowLayers) arrangeLayers(w, h int, rd *Renderer) {
	for item, kind := range l.paintOrder {
		layer := item.root

		switch kind {
		case LayerRoot, LayerHeader:
			l.viewport.arrange(layer, rd)
		case LayerPopup:
			if rd.Ctx.closed {
				return
			}

			PopupPlace(layer, w, h)
		case LayerHover:
			placeHover(layer, rd)
		default:
			b := item.bounds

			if b == (Rect{}) {
				b = R(0, 0, float32(w), float32(h))
			}

			Arrange(layer, b.Xmin, b.Ymin, b.W(), b.H(), rd)
		}
	}
}

func (l *windowLayers) drawLayers(frame *renderFrame) {
	for item, kind := range l.paintOrder {
		switch kind {
		case LayerRoot, LayerHeader:
			l.viewport.draw(item.root, frame.width, frame.height, frame.renderer)
		default:
			DrawTree(item.root, frame.renderer)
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

		if pos == LayerRoot && y < ctx.HeaderHeight() || pos == LayerTouch && !grab.IsWithin(root) {
			continue
		}

		target := layerTarget(root, x, y, lift, mode)
		if root.Ctx() != ctx {
			continue
		}

		blocked := mode != inspectHit && pos == LayerPopup && root.Contains(x, y)
		if target != nil || pos == LayerTouch || blocked {
			return target
		}
	}

	return nil
}

func framePosition(pos LayerPosition) LayerPosition {
	switch pos {
	case LayerPopup:
		return LayerHover
	case LayerHover:
		return LayerPopup
	default:
		return pos
	}
}

func placeHover(n *Base, rd *Renderer) {
	if hover, ok := n.widget.(HoverLayer); ok && n.Visible() {
		hover.PlaceHover(rd)
	}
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
