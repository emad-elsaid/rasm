// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"image"
	"slices"
)

type hitMode int

type windowLayers struct {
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
	releaseHit
)

func (l *windowLayers) detachRoot(n *Base) {
	ctx := l.Layers.ctx
	ctx.dropLift(n)
	ctx.forget(n)
	ctx.forgetShown(n, false, Pixels(0, 0, ctx.WinW, ctx.WinH))

	n.ctxRoot = nil
	n.parent = nil
	ctx.stopTreeMotions(n)
}

func (l *windowLayers) detachWindow() {
	ctx := l.Layers.ctx
	for root := range l.Layers.All {
		ctx.pauseVirtualFrames(root)
		l.Layers.Remove(root)
	}

	*l = windowLayers{}
}

func (l *windowLayers) canStartHover() bool {
	return l.Layers.ctx != nil && !l.Layers.ctx.closed && l.Layers.ctx.HoverLayer() == nil && l.Layers.ctx.Grab == nil
}

func (l *windowLayers) touchRoot() *Base {
	return l.Layers.GroupAt(&l.touchGroup, 0)
}

func (l *windowLayers) releaseLayer(n *Base) {
	if n == l.Layers.ctx.Modal {
		l.Layers.ctx.EndModal()
	} else if l.Layers.Remove(n) && n.Ctx() == nil {
		n.Free()
	}
}

func (l *windowLayers) forgetOverlays(subtree *Base, suppression bool) {
	if ctx := l.Layers.ctx; ctx != nil {
		ctx.forgetHover(subtree)
	}

	if suppression && !subtree.layoutHidden {
		return
	}

	if layer := l.touchRoot(); layer != nil && layer.parent.IsWithin(subtree) {
		l.Layers.ctx.HideTouchOverlay()
	}

	for item := range l.Layers.walk {
		if suppression && !subtree.layoutHidden {
			return
		}

		root := item.root()
		if item.Group != &l.Popups.group && root.parent != nil && root.parent.IsWithin(subtree) {
			l.Layers.Remove(root)
		}
	}
}

// Layers draw independently of their anchors' clips.
func (l *windowLayers) layerRoot(n *Base) bool {
	_, i := l.Layers.Position(n)

	return i >= 0
}

func (l *windowLayers) ordered(yield func(*Base) bool) {
	if l.Layers.ctx == nil {
		return
	}

	hover := l.Layers.ctx.HoverLayer()
	carry := l.Layers.entry(hover)

	for item := range l.Layers.walk {
		root := item.root()
		if carry != nil && (root == hover || item.Group == &l.Popups.group) {
			item, carry = carry, item
			if carry.root() == hover {
				carry = nil
			}
		}

		if l.Layers.entry(item.root()) == item && !yield(item.root()) {
			return
		}
	}

	if carry != nil && l.Layers.entry(carry.root()) == carry {
		yield(carry.root())
	}
}

func (l *windowLayers) notifications() []notify {
	if !l.viewsPending {
		return nil
	}

	l.viewsPending = false

	var changed []notify

	for root := range l.ordered {
		ready := root != l.touchRoot() || root.W > 0 && root.H > 0

		changed = appendNotifications(changed, root, &l.viewsPending, ready)
	}

	return changed
}

func (l *windowLayers) damageLayers(window image.Rectangle) {
	ctx := l.Layers.ctx
	for item := range l.Layers.walk {
		if ctx.closed {
			return
		}

		if item.Group != &l.hoverGroup {
			ctx.damageMoved(item.root(), true, item.Group == &l.Popups.group, window, window)
		}
	}
}

func (l *windowLayers) arrangeLayers(w, h int, rd *Renderer) {
	var deferred []*Layer

	for item := range l.Layers.walk {
		if rd.Ctx.closed {
			return
		}

		if item.Anchor != nil {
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
	if item.Group == &l.touchGroup && rd.Ctx.touchLayer() != root {
		return
	}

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

	if root == rd.Ctx.HoverLayer() && old != root.LayoutRect && root.Ctx() == rd.Ctx {
		rd.Ctx.damageGrown(old.Snap(), root.Reach)
		rd.Ctx.damageGrown(root.LayoutRect.Snap(), root.Reach)
	}
}

func (l *windowLayers) drawLayers(frame *renderFrame) {
	ctx := l.Layers.ctx
	if ctx == nil {
		return
	}

	ctx.touchLayer()

	for item := range l.Layers.walk {
		root := item.root()
		if item.Group == &l.rootGroup {
			clip := l.viewport.clip(ctx)
			frame.renderer.ClipPush(clip.Min.X, clip.Min.Y, clip.Dx(), clip.Dy())
			DrawTree(root, frame.renderer)
			frame.renderer.ClipPop()

			if l.Layers.entry(root) == item {
				l.viewport.drawScrollbar(ctx.WinW, ctx.WinH, frame.renderer)
			}
		} else {
			DrawTree(root, frame.renderer)
		}
	}
}

func (l *windowLayers) popupAt(x, y int, except *Base) *Base {
	for _, item := range slices.Backward(l.Layers.items) {
		if item == nil || item.Group != &l.Popups.group {
			continue
		}

		p := item.root()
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
	ctx := l.Layers.ctx
	if ctx == nil {
		return nil
	}

	for _, item := range slices.Backward(l.Layers.items) {
		if item == nil || item.Input == LayerPassive {
			continue
		}

		root := item.root()
		if l.Layers.entry(root) != item {
			continue
		}

		if root == stop {
			break
		}

		if item.Input == LayerGrab && !grab.IsWithin(root) {
			continue
		}

		if item.Group == &l.touchGroup && grab.IsWithin(root) && ctx.touchLayer() != root {
			continue
		}

		if item.Group == &l.rootGroup && !image.Pt(x, y).In(l.viewport.clip(ctx)) {
			continue
		}

		target := layerTarget(root, x, y, lift, mode)
		if l.Layers.entry(root) != item {
			continue
		}

		blocked := mode != inspectHit && item.Input == LayerBlock && root.Visible() &&
			!root.clipExcludes(x, y) && root.Contains(x, y)
		if blocked && target == nil && mode == releaseHit {
			return root
		}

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
