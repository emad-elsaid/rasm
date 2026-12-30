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

	l.Layers.AddAt(w, LayerRoot, RootRole)
}

func (l *windowLayers) acceptsLayer(pos LayerPosition, role LayerRole, n, anchor *Base, passive bool) bool {
	ctx := l.owner

	switch role {
	case RootRole, HeaderRole:
		return anchor == nil && l.Layers.RoleAt(role, 0) == nil
	case TouchRole:
		return !passive && anchor != nil && anchor == ctx.Focus && l.Layers.RoleAt(role, 0) == nil &&
			ctx.Modal == nil && l.Popups.Len() == 0
	case HoverRole:
		_, places := n.widget.(HoverLayer)

		return places && passive && anchor != nil && l.canStartHover()
	case PopupRole:
		return !passive && anchor != nil && l.Popups.prepare(n, anchor, pos)
	default:
		return true
	}
}

func (l *windowLayers) canMoveLayer(item layer, to LayerPosition) bool {
	if item.role != PopupRole {
		return true
	}

	for peer, pos := range l.Layers.byRole(PopupRole) {
		if peer.root == item.root {
			continue
		}

		if pos < to && peer.root.IsWithin(item.root) || pos > to && item.root.IsWithin(peer.root) {
			return false
		}
	}

	return true
}

