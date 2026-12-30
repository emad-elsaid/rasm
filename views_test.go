// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type scrollTestWidget struct {
	Base

	Scroll, ScrollX int
}

func TestViewFractions(t *testing.T) {
	t.Run("ViewFractionsAndScroll", func(t *testing.T) {
		n := InitBase(newScrollTestWidget())
		f, l := ViewFractions(n, 0)
		require.InDelta(t, 0.0, f, 0)
		require.InDelta(t, 0.2, l, 0.01)

		ViewMoveTo(n, 0, 0.5)
		ViewScroll(n, 0, -2)

		first, visible, total := ViewUnits(n, 0)
		require.Equal(t, 8, first)
		require.Equal(t, 4, visible)
		require.Equal(t, 20, total)

		f, l = ViewFractions(n, 0)
		require.InDelta(t, 0.4, f, 0.01)
		require.InDelta(t, 0.6, l, 0.01)

		ViewMoveTo(n, 1, 0.3125) // 2.5 rounds up to 3
		ViewScroll(n, 1, 1)

		first, _, _ = ViewUnits(n, 1)
		require.Equal(t, 4, first)

		first, _, _ = ViewUnits(n, 0)
		require.Equal(t, 8, first)

		ViewMoveTo(n, 0, 1)

		first, _, _ = ViewUnits(n, 0)
		require.Equal(t, 16, first)
		ViewScroll(n, 0, 5)

		first, _, _ = ViewUnits(n, 0)
		require.Equal(t, 16, first)
		ViewScroll(n, 0, -30)

		first, _, _ = ViewUnits(n, 0)
		require.Zero(t, first)
	})

	t.Run("ViewEventPayloadIsZero", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)
		n := InitBase(newScrollTestWidget())
		root.Add(n)

		var (
			a, b  float64
			kinds int
		)

		ctx.Tap = func(e Event) {
			node, kind, ref, aa, bb := rawOf(e)

			_ = node
			_ = kind
			_ = ref
			_ = aa
			_ = bb

			if kind == EvView {
				kinds++

				a, b = aa, bb
			}
		}

		n.SetViewEvents(true)
		ViewScroll(n, 0, 3)
		ctx.viewsCheck()
		require.Equal(t, 1, kinds)
		require.Zero(t, a) // the host re-reads fractions through ViewFractions
		require.Zero(t, b)
	})
}

func TestPopupStack_At(t *testing.T) {
	root := newTestStack()
	ctx := NewContext(root)
	owner := newTestStack().BaseWidget()
	root.Add(owner)

	menu1, menu2, menu3 := newTestStack().BaseWidget(), newTestStack().BaseWidget(), newTestStack().BaseWidget()
	ctx.Popups.Open(menu1, owner, nil)
	ctx.Popups.Open(menu2, owner, menu1) // nested under the first
	require.Equal(t, 2, ctx.Popups.Len())
	require.Equal(t, menu1, ctx.Popups.At(0))
	require.Equal(t, owner, ctx.Popups.Owner(0))

	// a sibling closes the nested stack after its parent
	ctx.Popups.Open(menu3, owner, menu1)
	require.Equal(t, 2, ctx.Popups.Len()) // menu2 closed, menu3 took it
	require.Equal(t, menu3, ctx.Popups.At(1))

	// close everything
	ctx.Popups.CloseAll()
	require.Zero(t, ctx.Popups.Len())
}

