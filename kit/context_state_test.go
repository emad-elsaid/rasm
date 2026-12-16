// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import "testing"

func TestContextInteractionState(t *testing.T) {
	ctx := &Context{}
	node := InitBase(&Base{})
	node.Flags |= NFEnabled
	node.CtxRoot = ctx

	ctx.Hover = node
	ctx.Grab = node

	if !IsHovered(node.Widget) {
		t.Fatal("widget should report hovered")
	}
	if !IsPressed(node.Widget) {
		t.Fatal("widget should report pressed")
	}
	if !node.Hovered() || !node.Pressed() {
		t.Fatal("node methods should preserve their widget behavior")
	}

	ctx.Grab = nil
	if IsPressed(node.Widget) {
		t.Fatal("widget without grab should not report pressed")
	}
}

func TestWidgetInvalidationAndRelayout(t *testing.T) {
	node := InitBase(&Base{})
	node.NatGen = 1

	Relayout(node.Widget)
	if node.NatGen != 0 || node.Flags&NFArrange == 0 {
		t.Fatal("relayout should stale and arrange the widget")
	}

	Invalidate(node.Widget)
	invalidateReach(node.Widget)
}

func TestContextSubsystemStateZeroValue(t *testing.T) {
	var ctx Context

	ctx.PointerX, ctx.PointerY = 12, 34
	ctx.Popups = append(ctx.Popups, &Base{})
	ctx.Anim = append(ctx.Anim, &Base{})
	ctx.Dirty = append(ctx.Dirty, Rect{Xmin: 1, Ymin: 2, Xmax: 3, Ymax: 4})
	ctx.InUndo = true

	if ctx.PointerX != 12 || ctx.PointerY != 34 {
		t.Fatal("zero-value context should expose promoted input state")
	}
	if len(ctx.Popups) != 1 || len(ctx.Anim) != 1 || len(ctx.Dirty) != 1 || !ctx.InUndo {
		t.Fatal("zero-value context should support its lifecycle state")
	}
}

func TestContextInputForget(t *testing.T) {
	ctx := &Context{}
	parent := &Base{}
	node := &Base{Parent: parent}
	node.Edit = &TextEdit{}
	ctx.Hover, ctx.Grab, ctx.Focus, ctx.Modal = node, node, node, node
	ctx.LastClickNode = node
	ctx.Multi = []*Node{node}
	ctx.MultiStart = []float64{1}

	ctx.contextInput.forget(parent)

	if ctx.Hover != nil || ctx.Grab != nil || ctx.Focus != nil || ctx.Modal != nil {
		t.Fatal("interaction targets in a forgotten subtree should be cleared")
	}
	if node.Edit != nil || ctx.LastClickNode != nil || len(ctx.Multi) != 0 || len(ctx.MultiStart) != 0 {
		t.Fatal("edit, click, and multi-drag state should be cleared")
	}
}

func TestContextAnimationForget(t *testing.T) {
	var ctx Context
	parent := &Base{}
	removed := &Base{Parent: parent}
	kept := &Base{}
	ctx.Anim = []*Node{removed, kept}
	ctx.AnimStart = []float64{1, 2}
	ctx.AnimFrom = []float32{3, 4}

	ctx.contextAnimation.forget(parent)

	if len(ctx.Anim) != 1 || ctx.Anim[0] != kept {
		t.Fatal("animation for the forgotten subtree should be removed")
	}
	if len(ctx.AnimStart) != 1 || ctx.AnimStart[0] != 2 || len(ctx.AnimFrom) != 1 || ctx.AnimFrom[0] != 4 {
		t.Fatal("parallel animation state should remain aligned")
	}

	ctx.clear()
	if ctx.Anim != nil || ctx.AnimStart != nil || ctx.AnimFrom != nil || ctx.AnimT != 0 {
		t.Fatal("clearing animation state should release its entries")
	}
}

func TestContextDamageAdd(t *testing.T) {
	ctx := &Context{Host: NoHost{}}
	ctx.DirtyRect(Rect{Xmin: 1, Ymin: 2, Xmax: 5, Ymax: 6})
	ctx.DirtyRect(Rect{Xmin: 4, Ymin: 4, Xmax: 8, Ymax: 9})

	want := Rect{Xmin: 1, Ymin: 2, Xmax: 8, Ymax: 9}
	if len(ctx.Dirty) != 1 || ctx.Dirty[0] != want {
		t.Fatalf("overlapping damage should merge: got %#v, want %#v", ctx.Dirty, want)
	}

	ctx.FullDirty = true
	ctx.DirtyRect(Rect{Xmin: 10, Ymin: 10, Xmax: 11, Ymax: 11})
	if len(ctx.Dirty) != 1 {
		t.Fatal("full damage should suppress additional damage rectangles")
	}
}

func TestContextPopupForget(t *testing.T) {
	var ctx Context
	parent := &Base{}
	ctx.TipNode = &Base{Parent: parent}
	ctx.TipShown = 1

	ctx.contextPopup.forget(&ctx, parent)

	if ctx.TipNode != nil || ctx.TipShown != 0 {
		t.Fatal("tooltip state should clear when its subtree leaves")
	}
}