func (l *windowLayers) layerMounted(role LayerRole, n *Base) {
	ctx := l.owner

	switch role {
	case PopupRole:
		l.Popups.opened(n)
	case HoverRole:
		placeHover(n, CtxRenderer(ctx))
	case TouchRole:
		ctx.LayoutDirty = true
		ctx.reflow = true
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
		l.Layers.AddAt(header, LayerHeader, HeaderRole)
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

	return l.Layers.AddAt(layer, LayerTouch, TouchRole, n)
}

func (l *windowLayers) hideTouchOverlay() {
	layer := l.Layers.RoleAt(TouchRole, 0)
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
	layer := l.Layers.RoleAt(TouchRole, 0)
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

	l.Layers.AddPassiveAt(n, LayerHover, HoverRole, owner)
}

func (l *windowLayers) canStartHover() bool {
	return l.owner != nil && !l.owner.closed && l.owner.HoverLayer() == nil && l.owner.Grab == nil
}

func (l *windowLayers) dropHover(popup bool) int {
	layer := l.Layers.RoleAt(HoverRole, 0)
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

func (l *windowLayers) removeLayer(item layer) {
	switch item.role {
	case TouchRole:
		l.hideTouchOverlay()
	case HoverRole:
		l.dropHover(false)
	case PopupRole:
		l.Popups.closeTo(l.Popups.Index(item.root), nil)
	default:
		l.Layers.unlink(item.root)
		l.detachRoot(item.root)
		l.Layers.changed()
	}
}

func (l *windowLayers) releaseLayer(n *Base) {
	if n == l.owner.Modal {
		l.owner.EndModal()
	} else if l.Layers.Remove(n) && n.Ctx() == nil {
		n.Free()
	}
}

func (l *windowLayers) dismissOriginalHover(hover *Base) {
	if hover != nil && l.Layers.RoleAt(HoverRole, 0) == hover {
		l.dropHover(false)
	}
}

func (l *windowLayers) forgetHover(subtree *Base) {
	if layer := l.Layers.RoleAt(HoverRole, 0); layer != nil && layer.parent.IsWithin(subtree) {
		l.dropHover(false)
	}
}

func (l *windowLayers) forgetOverlays(subtree *Base, suppression bool) {
	l.forgetHover(subtree)

	if suppression && !subtree.layoutHidden {
		return
	}

	if layer := l.Layers.RoleAt(TouchRole, 0); layer != nil && layer.parent.IsWithin(subtree) {
		l.hideTouchOverlay()
	}

	for root, role := range l.mounted {
		if suppression && !subtree.layoutHidden {
			return
		}

		if role != PopupRole && root.parent.IsWithin(subtree) {
			l.Layers.Remove(root)
		}
	}
}

// Layers draw independently of their anchors' clips.
func (l *windowLayers) layerRoot(n *Base) bool {
	_, i := l.Layers.Position(n)

	return i >= 0
}

// mounted preserves frame order, with passive hover before the popup stack.
func (l *windowLayers) mounted(yield func(*Base, LayerRole) bool) {
	if l.Layers.RoleAt(HoverRole, 0) == nil || l.Layers.RoleAt(PopupRole, 0) == nil {
		l.Layers.walk(func(item layer, _ LayerPosition) bool { return yield(item.root, item.role) })

		return
	}

	var items []layer

	l.Layers.walk(func(item layer, _ LayerPosition) bool {
		items = append(items, item)

		return true
	})

	for i, item := range items {
		if item.role == HoverRole {
			cursor := i

			for j := i - 1; j >= 0; j-- {
				if items[j].role == PopupRole {
					items[cursor], items[j] = items[j], items[cursor]
					cursor = j
				}
			}

			break
		}
	}

	for _, item := range items {
		if _, i := l.Layers.Position(item.root); i >= 0 && !yield(item.root, item.role) {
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
		ready := kind != TouchRole || root.W > 0 && root.H > 0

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

		if kind != HoverRole {
			ctx.damageMoved(root, true, kind == PopupRole, window, window)
		}
	}
}

func (l *windowLayers) paintOrder(yield func(layer) bool) {
	l.Layers.walk(func(item layer, _ LayerPosition) bool {
		if item.role == TouchRole && l.touchLayer() != item.root {
			return true
		}

		return yield(item)
	})
}

func (l *windowLayers) arrangeLayers(w, h int, rd *Renderer) {
	for item := range l.paintOrder {
		if rd.Ctx.closed {
			return
		}

		if item.bounds == (Rect{}) && (item.role == PopupRole || item.role == HoverRole) {
			continue
		}

		l.arrangeLayer(item, w, h, rd)
	}

	for _, role := range []LayerRole{PopupRole, HoverRole} {
		if l.Layers.findRole(role, 0) == nil {
			continue
		}

		for item := range l.Layers.byRole(role) {
			if rd.Ctx.closed {
				return
			}

			if item.bounds == (Rect{}) {
				l.arrangeLayer(item, w, h, rd)
			}
		}
	}
}

func (l *windowLayers) arrangeLayer(item layer, w, h int, rd *Renderer) {
	root := item.root
	old := NodeRect(root)

	switch {
	case item.bounds != (Rect{}):
		b := item.bounds
		Arrange(root, b.Xmin, b.Ymin, b.W(), b.H(), rd)
	case item.role == RootRole || item.role == HeaderRole:
		l.viewport.arrange(root, item.role, rd)
	case item.role == PopupRole:
		popupPlaceAuto(root, w, h, rd)
	case item.role == HoverRole:
		placeHover(root, rd)
	default:
		Arrange(root, 0, 0, float32(w), float32(h), rd)
	}

	if item.role == HoverRole && old != NodeRect(root) && root.Ctx() == rd.Ctx {
		rd.Ctx.damageGrown(old, root.Reach)
		rd.Ctx.damageGrown(NodeRect(root), root.Reach)
	}
}

func (l *windowLayers) drawLayers(frame *renderFrame) {
	for item := range l.paintOrder {
		if item.role == RootRole && item.bounds == (Rect{}) {
			l.viewport.draw(item.root, frame.width, frame.height, frame.renderer)
		} else {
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
	return l.targetAt(x, y, grab, lift, pointerHit, nil)
}

func (l *windowLayers) inspectAt(x, y int) *Base {
	return l.targetAt(x, y, nil, DragOverlay{}, inspectHit, nil)
}

func (l *windowLayers) targetAt(x, y int, grab *Base, lift DragOverlay, mode hitMode, stop *Base) *Base {
	ctx := l.owner
	for item := range l.Layers.interactive {
		root := item.root
		if root == stop {
			break
		}

		if item.role == RootRole && item.bounds == (Rect{}) && y < ctx.HeaderHeight() {
			continue
		}

		if item.role == TouchRole && !grab.IsWithin(root) {
			continue
		}

		target := layerTarget(root, x, y, lift, mode)
		if root.Ctx() != ctx {
			continue
		}

		blocked := mode != inspectHit && item.role == PopupRole && root.Contains(x, y)
		if target != nil || item.role == TouchRole || blocked {
			return target
		}
	}

	return nil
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
