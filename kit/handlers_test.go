// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// handlerEvents is the event that must reach each Handlers field.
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
	"Browse":     func(n *Base) Event { return BrowseEvent{N: n} },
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

// recorder is a func of fn's type that counts its calls in *calls.
func recorder(fn reflect.Type, calls *int) reflect.Value {
	return reflect.MakeFunc(fn, func([]reflect.Value) []reflect.Value {
		*calls++

		return nil
	})
}

func handlersWith(field string, calls *int) Handlers {
	var h Handlers
	f := reflect.ValueOf(&h).Elem().FieldByName(field)
	f.Set(recorder(f.Type(), calls))

	return h
}

func CheckHandlerFields(t *testing.T) {
	t.Run("HandlersFieldsAreCovered", func(t *testing.T) {
		ht := reflect.TypeFor[Handlers]()
		for field := range ht.Fields() {
			_, ok := handlerEvents[field.Name]
			require.True(t, ok, "Handlers.%s needs an entry in handlerEvents", field.Name)
		}
		require.Len(t, handlerEvents, ht.NumField())
	})

	t.Run("HandlersEveryFieldIsWired", func(t *testing.T) {
		ht := reflect.TypeFor[Handlers]()
		for i := range ht.NumField() {
			field := ht.Field(i).Name
			other := ht.Field((i + 1) % ht.NumField()).Name
			t.Run(field, func(t *testing.T) {
				var calls, otherCalls int
				n := newTestCaption("").BaseWidget()
				On(n, handlersWith(field, &calls))
				require.False(t, reflect.ValueOf(Callbacks(n)).FieldByName(field).IsNil(), "On to Callbacks")

				n.On(handlerEvents[field](n))
				require.Equal(t, 1, calls, "dispatch")

				On(n, handlersWith(other, &otherCalls)) // merge keeps both
				cb := reflect.ValueOf(Callbacks(n))
				require.False(t, cb.FieldByName(field).IsNil(), "merge keeps the first")
				require.False(t, cb.FieldByName(other).IsNil(), "merge adds the second")

				var replaced int
				On(n, handlersWith(field, &replaced)) // same kind replaces
				n.On(handlerEvents[field](n))
				require.Equal(t, 1, calls)
				require.Equal(t, 1, replaced)
			})
		}
	})
}

func bindingCount() int {
	bindingsMu.Lock()
	defer bindingsMu.Unlock()

	return len(bindings)
}

func CheckBindingRemoval(t *testing.T) {
	t.Run("UnbindLeavesNoMapEntry", func(t *testing.T) {
		before := bindingCount()
		ctx := NewContext(newTestStack())
		Bind(ctx)
		require.Equal(t, before+1, bindingCount())
		Unbind(ctx)
		require.Equal(t, before, bindingCount())
	})

	t.Run("UnbindKeepsCallerReplacedOn", func(t *testing.T) {
		ctx := NewContext(newTestStack())
		Bind(ctx)
		called := false
		ctx.On = func(Event) { called = true }
		Unbind(ctx)
		ctx.On(CallEvent{})
		require.True(t, called)
	})

	t.Run("DispatchRacesUnbindSafely", func(t *testing.T) {
		for range 50 {
			ctx := NewContext(newTestStack())
			Bind(ctx)
			on := ctx.On
			var wg sync.WaitGroup
			wg.Add(2)
			go func() {
				defer wg.Done()

				for range 100 {
					on(CallEvent{Fn: func() {}})
				}
			}()
			go func() {
				defer wg.Done()
				Unbind(ctx)
			}()
			wg.Wait()
		}
	})
}

func CheckBindingCleanup(t *testing.T) {
	before := bindingCount()
	func() {
		ctx := NewContext(newTestStack())
		Bind(ctx)
		ctx.Free() // the kit's own registry would otherwise keep it alive
	}()
	require.Eventually(t, func() bool {
		runtime.GC()

		return bindingCount() == before
	}, 5*time.Second, 10*time.Millisecond)
}

func CheckRejectedReplacement(t *testing.T) {
	parent := &acceptFixture{accept: func(child *Base) bool { return Is[*rowFixture](child) }}
	InitBase(parent)
	old, next := newTestRow(), newTestCaption("not a row")
	other := newTestStack(next)
	require.True(t, parent.Add(old))
	require.Nil(t, Replace(parent, old, next))
	require.Same(t, old, parent.Child(0))
	require.Same(t, next, other.Child(0))
}
