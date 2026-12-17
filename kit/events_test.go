// Typed event delivery: the node handler, the context handler and the
// tap see the payload the emitters produce.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

func eventRig() (*Context, *Base) {
	SetScale(1)
	root := newTestStack().BaseWidget()
	n := newTestCaption("").BaseWidget()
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
	ctx.Emit(n, EvChange, nil, 3, 0.5)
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
	ctx.Emit(n, EvToggle, item, -1, 1)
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
	ctx.Emit(nil, EvCall, func() { called++ }, 0, 0)
	require.Equal(t, 1, called)
	// a callable emitted with a node is still context-level
	ctx.Emit(n, EvCall, func() { called++ }, 0, 0)
	require.Equal(t, 2, called)
}

func TestTapSeesEveryEvent(t *testing.T) {
	ctx, n := eventRig()
	var kinds []EventKind
	ctx.Tap = func(e Event) { kinds = append(kinds, e.EventKind()) }
	n.On = func(Event) {}
	ctx.On = func(Event) {}
	ctx.Emit(n, EvClick, nil, 0, 0)
	ctx.Emit(nil, EvCall, func() {}, 0, 0)
	require.Equal(t, []EventKind{EvClick, EvCall}, kinds)
}

func TestEventsOffStopsDelivery(t *testing.T) {
	ctx, n := eventRig()
	calls := 0
	n.On = func(Event) { calls++ }
	ctx.Emit(n, EvClick, nil, 0, 0)
	require.Equal(t, 1, calls)
	ctx.Events = false
	ctx.Emit(n, EvClick, nil, 0, 0)
	require.Equal(t, 1, calls)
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

// rawOf maps a delivered event back to (node, kind, ref, a, b).
func rawOf(e Event) (*Base, int, any, float64, float64) {
	switch ev := e.(type) {
	case ChangeEvent:
		return ev.N, EvChange, ev.Item, ev.A, ev.B
	case ToggleEvent:
		return ev.N, EvToggle, ev.Item, float64(ev.Column), Btof(ev.On)
	case MoveEvent:
		return ev.N, EvMove, nil, float64(ev.From), float64(ev.To)
	case RenameEvent:
		return ev.N, EvRename, nil, float64(ev.Row), 0
	case ActivateEvent:
		return ev.N, EvActivate, nil, float64(ev.Index), 0
	case ClickEvent:
		return ev.N, EvClick, nil, ev.Index, 0
	case SubmitEvent:
		return ev.N, EvSubmit, nil, ev.A, ev.B
	case BrowseEvent:
		return ev.N, EvBrowse, nil, 0, 0
	case ViewEvent:
		return ev.N, EvView, nil, 0, 0
	case ScrollEvent:
		return ev.N, EvScroll, nil, float64(ev.Mode), ev.Amount
	case ConfigureEvent:
		return ev.N, EvConfigure, nil, float64(ev.W), float64(ev.H)
	case AreaEvent:
		return ev.N, EvArea, nil, float64(ev.A), float64(ev.B)
	case ResizeEvent:
		return ev.N, EvResize, nil, float64(ev.Side), Btof(ev.Active)
	}

	return rawInputOf(e)
}

func rawInputOf(e Event) (*Base, int, any, float64, float64) {
	switch ev := e.(type) {
	case GestureEvent:
		ref := strconv.Itoa(ev.Mods) + " " + strconv.Itoa(ev.Kind) + " " + strconv.Itoa(ev.X) + " " + strconv.Itoa(ev.Y)

		return ev.N, EvGesture, ref, float64(ev.Amount), 0
	case KeyEvent:
		if ev.Down {
			return ev.N, EvKey, ev.Text + "\t" + ev.Keysym, float64(ev.Mods), 0
		}

		return ev.N, EvKeyRelease, "\t" + ev.Keysym, float64(ev.Mods), 0
	case KeyReleaseEvent:
		return ev.N, EvKeyRelease, "\t" + ev.Keysym, float64(ev.Mods), 0
	case WheelEvent:
		ref := strconv.Itoa(
			ev.Mods,
		) + " " + strconv.Itoa(
			ev.Button,
		) + " " + strconv.Itoa(
			ev.Phase,
		) + " " + strconv.Itoa(
			ev.Lx,
		) + " " + strconv.Itoa(
			ev.Ly,
		)

		return ev.N, EvWheel, ref, ev.Delta, ev.Precise
	case PointerEvent:
		ref := strconv.Itoa(ev.Mods) + " " + strconv.Itoa(ev.Button)

		return ev.N, int(ev.Kind), ref, float64(ev.X), float64(ev.Y)
	case CallEvent:
		return ev.N, EvCall, ev.Fn, 0, 0
	case RawEvent:
		return ev.N, int(ev.Kind), ev.Ref, ev.A, ev.B
	}

	return nil, 0, nil, 0, 0
}
