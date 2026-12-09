// Typed event delivery: the node handler, the context handler and the
// tap see the payload the emitters produce.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func eventRig() (*Context, *Node) {
	SetScale(1)
	root := NewNode("column")
	n := NewNode("label")
	root.Add(n)
	ctx := NewContext(root)
	ctx.WinW, ctx.WinH = 200, 100
	return ctx, n
}

func TestNodeOnReceivesTypedChange(t *testing.T) {
	ctx, n := eventRig()
	var got ChangeEvent
	n.On = func(e Event) {
		if c, ok := e.(ChangeEvent); ok {
			got = c
		}
	}
	ctx.emit(n, EvChange, nil, 3, 0.5)
	require.Same(t, n, got.N)
	require.Equal(t, float64(3), got.A)
	require.Equal(t, 0.5, got.B)
}

func TestToggleCarriesColumnAndItem(t *testing.T) {
	ctx, n := eventRig()
	item := struct{ id int }{7}
	var got ToggleEvent
	n.On = func(e Event) {
		if te, ok := e.(ToggleEvent); ok {
			got = te
		}
	}
	ctx.emit(n, EvToggle, item, -1, 1)
	require.Equal(t, -1, got.Column, "a pin or expand is column -1")
	require.True(t, got.On)
	require.Equal(t, item, got.Item)
}

func TestContextOnReceivesCallables(t *testing.T) {
	ctx, n := eventRig()
	called := 0
	ctx.On = func(e Event) {
		if c, ok := e.(CallEvent); ok {
			if fn, ok := c.Fn.(func()); ok {
				fn()
			}
		}
	}
	ctx.emit(nil, EvCall, func() { called++ }, 0, 0)
	require.Equal(t, 1, called)
	// a callable emitted with a node is still context-level
	ctx.emit(n, EvCall, func() { called++ }, 0, 0)
	require.Equal(t, 2, called)
}

func TestTapSeesEveryEvent(t *testing.T) {
	ctx, n := eventRig()
	var kinds []EventKind
	ctx.Tap = func(e Event) { kinds = append(kinds, e.EventKind()) }
	n.On = func(Event) {}
	ctx.On = func(Event) {}
	ctx.emit(n, EvClick, nil, 0, 0)
	ctx.emit(nil, EvCall, func() {}, 0, 0)
	require.Equal(t, []EventKind{EvClick, EvCall}, kinds)
}

func TestEventsOffStopsDelivery(t *testing.T) {
	ctx, n := eventRig()
	calls := 0
	n.On = func(Event) { calls++ }
	ctx.emit(n, EvClick, nil, 0, 0)
	require.Equal(t, 1, calls)
	ctx.Events = false
	ctx.emit(n, EvClick, nil, 0, 0)
	require.Equal(t, 1, calls)
}

func TestAreaEventReachesScreenThenArea(t *testing.T) {
	SetScale(1)
	screen := NewScreen()
	area := NewArea("Viewport")
	screen.Add(area)
	ctx := NewContext(screen)
	var order []string
	screen.On = func(Event) { order = append(order, "screen") }
	area.On = func(Event) { order = append(order, "area") }
	ctx.Deliver(area, AreaEvent{N: area, A: 0, B: AreaWindow})
	require.Equal(t, []string{"screen", "area"}, order)
}

func TestNewEventMatchesTypedFields(t *testing.T) {
	ctx, n := eventRig()
	var got WheelEvent
	n.On = func(e Event) {
		if w, ok := e.(WheelEvent); ok {
			got = w
		}
	}
	ctx.Deliver(n, NewEvent(n, EvWheel, "5 0 0 10 12", 2, 0.75))
	require.Equal(t, 5, got.Mods)
	require.Equal(t, 2.0, got.Delta)
	require.Equal(t, 0.75, got.Precise)
	require.Equal(t, 10, got.Lx)
	require.Equal(t, 12, got.Ly)
}
