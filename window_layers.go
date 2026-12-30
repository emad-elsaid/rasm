// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"cmp"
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
	hoverPopup                                     bool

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

	return ctx.MountTouch(layer, LayerTouch, n)
}

func (l *windowLayers) hideTouchOverlay() {
	if l.owner == nil {
		return
	}
	layer := l.owner.touchRoot()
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
	layer := l.owner.touchRoot()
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
	return l.owner != nil && !l.owner.closed && l.owner.HoverLayer() == nil && l.owner.Grab == nil
}

func (l *windowLayers) dropHover(popup bool) int {
	if l.owner == nil {
		return 0
	}
	layer := l.owner.HoverLayer()
	if layer == nil {
		return 0
	}
	visible := layer.Visible()
	previous := l.hoverPopup
	l.hoverPopup = popup
	l.Layers.Remove(layer)
	l.hoverPopup = previous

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
	if hover != nil && l.owner.HoverLayer() == hover {
		l.dropHover(false)
	}
}

func (l *windowLayers) forgetHover(subtree *Base) {
	if layer := l.owner.HoverLayer(); layer != nil && layer.parent.IsWithin(subtree) {
		l.dropHover(false)
	}
}

func (l *windowLayers) forgetOverlays(subtree *Base, suppression bool) {
	l.forgetHover(subtree)

	if suppression && !subtree.layoutHidden {
		return
	}

	if layer := l.owner.touchRoot(); layer != nil && layer.parent.IsWithin(subtree) {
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

// mounted preserves frame order among priority-bearing layers.
func (l *windowLayers) mounted(yield func(*Base, *Layer) bool) {
	last, inverted := 0, false

	l.Layers.walk(func(item *Layer, _ LayerPosition) bool {
		if item.FramePriority != 0 {
			if last != 0 && item.FramePriority < last {
				inverted = true
			}
			last = item.FramePriority
		}

		return true
	})

	if !inverted {
		l.Layers.walk(func(item *Layer, _ LayerPosition) bool { return yield(item.root(), item) })
		return
	}

	var items, ordered []*Layer

	l.Layers.walk(func(item *Layer, _ LayerPosition) bool {
		items = append(items, item)
		if item.FramePriority != 0 {
			ordered = append(ordered, item)
		}

		return true
	})
	slices.SortStableFunc(ordered, func(a, b *Layer) int { return cmp.Compare(a.FramePriority, b.FramePriority) })

	i := 0

	for _, item := range items {
		if item.FramePriority != 0 {
			item = ordered[i]
			i++
		}

		root := item.root()
		if l.Layers.entry(root) == item && !yield(root, item) {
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

	for root, item := range l.mounted {
		if item.Active != nil && !item.Active(root) {
			continue
		}
		if l.Layers.entry(root) != item {
			continue
		}
		ready := item.NotifyReady == nil || item.NotifyReady(root)
		if l.Layers.entry(root) != item {
			continue
		}

		changed = appendNotifications(changed, root, &l.viewsPending, ready)
	}

	return changed
}

func (l *windowLayers) damageLayers(window image.Rectangle) {
	ctx := l.owner
	for root, item := range l.mounted {
		if ctx.closed {
			return
		}

		if !item.OwnDamage {
			ctx.damageMoved(root, true, l.Popups.Index(root) >= 0, window, window)
		}
	}
}

func (l *windowLayers) paintOrder(yield func(*Layer) bool) {
	l.Layers.walk(func(item *Layer, _ LayerPosition) bool {
		root := item.root()
		if item.Active != nil && !item.Active(root) {
			return true
		}
		if l.Layers.entry(root) != item {
			return true
		}

		return yield(item)
	})
}

func (l *windowLayers) arrangeLayers(w, h int, rd *Renderer) {
	var deferred []*Layer

	for item := range l.paintOrder {
		if rd.Ctx.closed {
			return
		}

		if item.Anchor != nil && item.Place != nil && item.Bounds == (Rect{}) {
			deferred = append(deferred, item)

			continue
		}

		l.arrangeLayer(item, w, h, rd)
	}

	if len(deferred) == 0 {
		return
	}
	done := make(map[*Layer]bool)

	var place func(*Layer)

	place = func(item *Layer) {
		if done[item] || l.Layers.entry(item.root()) != item || rd.Ctx.closed {
			return
		}

		done[item] = true
		for _, parent := range deferred {
			if parent != item && BaseOf(item.Anchor).IsWithin(parent.root()) {
				place(parent)
			}
		}

		if l.Layers.entry(item.root()) == item &&
			(item.Active == nil || item.Active(item.root())) &&
			l.Layers.entry(item.root()) == item {
			l.arrangeLayer(item, w, h, rd)
		}
	}

	for _, item := range deferred {
		place(item)
	}
}

func (l *windowLayers) arrangeLayer(item *Layer, w, h int, rd *Renderer) {
	root := item.root()
	old := NodeRect(root)

	switch {
	case item.Bounds != (Rect{}):
		b := item.Bounds
		Arrange(root, b.Xmin, b.Ymin, b.W(), b.H(), rd)
	case item.Place != nil:
		item.Place(root, rd)
	default:
		Arrange(root, 0, 0, float32(w), float32(h), rd)
	}

	if item.OwnDamage && old != NodeRect(root) && root.Ctx() == rd.Ctx {
		rd.Ctx.damageGrown(old, root.Reach)
		rd.Ctx.damageGrown(NodeRect(root), root.Reach)
	}
}

func (l *windowLayers) drawLayers(frame *renderFrame) {
	for item := range l.paintOrder {
		root := item.root()
		if item.Clip != nil && item.Bounds == (Rect{}) {
			clip := item.Clip(l.owner)
			if l.Layers.entry(root) != item {
				continue
			}
			frame.renderer.ClipPush(clip.Min.X, clip.Min.Y, clip.Dx(), clip.Dy())
			DrawTree(root, frame.renderer)
			frame.renderer.ClipPop()
		} else {
			DrawTree(root, frame.renderer)
		}

		if l.Layers.entry(root) == item && item.AfterDraw != nil && item.Bounds == (Rect{}) {
			item.AfterDraw(root, frame.renderer)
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
		root := item.root()
		if root == stop {
			break
		}

		if item.Active != nil && !item.Active(root) {
			continue
		}
		if l.Layers.entry(root) != item {
			continue
		}
		if !l.layerContains(item, x, y) {
			continue
		}

		if item.GrabOnly && !grab.IsWithin(root) {
			continue
		}

		target := layerTarget(root, x, y, lift, mode)
		if root.Ctx() != ctx {
			continue
		}

		blocked := mode != inspectHit && item.BlockInput && root.Contains(x, y)
		if target != nil || item.GrabOnly || blocked {
			return target
		}
	}

	return nil
}

func (l *windowLayers) layerContains(item *Layer, x, y int) bool {
	if item.Clip == nil || item.Bounds != (Rect{}) {
		return true
	}

	clip := item.Clip(l.owner)

	return l.Layers.entry(item.root()) == item && image.Pt(x, y).In(clip)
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
