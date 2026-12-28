// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"go/types"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

// handlerEvents is the event that must reach each Handlers field.
// shared: dispatch and callback coverage use one event factory per handler field.
var handlerEvents = map[string]func(n *Base) Event{
	"Click":      func(n *Base) Event { return ClickEvent{N: n} },
	"Change":     func(n *Base) Event { return ChangeEvent{N: n} },
	"ChangeArgs": func(n *Base) Event { return ChangeEvent{N: n, A: 1, B: 2} },
	"Toggle":     func(n *Base) Event { return ChangeEvent{N: n, A: 1} },
	"Pin":        func(n *Base) Event { return ToggleEvent{N: n, Column: -1} },
	"Move":       func(n *Base) Event { return MoveEvent{N: n} },
	"TreeToggle": func(n *Base) Event { return ToggleEvent{N: n, Column: 0} },
	"Rename":     func(n *Base) Event { return RenameEvent{N: n} },
	"Activate":   func(n *Base) Event { return ActivateEvent{N: n} },
	"Submit":     func(n *Base) Event { return SubmitEvent{N: n} },
	"View":       func(n *Base) Event { return ViewEvent{N: n} },
	"Scroll":     func(n *Base) Event { return ScrollEvent{N: n} },
	"Configure":  func(n *Base) Event { return ConfigureEvent{N: n} },
	"Area":       func(n *Base) Event { return AreaEvent{N: n} },
	"Resize":     func(n *Base) Event { return ResizeEvent{N: n} },
	"Gesture":    func(n *Base) Event { return GestureEvent{N: n} },
	"Key":        func(n *Base) Event { return KeyEvent{N: n, Down: true} },
	"Wheel":      func(n *Base) Event { return WheelEvent{N: n} },
	"Press":      func(n *Base) Event { return PointerEvent{N: n, Kind: EvPress} },
	"Release":    func(n *Base) Event { return PointerEvent{N: n, Kind: EvRelease} },
	"Double":     func(n *Base) Event { return PointerEvent{N: n, Kind: EvDouble} },
	"Motion":     func(n *Base) Event { return PointerEvent{N: n, Kind: EvMotion} },
	"Enter":      func(n *Base) Event { return PointerEvent{N: n, Kind: EvEnter} },
	"Leave":      func(n *Base) Event { return PointerEvent{N: n, Kind: EvLeave} },
	"KeyRelease": func(n *Base) Event { return KeyReleaseEvent{N: n} },
}

func TestReplace(t *testing.T) {
	t.Run("RejectedReplacement", func(t *testing.T) {
		parent := &acceptFixture{accept: func(child *Base) bool { return Is[*rowFixture](child) }}
		InitBase(parent, parent.Component())

		old, next := newTestRow(), newTestCaption("not a row")
		other := newTestStack(next)

		require.True(t, parent.Add(old))
		require.Nil(t, Replace(parent, old, next))
		require.Same(t, old, parent.Child(0))
		require.Same(t, next, other.Child(0))
	})

	t.Run("Replacement", func(t *testing.T) {
		root := newTestStack()
		a, b, c := newTestCaption("a"), newTestCaption("b"), newTestCaption("c")
		root.Add(a)
		root.Add(b)
		require.Same(t, c, Replace(root, a, c))
		require.Same(t, c, root.Child(0))
		require.Nil(t, Replace(root, newTestCaption("").BaseWidget(), c), "absent old node")
		require.Nil(t, Replace(nil, a, b))
	})
	t.Run("MovingExistingChildren", func(t *testing.T) {
		parent := newTestStack()
		a, b, c := newTestCaption("a"), newTestCaption("b"), newTestCaption("c")
		d := newTestCaption("d")

		parent.Add(a)
		parent.Add(b)
		parent.Add(c)

		require.Nil(t, Replace(parent, d, newTestCaption("x")), "old is not a child")
		require.Nil(t, Replace(nil, a, d))

		require.Same(t, d, Replace(parent, b, d))
		require.Equal(t, []Widget{a, d, c}, slices.Collect(parent.Children()))

		// a node already in the tree moves here; the index is counted without it
		require.Same(t, c, Replace(parent, a, c))
		require.Equal(t, []Widget{c, d}, slices.Collect(parent.Children()))
		require.Same(t, parent, c.ParentWidget())
	})
}

