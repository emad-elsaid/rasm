// SPDX-License-Identifier: GPL-3.0-or-later

package core

import (
	"reflect"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

// handlerEvents is the event that must reach each Handlers field.
var handlerEvents = map[string]func(n *kit.Node) kit.Event{
	"Click":      func(n *kit.Node) kit.Event { return kit.ClickEvent{N: n} },
	"Change":     func(n *kit.Node) kit.Event { return kit.ChangeEvent{N: n} },
	"ChangeArgs": func(n *kit.Node) kit.Event { return kit.ChangeEvent{N: n, A: 1, B: 2} },
	"Toggle":     func(n *kit.Node) kit.Event { return kit.ChangeEvent{N: n, A: 1} },
	"Pin":        func(n *kit.Node) kit.Event { return kit.ToggleEvent{N: n, Column: -1} },
	"Move":       func(n *kit.Node) kit.Event { return kit.MoveEvent{N: n} },
	"TreeToggle": func(n *kit.Node) kit.Event { return kit.ToggleEvent{N: n, Column: 0} },
	"Rename":     func(n *kit.Node) kit.Event { return kit.RenameEvent{N: n} },
	"Activate":   func(n *kit.Node) kit.Event { return kit.ActivateEvent{N: n} },
	"Submit":     func(n *kit.Node) kit.Event { return kit.SubmitEvent{N: n} },
	"Browse":     func(n *kit.Node) kit.Event { return kit.BrowseEvent{N: n} },
	"View":       func(n *kit.Node) kit.Event { return kit.ViewEvent{N: n} },
	"Scroll":     func(n *kit.Node) kit.Event { return kit.ScrollEvent{N: n} },
	"Configure":  func(n *kit.Node) kit.Event { return kit.ConfigureEvent{N: n} },
	"Area":       func(n *kit.Node) kit.Event { return kit.AreaEvent{N: n} },
	"Resize":     func(n *kit.Node) kit.Event { return kit.ResizeEvent{N: n} },
	"Gesture":    func(n *kit.Node) kit.Event { return kit.GestureEvent{N: n} },
	"Key":        func(n *kit.Node) kit.Event { return kit.KeyEvent{N: n, Down: true} },
	"Wheel":      func(n *kit.Node) kit.Event { return kit.WheelEvent{N: n} },
	"Press":      func(n *kit.Node) kit.Event { return kit.PointerEvent{N: n, Kind: kit.EvPress} },
	"Release":    func(n *kit.Node) kit.Event { return kit.PointerEvent{N: n, Kind: kit.EvRelease} },
	"Double":     func(n *kit.Node) kit.Event { return kit.PointerEvent{N: n, Kind: kit.EvDouble} },
	"Motion":     func(n *kit.Node) kit.Event { return kit.PointerEvent{N: n, Kind: kit.EvMotion} },
	"Enter":      func(n *kit.Node) kit.Event { return kit.PointerEvent{N: n, Kind: kit.EvEnter} },
	"Leave":      func(n *kit.Node) kit.Event { return kit.PointerEvent{N: n, Kind: kit.EvLeave} },
	"KeyRelease": func(n *kit.Node) kit.Event { return kit.KeyReleaseEvent{N: n} },
}

// recorder is a func of fn's type that counts its calls in *calls.
func recorder(fn reflect.Type, calls *int) reflect.Value {
	return reflect.MakeFunc(fn, func([]reflect.Value) []reflect.Value {
		*calls++
		return nil
	})
}

func handlersWith(t *testing.T, field string, calls *int) Handlers {
	var h Handlers
	f := reflect.ValueOf(&h).Elem().FieldByName(field)
	f.Set(recorder(f.Type(), calls))
	return h
}

func TestHandlersFieldsAreCovered(t *testing.T) {
	ht := reflect.TypeOf(Handlers{})
	for i := 0; i < ht.NumField(); i++ {
		_, ok := handlerEvents[ht.Field(i).Name]
		require.True(t, ok, "Handlers.%s needs an entry in handlerEvents", ht.Field(i).Name)
	}
	require.Len(t, handlerEvents, ht.NumField())
	// internal state: one field per Handlers field, plus motionMeta and ext
	require.Equal(t, ht.NumField()+2, reflect.TypeOf(handler{}).NumField(), "handler and Handlers drifted")
}

func TestHandlersEveryFieldIsWired(t *testing.T) {
	ht := reflect.TypeOf(Handlers{})
	for i := 0; i < ht.NumField(); i++ {
		field := ht.Field(i).Name
		other := ht.Field((i + 1) % ht.NumField()).Name
		t.Run(field, func(t *testing.T) {
			var calls, otherCalls int
			n := kit.NewLabel().BaseWidget()
			On(n, handlersWith(t, field, &calls))
			require.False(t, reflect.ValueOf(Callbacks(n)).FieldByName(field).IsNil(), "On to Callbacks")

			n.On(handlerEvents[field](n))
			require.Equal(t, 1, calls, "dispatch")

			On(n, handlersWith(t, other, &otherCalls)) // merge keeps both
			cb := reflect.ValueOf(Callbacks(n))
			require.False(t, cb.FieldByName(field).IsNil(), "merge keeps the first")
			require.False(t, cb.FieldByName(other).IsNil(), "merge adds the second")

			var replaced int
			On(n, handlersWith(t, field, &replaced)) // same kind replaces
			n.On(handlerEvents[field](n))
			require.Equal(t, 1, calls)
			require.Equal(t, 1, replaced)
		})
	}
}
