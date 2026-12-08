// Regression tests for the final whole-port audit (core, round 3).
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPopupChildFreeRuns(t *testing.T) {
	ctx := NewContext(NewNode("column"))
	freed := 0
	pop := NewNode("column")
	custom := NewNode("custom")
	require.True(t, CustomSet(custom, &CustomClass{Free: func(any, *Node) { freed++ }}, nil))
	pop.Add(custom)
	ctx.OpenPopup(pop, ctx.Root, nil)
	require.Equal(t, 1, ctx.PopupCount())
	ctx.ClosePopups()
	require.Zero(t, ctx.PopupCount())
	require.Equal(t, 1, freed, "a popup's children are freed, not detached")
}

func TestContextFreeForgetsImageWaiters(t *testing.T) {
	ctx := NewContext(NewNode("column"))
	src := imageSourceGet("nowhere.png")
	require.NotNil(t, src)
	src.waiters = map[*Context]imageWaiter{ctx: {rect: Rect{0, 0, 4, 4}}}
	ctx.Free()
	_, ok := src.waiters[ctx]
	require.False(t, ok, "bk_image_forget_context drops the ctx")
}

func TestFreeChildSkipsDetachHooks(t *testing.T) {
	detached, detachedAfter := 0, 0
	parentCls := &Class{Name: "free-parent",
		Detach:   func(*Node, *Node) { detached++ },
		Detached: func(*Node, *Node) { detachedAfter++ }}
	RegisterClass(parentCls)
	parent := NewNode("free-parent")
	child := NewNode("column")
	parent.Add(child)
	parent.Free()
	require.Zero(t, detached, "C clears the child's parent before freeing")
	require.Zero(t, detachedAfter)
}
