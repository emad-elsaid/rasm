// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"
	"slices"
)

type hitMode int

type windowLayers struct {
	owner    *Context
	viewport rootViewport
	Layers   LayerStack
	Popups   PopupStack

	rootGroup, headerGroup, touchGroup, hoverGroup LayerGroup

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
	ctx.MountRoot(w, LayerRoot)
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

	if header != nil {
		if !l.Layers.Mount(Layer{
			Widget: header, Position: LayerHeader, Group: &ctx.headerGroup, Place: ctx.viewport.placeHeader,
		}) {
			return
		}
	}

	if old != nil {
		l.Layers.Remove(old)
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
	return l.Layers.Remove(n)
}

func (l *windowLayers) detachWindow() {
	for root := range l.mounted {
		l.owner.pauseVirtualFrames(root)
		l.Layers.Remove(root)
	}

	*l = windowLayers{}
}

func (l *windowLayers) closeOverlays() {
	l.hideTouchOverlay()
	l.dropHover()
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

	return ctx.MountTouch(layer, LayerTouch, n)
}

func (l *windowLayers) hideTouchOverlay() {
	if l.owner == nil {
		return
	}

	layer := l.touchRoot()
	if layer == nil {
		return
	}

	ctx := l.owner

	l.Layers.Remove(layer)

	ctx.FullDirty = true
	ctx.Request()
}

func (l *windowLayers) dismissTouchForInput() {
	if !l.Popups.touchOwned() {
		l.hideTouchOverlay()
	}
}

func (l *windowLayers) touchLayer() *Base {
	layer := l.touchRoot()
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

	ctx.MountHover(n, LayerHover, owner)
}

func (l *windowLayers) canStartHover() bool {
	return l.owner != nil && !l.owner.closed && l.hoverLayer() == nil && l.owner.Grab == nil
}

func (l *windowLayers) touchRoot() *Base {
	return l.Layers.GroupAt(&l.touchGroup, 0)
}

func (l *windowLayers) hoverLayer() *Base {
	return l.Layers.GroupAt(&l.hoverGroup, 0)
}

func (l *windowLayers) dropHover() int {
	if l.owner == nil {
		return 0
	}

	layer := l.hoverLayer()
	if layer == nil {
		return 0
	}

	visible := layer.Visible()
	l.Layers.Remove(layer)

	if visible {
		return 1
	}

	return 0
}

func (l *windowLayers) releaseLayer(n *Base) {
	if n == l.owner.Modal {
		l.owner.EndModal()
	} else if l.Layers.Remove(n) && n.Ctx() == nil {
		n.Free()
	}
}

func (l *windowLayers) dismissOriginalHover(hover *Base) {
	if hover != nil && l.hoverLayer() == hover {
		l.dropHover()
	}
}

func (l *windowLayers) forgetHover(subtree *Base) {
	if layer := l.hoverLayer(); layer != nil && layer.parent.IsWithin(subtree) {
		l.dropHover()
	}
}

func (l *windowLayers) forgetOverlays(subtree *Base, suppression bool) {
	l.forgetHover(subtree)

	if suppression && !subtree.layoutHidden {
		return
	}

	if layer := l.touchRoot(); layer != nil && layer.parent.IsWithin(subtree) {
		l.hideTouchOverlay()
	}

	for root := range l.mounted {
		if suppression && !subtree.layoutHidden {
			return
		}

		if l.Popups.Index(root) < 0 && root.parent != nil && root.parent.IsWithin(subtree) {
			l.Layers.Remove(root)
		}
	}
}

// Layers draw independently of their anchors' clips.
func (l *windowLayers) layerRoot(n *Base) bool {
	_, i := l.Layers.Position(n)

	return i >= 0
}

// mounted preserves hover-before-popup frame callbacks independently of paint order.
func (l *windowLayers) mounted(yield func(*Base, *Layer) bool) {
	hover := l.hoverLayer()
	_, hoverIndex := l.Layers.Position(hover)
	var carry *Layer
	for i, item := range l.Layers.items {
		if item == nil {
			continue
		}
		root := item.root()
		if i < hoverIndex && l.Popups.Index(root) >= 0 {
			if carry == nil {
				carry = item
				item = l.Layers.entry(hover)
			} else {
				item, carry = carry, item
			}
		} else if root == hover && carry != nil {
			item, carry = carry, nil
		}
		if item != nil && l.Layers.entry(item.root()) == item && !yield(item.root(), item) {
			return
		}
	}
	if carry != nil && l.Layers.entry(carry.root()) == carry {
		yield(carry.root(), carry)
	}
}

func (l *windowLayers) notifications() []notify {
	if !l.viewsPending {
		return nil
	}

	l.viewsPending = false

	var changed []notify

	for root := range l.mounted {
		ready := root != l.touchRoot() || root.W > 0 && root.H > 0

		changed = appendNotifications(changed, root, &l.viewsPending, ready)
	}

	return changed
}

func (l *windowLayers) damageLayers(window image.Rectangle) {
	ctx := l.owner
	for root := range l.mounted {
		if ctx.closed {
			return
		}

		if root != l.hoverLayer() {
			ctx.damageMoved(root, true, l.Popups.Index(root) >= 0, window, window)
		}
	}
}

func (l *windowLayers) arrangeLayers(w, h int, rd *Renderer) {
	l.touchLayer()
	var deferred []*Layer
	for item := range l.Layers.walk {
		if rd.Ctx.closed {
			return
		}
		if item.Anchor != nil && item.Place != nil && item.Bounds == (Rect{}) {
			deferred = append(deferred, item)
			continue
		}
		l.arrangeLayer(item, w, h, rd)
	}
	slices.SortStableFunc(deferred, func(a, b *Layer) int {
		depth := func(item *Layer) int {
			n := 0
			for p := BaseOf(item.Anchor); p != nil; p = p.parent {
				n++
			}
			return n
		}
		return depth(a) - depth(b)
	})
	for _, item := range deferred {
		if !rd.Ctx.closed && l.Layers.entry(item.root()) == item {
			l.arrangeLayer(item, w, h, rd)
		}
	}
}

func (l *windowLayers) arrangeLayer(item *Layer, w, h int, rd *Renderer) {
	root := item.root()
	old := root.LayoutRect

	switch {
	case item.Bounds != (Rect{}):
		b := item.Bounds
		Arrange(root, b.Xmin, b.Ymin, b.W(), b.H(), rd)
	case item.Place != nil:
		item.Place(root, rd)
	default:
		Arrange(root, 0, 0, float32(w), float32(h), rd)
	}

	if root == l.hoverLayer() && old != root.LayoutRect && root.Ctx() == rd.Ctx {
		rd.Ctx.damageGrown(old.Snap(), root.Reach)
		rd.Ctx.damageGrown(root.LayoutRect.Snap(), root.Reach)
	}
}

func (l *windowLayers) drawLayers(frame *renderFrame) {
	l.touchLayer()
	for item := range l.Layers.walk {
		root := item.root()
		if root == l.owner.Root() {
			clip := l.viewport.clip(l.owner)
			frame.renderer.ClipPush(clip.Min.X, clip.Min.Y, clip.Dx(), clip.Dy())
			DrawTree(root, frame.renderer)
			frame.renderer.ClipPop()
			if l.Layers.entry(root) == item {
				l.viewport.drawScrollbar(l.owner.WinW, l.owner.WinH, frame.renderer)
			}
		} else {
			DrawTree(root, frame.renderer)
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
	l.touchLayer()
	for _, item := range slices.Backward(l.Layers.items) {
		if item == nil || item.Input == LayerPassive {
			continue
		}
		root := item.root()
		if root == stop {
			break
		}

		if item.Input == LayerGrab && !grab.IsWithin(root) {
			continue
		}

		if root == l.owner.Root() && !image.Pt(x, y).In(l.viewport.clip(l.owner)) {
			continue
		}

		target := layerTarget(root, x, y, lift, mode)
		if l.Layers.entry(root) != item {
			continue
		}

		blocked := mode != inspectHit && item.Input == LayerBlock && root.Visible() &&
			!root.clipExcludes(x, y) && root.Contains(x, y)
		if target != nil || item.Input == LayerGrab || blocked {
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
