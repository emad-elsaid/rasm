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
)

func (l *windowLayers) detachRoot(n *Base) {
	ctx := l.Layers.ctx
	if ctx.Modal.IsWithin(n) {
		ctx.EndModal()
	}

	ctx.dropLift(n)
	ctx.forgetInteraction(n)
	ctx.forgetShown(n, false, Pixels(0, 0, ctx.WinW, ctx.WinH))

	// A borrowed body leaves popup input but keeps its owner's clock.
	ctx.Popups.restoreBody(n, n.parent)
	ctx.contextAnimation.forget(n)

	n.ctxRoot = nil
	n.parent = nil
	n.detachA11yLinks(n)
	ctx.stopTreeMotions(n)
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

	if layer := l.Layers.GroupAt(&l.touchGroup, 0); layer != nil && layer.parent.IsWithin(subtree) {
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

func (l *windowLayers) ordered(yield func(*Layer) bool) {
	hover := l.Layers.groupEntry(&l.hoverGroup, 0)
	carry := hover

	for item := range l.Layers.walk {
		if carry != nil && (item == hover || item.Group == &l.Popups.group) {
			item, carry = carry, item
			if carry == hover {
				carry = nil
			}

			if !slices.Contains(l.Layers.items, item) {
				continue
			}
		}

		if !yield(item) {
			return
		}
	}

	if carry != nil && slices.Contains(l.Layers.items, carry) {
		yield(carry)
	}
}

func (l *windowLayers) notifications() []notify {
	if !l.viewsPending {
		return nil
	}

	l.viewsPending = false

	var changed []notify

	for item := range l.ordered {
		root := item.root()
		ready := item.Group != &l.touchGroup || root.W > 0 && root.H > 0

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
		if !rd.Ctx.closed && slices.Contains(l.Layers.items, item) {
			l.arrangeLayer(item, w, h, rd)
		}
	}
}

func (l *windowLayers) arrangeLayer(item *Layer, w, h int, rd *Renderer) {
	root := item.root()
	if item.Group == &l.touchGroup && rd.Ctx.activeTouch() != root {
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

	if item.Group == &l.hoverGroup && old != root.LayoutRect && root.Ctx() == rd.Ctx {
		rd.Ctx.damageGrown(old.Snap(), root.Reach)
		rd.Ctx.damageGrown(root.LayoutRect.Snap(), root.Reach)
	}
}

func (l *windowLayers) drawLayers(frame *renderFrame) {
	ctx := l.Layers.ctx
	if ctx == nil {
		return
	}

	ctx.activeTouch()

	for item := range l.Layers.walk {
		root := item.root()
		if item.Group == &l.rootGroup {
			clip := l.viewport.clip(ctx)
			frame.renderer.ClipPush(clip.Min.X, clip.Min.Y, clip.Dx(), clip.Dy())
			DrawTree(root, frame.renderer)
			frame.renderer.ClipPop()

			if slices.Contains(l.Layers.items, item) {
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
	target, _ := l.targetAt(x, y, grab, lift, pointerHit, nil)

	return target
}

func (l *windowLayers) targetAt(
	x, y int, grab *Base, lift DragOverlay, mode hitMode, stop *Base,
) (target, blocker *Base) {
	initial := l.Layers.items
	target, blocker, changed := l.targetPass(x, y, grab, lift, mode, stop, nil)

	// Retry once in the new order, excluding newly mounted layers.
	if changed && (stop == nil || l.layerRoot(stop)) {
		target, blocker, _ = l.targetPass(x, y, grab, lift, mode, stop, initial)
	}

	return target, blocker
}

func (l *windowLayers) targetPass(
	x, y int, grab *Base, lift DragOverlay, mode hitMode, stop *Base, initial []*Layer,
) (target, blocker *Base, changed bool) {
	ctx, items, modal := l.Layers.ctx, l.Layers.items, l.Layers.Modal()
	reordered := func() bool {
		current := l.Layers.items

		return len(current) != len(items) || &current[0] != &items[0]
	}

	for _, item := range slices.Backward(items) {
		root := item.root()
		if modal != nil && !root.IsWithin(modal) {
			continue
		}

		switch {
		case item.Input == LayerPassive, item.Input == LayerGrab && !grab.IsWithin(root):
			continue
		case initial != nil && !slices.Contains(initial, item):
			if item.Group == &l.Popups.group {
				return nil, root, false
			}

			continue
		case root == stop:
			return nil, nil, false
		case item.Group == &l.touchGroup && (ctx.activeTouch() != root || reordered()):
			return nil, root, true
		case item.Group == &l.rootGroup && !image.Pt(x, y).In(l.viewport.clip(ctx)):
			continue
		}

		target := layerTarget(root, x, y, lift, mode)

		if reordered() {
			return nil, root, true
		}

		blocked := mode != inspectHit && (item.Input == LayerModal || item.Input == LayerBlock &&
			root.Visible() && !root.clipExcludes(x, y) && root.Contains(x, y))
		if blocked {
			return target, root, false
		}

		if target != nil || item.Input == LayerGrab {
			return target, nil, false
		}
	}

	return nil, nil, false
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