func TestOn(t *testing.T) {
	for _, path := range []string{"typed", "chained"} {
		t.Run(path+" change remount", func(t *testing.T) {
			n := InitBase(&Base{})
			want := []string{"change", "args", "toggle"}

			var calls []string

			if path == "chained" {
				n.On = func(Event) { calls = append(calls, "raw") }

				want = append(want, "raw")
			}

			stop := ""
			record := func(name string) {
				calls = append(calls, name)
				if name == stop {
					n.Ctx().Free()
					t.Cleanup(NewContext(n).Free)
				}
			}

			On(n, Handlers{
				Change:     func(Widget) { record("change") },
				ChangeArgs: func(Widget, float64, float64) { record("args") },
				Toggle:     func(bool) { record("toggle") },
			})

			e := ChangeEvent{N: n, A: 1}
			e.Deliver()
			require.Equal(t, want, calls)

			t.Cleanup(NewContext(n).Free)

			calls = nil

			e.Deliver()
			require.Equal(t, want, calls)

			for i, name := range want[:2] {
				stop, calls = name, nil

				ctx := n.Ctx()

				e.Deliver()
				require.True(t, ctx.closed)
				require.NotNil(t, n.Ctx())
				require.Equal(t, want[:i+1], calls)
			}
		})
	}

	t.Run("bound click remount skips only the stale raw event", func(t *testing.T) {
		var calls []string

		record := func() { calls = append(calls, "click") }
		click := ClickAction(record)
		n := InitBase(&Base{}, &click)

		n.On = func(Event) { calls = append(calls, "raw") }
		On(n, Handlers{})

		e := ClickEvent{N: n}
		n.On(e)
		require.Equal(t, []string{"click", "raw"}, calls)

		ctx := NewContext(n)

		click = func() {
			ctx.Free()
			t.Cleanup(NewContext(n).Free)
		}

		calls = nil

		ctx.Deliver(n, e)
		require.True(t, ctx.closed)
		require.NotNil(t, n.Ctx())
		require.Empty(t, calls)

		click = record

		n.Ctx().Deliver(n, e)
		require.Equal(t, []string{"click", "raw"}, calls)
	})

	t.Run("HandlerFields", func(t *testing.T) {
		pkg := kernelTypes(t)
		ht, ok := pkg.Scope().Lookup("Handlers").Type().Underlying().(*types.Struct)
		require.True(t, ok)

		t.Run("HandlersFieldsAreCovered", func(t *testing.T) {
			for field := range ht.Fields() {
				_, ok := handlerEvents[field.Name()]
				require.True(t, ok, "Handlers.%s needs an entry in handlerEvents", field.Name())
			}

			require.Len(t, handlerEvents, ht.NumFields())
		})

		t.Run("HandlersEveryFieldIsWired", func(t *testing.T) {
			for i := range ht.NumFields() {
				field := ht.Field(i).Name()
				other := ht.Field((i + 1) % ht.NumFields()).Name()

				t.Run(field, func(t *testing.T) {
					var calls, otherCalls int

					n := newTestCaption("").BaseWidget()
					On(n, handlerRecorders(&calls)[field])
					require.NotNil(t, callbackFields(Callbacks(n))[field], "On to Callbacks")

					n.On(handlerEvents[field](n))
					require.Equal(t, 1, calls, "dispatch")

					On(n, handlerRecorders(&otherCalls)[other]) // merge keeps both

					cb := callbackFields(Callbacks(n))
					require.NotNil(t, cb[field], "merge keeps the first")
					require.NotNil(t, cb[other], "merge adds the second")

					var replaced int

					On(n, handlerRecorders(&replaced)[field]) // same kind replaces
					n.On(handlerEvents[field](n))
					require.Equal(t, 1, calls)
					require.Equal(t, 1, replaced)
				})
			}
		})
	})

	t.Run("HandlerChaining", func(t *testing.T) {
		root := newTestStack()
		ctx := NewContext(root)
		Bind(ctx)

		n := newTestCaption("").BaseWidget()
		root.Add(n)

		n.Retained = true

		var raw, clicks int

		n.On = func(e Event) {
			if e.EventKind() == BuiltinKind(EvClick) {
				raw++
			}
		}
		On(n, Handlers{Click: func() { clicks++ }})

		ctx.Deliver(n, ClickEvent{N: n})
		require.True(t, n.Retained)
		require.Equal(t, 1, clicks)
		require.Equal(t, 1, raw, "a raw-rasm handler still runs")

		On(n, Handlers{Toggle: func(bool) {}}) // merge, do not chain twice
		ctx.Deliver(n, ClickEvent{N: n})
		require.Equal(t, 2, clicks)
		require.Equal(t, 2, raw)
	})
}

