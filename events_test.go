// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"strconv"
	"testing"

	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/stretchr/testify/require"
)

type forwardingSource struct {
	Base
}

type pluginEvent struct{ kind EventKind }

type gestureTestClass struct {
	Base

	amount *float32
}

func TestChangeEvent_Deliver(t *testing.T) {
	root := newTestStack()
	n := &forwardingSource{}
	InitBase(n)
	root.Add(n)

	ctx := NewContext(root)

	defer ctx.Free()

	var calls []string

	change := ChangeEvent{N: &n.Base, A: 2}

	ctx.Tap = func(e Event) {
		require.Equal(t, change, e)

		calls = append(calls, "tap")
	}
	root.On = func(e Event) {
		require.Equal(t, change, e)

		calls = append(calls, "forward")
	}
	n.On = func(e Event) {
		require.Equal(t, change, e)

		calls = append(calls, "source")
	}

	change.Deliver()
	require.Equal(t, []string{"tap", "forward", "source"}, calls)

	calls = nil

	Unbind(ctx)
	change.Deliver()
	require.Empty(t, calls)
	root.Remove(n)
	change.Deliver()
	require.Equal(t, []string{"source"}, calls)
}

func TestNewEvent(t *testing.T) {
	ctx, n := eventRig()

	var got WheelEvent

	n.On = func(e Event) {
		if w, ok := e.(WheelEvent); ok {
			got = w
		}
	}
	ctx.Deliver(n, NewEvent(n, EvWheel, "5 0 0 10 12", 2, 0.75))
	require.Equal(t, 5, got.Mods)
	require.InDelta(t, 2.0, got.Delta, 0)
	require.InDelta(t, 0.75, got.Precise, 0)
	require.Equal(t, 10, got.Lx)
	require.Equal(t, 12, got.Ly)
}

func TestBuiltinKind(t *testing.T) {
	seen := map[EventKind]bool{{}: true, NewEventKind(): true}

	for code := EvChange; code < eventKindCount; code++ {
		kind := BuiltinKind(code)
		if code == reservedEvent {
			require.Zero(t, kind)

			continue
		}

		require.Equal(t, code, kind.code)
		require.Nil(t, kind.token)
		require.False(t, seen[kind], "duplicate kind for code %d", code)

		sameKind := kind == BuiltinKind(code)
		require.True(t, sameKind)

		seen[kind] = true
	}

	require.Zero(t, BuiltinKind(-1))
	require.Zero(t, BuiltinKind(eventKindCount))
}

func TestNewEventKind(t *testing.T) {
	ctx, _ := eventRig()
	defer ctx.Free()

	a, b := NewEventKind(), NewEventKind()
	require.NotSame(t, a.token, b.token)

	var calls []string

	BindEvent(ctx, a, func(Event) { calls = append(calls, "a") })
	BindEvent(ctx, b, func(Event) { calls = append(calls, "b") })
	BindEvent(ctx, BuiltinKind(-1), func(Event) { t.Fatal("invalid kind dispatched") })
	require.False(t, ctx.Deliver(nil, pluginEvent{BuiltinKind(0)}))
	require.True(t, ctx.Deliver(nil, pluginEvent{b}))
	require.True(t, ctx.Deliver(nil, pluginEvent{a}))
	require.Equal(t, []string{"b", "a"}, calls)
}

func TestContext_Magnify(t *testing.T) {
	root := newTestStack()
	ctx := NewContext(root)

	ctx.WinW, ctx.WinH = 200, 150
	root.geometry().X, root.geometry().Y, root.geometry().W, root.geometry().H = 0, 0, 200, 150

	got := float32(0)
	cls := &gestureTestClass{
		Meta:   Metadata{Name: "gesture-node", Flags: ClsInteractive},
		amount: &got,
	}

	n := InitBase(cls)

	n.geometry().X, n.geometry().Y, n.geometry().W, n.geometry().H = 10, 10, 100, 100
	root.Add(n)

	require.Equal(t, 1, ctx.Magnify(20, 20, 0.25, input.Shift|input.Ctrl))
	require.InDelta(t, 0.25, got, 1e-6)

	// a zero amount does nothing
	got = 0

	require.Zero(t, ctx.Rotate(20, 20, 0, 0))
	require.Zero(t, got)
}

func eventRig() (*Context, *Base) {
	root := newTestStack()
	n := newTestCaption("").BaseWidget()
	root.Add(n)

	ctx := NewContext(root)

	ctx.WinW, ctx.WinH = 200, 100

	return ctx, n
}

func (n *forwardingSource) ForwardEvent(kind EventKind) *Base {
	if kind == BuiltinKind(EvChange) {
		return n.Parent()
	}

	return nil
}

// rawOf maps a delivered event back to (node, kind, ref, a, b).
func rawOf(e Event) (node *Base, kind int, payload any, a, b float64) {
	switch ev := e.(type) {
	case ChangeEvent:
		return ev.N, EvChange, ev.Item, ev.A, ev.B
	case ToggleEvent:
		return ev.N, EvToggle, ev.Item, float64(ev.Column), scalar.Btof(ev.On)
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
	case ViewEvent:
		return ev.N, EvView, nil, 0, 0
	case ScrollEvent:
		return ev.N, EvScroll, nil, float64(ev.Mode), ev.Amount
	case ConfigureEvent:
		return ev.N, EvConfigure, nil, float64(ev.W), float64(ev.H)
	case AreaEvent:
		return ev.N, EvArea, nil, float64(ev.A), float64(ev.B)
	case ResizeEvent:
		return ev.N, EvResize, nil, float64(ev.Side), scalar.Btof(ev.Active)
	}

	return rawInputOf(e)
}

func rawInputOf(e Event) (node *Base, kind int, payload any, a, b float64) {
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

		return ev.N, ev.Kind, ref, float64(ev.X), float64(ev.Y)
	case CallEvent:
		return ev.N, EvCall, ev.Fn, 0, 0
	case RawEvent:
		return ev.N, ev.Kind, ev.Ref, ev.A, ev.B
	}

	return nil, 0, nil, 0, 0
}

func (e pluginEvent) EventKind() EventKind {
	return e.kind
}

func (c *gestureTestClass) Gesture(_ *input.Event, kind int, amount float32) int {
	if kind == input.GestureMagnify {
		*c.amount = amount
	}

	return 1
}