func TestPopupStack_Open(t *testing.T) {
	t.Run("removing a borrowed popup closes higher popups first", func(t *testing.T) {
		body := newTestRow()
		owner := newTestStack(body)
		ctx := NewContext(newTestStack(owner))

		defer ctx.Free()

		popup := newBorrowedPanel()
		ctx.Popups.Open(popup, owner, nil)

		closed := 0
		upper := InitBase(&freeFixture{free: func() {
			closed++

			require.Same(t, popup, body.Parent())
			require.Same(t, popup, ctx.Popups.At(0))
		}})
		ctx.Popups.Open(upper, owner, popup)
		require.Equal(t, 2, ctx.Popups.Len())
		require.True(t, ctx.Layers.Remove(popup))
		require.Equal(t, 1, closed)
		require.Zero(t, ctx.Popups.Len())

		require.Nil(t, ctx.Popups.At(0))

		require.Same(t, &owner.Base, body.Parent())
		require.Nil(t, popup.Parent())
	})

	t.Run("direct registration honors position with unrelated popup", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)

		defer ctx.Free()

		first, other := newTestStack(), newTestStack()
		require.True(t, ctx.Popups.AddAt(first, LayerPopup, root))
		require.True(t, ctx.Layers.SetPosition(first, AfterHover))
		require.True(t, ctx.Popups.AddAt(other, BeforeRoot, root))

		pos, index := ctx.Layers.Position(other)

		require.Equal(t, BeforeRoot, pos)
		require.GreaterOrEqual(t, index, 0)
	})

	t.Run("direct nested registration rejects position behind ancestor before borrowing", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)

		defer ctx.Free()

		parent := newTestStack()
		require.True(t, ctx.Popups.AddAt(parent, AfterHover, root))

		body := newTestRow()
		owner := newTestStack(body)
		require.True(t, ctx.Layers.AddAt(owner, AfterRoot, parent))

		popup := newBorrowedPanel()

		require.False(t, ctx.Popups.AddAt(popup, BeforeRoot, owner))
		require.Same(t, &owner.Base, body.Parent())
		require.Nil(t, popup.Parent())
		require.Zero(t, popup.ChildCount())
		require.Equal(t, 1, ctx.Popups.Len())
	})

	t.Run("direct registration rechecks ancestor after body lookup", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)

		defer ctx.Free()

		body := newTestRow()
		owner := newTestStack(body)
		parent := newTestStack(owner)
		require.True(t, ctx.Popups.AddAt(parent, LayerPopup, root))

		popup := newBorrowedPanel()

		As[*borrowedPanel](popup).onBorrow = func() {
			require.True(t, ctx.Layers.SetPosition(parent, AfterHover))
		}

		require.False(t, ctx.Popups.AddAt(popup, LayerPopup, owner))
		require.Same(t, &owner.Base, body.Parent())
		require.Nil(t, popup.Parent())
		require.Zero(t, popup.ChildCount())
	})

	t.Run("direct registration requires an anchor", func(t *testing.T) {
		ctx := NewContext(newTestStack())
		defer ctx.Free()

		popup := newTestStack()
		require.False(t, ctx.Popups.AddAt(popup, LayerPopup, nil))
		require.Zero(t, ctx.Popups.Len())
		require.Nil(t, popup.Parent())
	})

	t.Run("new popup follows moved stack with explicit parent", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)

		defer ctx.Free()

		parent, child := newTestStack(), newTestStack()
		ctx.Popups.Open(parent, root, nil)
		require.True(t, ctx.Layers.SetPosition(parent, AfterHover))
		ctx.Popups.Open(child, root, parent)
		require.Same(t, &parent.Base, ctx.Popups.At(0))
		require.Same(t, &child.Base, ctx.Popups.At(1))
		ctx.Popups.CloseAfter(parent)
		require.Equal(t, 1, ctx.Popups.Len())
	})

	t.Run("popup descendants remain above ancestors across positions", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)

		defer ctx.Free()

		parent, child := newTestStack(), newTestStack()
		ctx.Popups.Open(parent, root, nil)
		ctx.Popups.Open(child, parent, nil)
		require.True(t, ctx.Layers.SetPosition(child, AfterHover))
		require.False(t, ctx.Layers.SetPosition(parent, AfterHover))
		require.False(t, ctx.Layers.SetPosition(child, BeforeRoot))
		require.True(t, ctx.Layers.SetPosition(parent, BeforeRoot))
	})

	t.Run("direct registration borrows body", func(t *testing.T) {
		body := newTestRow()
		owner := newTestStack(body)
		ctx := NewContext(newTestStack(owner))

		defer ctx.Free()

		popup := newBorrowedPanel()
		require.True(t, ctx.Popups.AddAt(popup, LayerPopup, owner))
		require.Same(t, body.BaseWidget(), BaseOf(popup.Child(0)))
		require.Same(t, popup, body.Parent())
		ctx.Popups.CloseAll()
		require.Same(t, &owner.Base, body.Parent())
	})

	t.Run("host closes context during borrowed popup registration", func(t *testing.T) {
		body := newTestRow()
		owner := newTestStack(body)
		ctx := NewContext(newTestStack(owner))

		defer ctx.Free()

		popup := newBorrowedPanel()

		ctx.Host = HostFuncs{RequestFunc: func() { ctx.Free() }}

		require.False(t, ctx.Popups.AddAt(popup, LayerPopup, owner))
		require.True(t, ctx.closed)
		require.Same(t, &owner.Base, body.Parent())
		require.Nil(t, popup.Parent())
		require.Zero(t, popup.ChildCount())
	})

	t.Run("direct registration rejects invalid borrowed body", func(t *testing.T) {
		owner := newTestStack()
		ctx := NewContext(newTestStack(owner))

		defer ctx.Free()

		current := newTestStack()
		ctx.Popups.Open(current, owner, nil)

		popup := newBorrowedPanel()
		require.False(t, ctx.Popups.AddAt(popup, LayerPopup, owner))
		require.Same(t, &current.Base, ctx.Popups.At(0))
		require.Nil(t, popup.Parent())
		require.Zero(t, popup.ChildCount())
	})

	t.Run("prevalidated body is not queried again", func(t *testing.T) {
		body := newTestRow()
		owner := newTestStack(body)
		ctx := NewContext(newTestStack(owner))

		defer ctx.Free()

		popup := newBorrowedPanel()
		calls := 0

		As[*borrowedPanel](popup).onBorrow = func() { calls++ }
		ctx.Popups.Open(popup, owner, nil)
		require.Equal(t, 2, calls)
		require.Same(t, popup, body.Parent())
	})

	for _, action := range []string{"close context", "detach anchor", "free popup"} {
		t.Run(action+" during second body lookup", func(t *testing.T) {
			body := newTestRow()
			owner := newTestStack(body)
			root := newTestStack(owner)
			ctx := NewContext(root)

			defer ctx.Free()

			popup := newBorrowedPanel()
			calls := 0

			As[*borrowedPanel](popup).onBorrow = func() {
				calls++
				if calls != 2 {
					return
				}

				switch action {
				case "close context":
					ctx.Free()
				case "detach anchor":
					root.Remove(owner)
				case "free popup":
					popup.Free()
				}
			}

			ctx.Popups.Open(popup, owner, nil)
			require.Equal(t, 2, calls)
			require.Zero(t, ctx.Popups.Len())
			require.Nil(t, popup.Parent())
			require.Same(t, &owner.Base, body.Parent())
		})
	}

	t.Run("rootless contexts reject unanchored popups", func(t *testing.T) {
		ctx := NewContext(nil)
		defer ctx.Free()

		body := newTestRow()
		popup := newTestStack(body)
		ctx.Popups.Open(popup, nil, nil)
		require.Zero(t, ctx.Popups.Len())

		parent := newTestStack()
		require.True(t, parent.Add(popup))
		ctx.Popups.CloseAll()
		require.Same(t, popup, parent.Child(0))
		require.Same(t, body, popup.Child(0))
	})

	t.Run("dismissal clears the backing slot", func(t *testing.T) {
		ctx := NewContext(newTestStack())
		defer ctx.Free()

		ctx.Popups.Open(newTestStack(), nil, nil)

		backing := ctx.Layers.groups[LayerPopup]
		require.Len(t, backing, 1)
		ctx.Popups.CloseAll()
		require.Nil(t, backing[0])
	})

	root := newTestStack()
	ctx := NewContext(root)
	owner := newTestStack().BaseWidget()
	root.Add(owner)

	// Nest each popup under the last so opening it keeps the others visible.
	var prev *Base

	for range 32 {
		p := newTestStack().BaseWidget()
		ctx.Popups.Open(p, owner, prev)

		prev = p
	}

	require.Equal(t, 32, ctx.Popups.Len())
	require.Same(t, prev, ctx.Popups.At(31))

	slots := ctx.Layers.groups[LayerPopup]
	ctx.Popups.CloseAll()
	require.Zero(t, ctx.Popups.Len())

	for _, slot := range slots {
		require.Nil(t, slot)
	}
}