func handlerRecorders(calls *int) map[string]Handlers {
	return map[string]Handlers{
		"Click":      {Click: func() { *calls++ }},
		"Change":     {Change: func(Widget) { *calls++ }},
		"ChangeArgs": {ChangeArgs: func(Widget, float64, float64) { *calls++ }},
		"Toggle":     {Toggle: func(bool) { *calls++ }},
		"Pin":        {Pin: func(bool) { *calls++ }},
		"Move":       {Move: func(from, to int) { *calls++ }},
		"TreeToggle": {TreeToggle: func(Widget, any, int, bool) { *calls++ }},
		"Rename":     {Rename: func(Widget, int, string) { *calls++ }},
		"Activate":   {Activate: func(Widget, int) { *calls++ }},
		"Submit":     {Submit: func(Widget, float64, float64) { *calls++ }},
		"View":       {View: func(Widget) { *calls++ }},
		"Scroll":     {Scroll: func(Widget, int, float64) { *calls++ }},
		"Configure":  {Configure: func(Widget, int, int) { *calls++ }},
		"Area":       {Area: func(Widget, int, int) { *calls++ }},
		"Resize":     {Resize: func(Widget, int, bool) { *calls++ }},
		"Gesture":    {Gesture: func(Widget, int, float64) { *calls++ }},
		"Key":        {Key: func(Widget, string, string, int) { *calls++ }},
		"Wheel":      {Wheel: func(Widget, float64, int) { *calls++ }},
		"Press":      {Press: func(Widget, int, int, int, int) { *calls++ }},
		"Release":    {Release: func(Widget, int, int, int, int) { *calls++ }},
		"Double":     {Double: func(Widget, int, int, int, int) { *calls++ }},
		"Motion":     {Motion: func(Widget, int, int, int) { *calls++ }},
		"Enter":      {Enter: func(Widget, int) { *calls++ }},
		"Leave":      {Leave: func(Widget, int) { *calls++ }},
		"KeyRelease": {KeyRelease: func(Widget, string, int) { *calls++ }},
	}
}

func callbackFields(h Handlers) map[string]any {
	return map[string]any{
		"Click":      h.Click,
		"Change":     h.Change,
		"ChangeArgs": h.ChangeArgs,
		"Toggle":     h.Toggle,
		"Pin":        h.Pin,
		"Move":       h.Move,
		"TreeToggle": h.TreeToggle,
		"Rename":     h.Rename,
		"Activate":   h.Activate,
		"Submit":     h.Submit,
		"View":       h.View,
		"Scroll":     h.Scroll,
		"Configure":  h.Configure,
		"Area":       h.Area,
		"Resize":     h.Resize,
		"Gesture":    h.Gesture,
		"Key":        h.Key,
		"Wheel":      h.Wheel,
		"Press":      h.Press,
		"Release":    h.Release,
		"Double":     h.Double,
		"Motion":     h.Motion,
		"Enter":      h.Enter,
		"Leave":      h.Leave,
		"KeyRelease": h.KeyRelease,
	}
}