func TestAppendNotifications(t *testing.T) {
	t.Run("live view subscription after mounting", func(t *testing.T) {
		root := newTestStack()
		view := newScrollTestWidget()
		root.Add(view)

		ctx := NewContext(root)

		defer ctx.Free()

		var changes int

		ctx.Tap = func(e Event) {
			if event, ok := e.(ViewEvent); ok && event.N == &view.Base {
				changes++
			}
		}

		view.ViewEvents = true
		require.True(t, view.ViewEventsEnabled())
		root.Redraw()
		ctx.viewsCheck()
		ctx.viewsCheck()
		require.Equal(t, 1, changes)

		view.ViewEvents = false
		view.Scroll++

		ctx.Redraw()
		ctx.viewsCheck()
		require.Equal(t, 1, changes)

		view.ViewEvents = true

		ctx.Redraw()
		ctx.viewsCheck()
		require.Equal(t, 2, changes)
	})

	root := newTestStack()
	for range 256 {
		n := newTestStack().BaseWidget()
		root.Add(n)

		n.configured = true
	}

	var pending bool

	require.Len(t, appendNotifications(nil, &root.Base, &pending, true), 256)
	require.Empty(t, appendNotifications(nil, &root.Base, &pending, true))
	require.False(t, pending)
}

func newScrollTestWidget() *scrollTestWidget {
	w := &scrollTestWidget{}
	InitBase(w)

	return w
}

func (w *scrollTestWidget) View(axis int) (first, visible, total int) {
	if axis == 1 {
		return w.ScrollX, 2, 8
	}

	return w.Scroll, 4, 20
}

func (w *scrollTestWidget) SetView(axis, first int) {
	if axis == 1 {
		w.ScrollX = first

		return
	}

	w.Scroll = first
}
