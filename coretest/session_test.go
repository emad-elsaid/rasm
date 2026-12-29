// SPDX-License-Identifier: GPL-3.0-or-later

package coretest_test

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/checkbox"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/hotkey"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func TestSession_Close(t *testing.T) {
	for _, mode := range []string{"activate", "press"} {
		t.Run("cancel hotkey capture after "+mode, func(t *testing.T) {
			w := &hotkey.Hotkey{Text: "Ctrl A"}
			s := coretest.New(w, 150, 60)

			if mode == "press" {
				s.Press(w.Box().X+w.Box().W/2, w.Box().Y+w.Box().H/2, 0)
				require.Same(t, &w.Base, s.Ctx.Grab)
			} else {
				w.Activate()
			}

			require.True(t, hotkey.Capturing(w))
			s.Close()
			require.False(t, hotkey.Capturing(w))
			require.Equal(t, "Ctrl A", w.Text)

			next := coretest.New(w, 150, 60)
			defer next.Close()

			next.Click(w.Box().X+w.Box().W/2, w.Box().Y+w.Box().H/2, 0)
			require.Same(t, &w.Base, next.Focus())
			next.Key("b", "b", input.Ctrl)
			require.Equal(t, "Ctrl B", w.Text)
		})
	}

	t.Run("old history cannot edit a remounted checkbox", func(t *testing.T) {
		b := &checkbox.Checkbox{Label: text.Text{String: "value"}}
		s := coretest.New(b, 150, 60)
		s.Click(b.Box().X+b.Box().W/2, b.Box().Y+b.Box().H/2, 0)

		h := &s.Ctx.History
		undo, redo := h.Depth()
		require.Equal(t, 1, undo)
		require.Zero(t, redo)
		require.True(t, s.Ctx.TakeFocus(b))
		s.Close()

		next := coretest.New(b, 150, 60)
		defer next.Close()

		require.False(t, h.Undo())
		require.False(t, h.Redo())
		require.InDelta(t, 1, b.Value, 0)
		require.Nil(t, s.Focus())
		require.Nil(t, s.Ctx.Hover)
		require.Same(t, next.Ctx, b.Ctx())
	})

	t.Run("focused header without grab", func(t *testing.T) {
		s := coretest.New(&column.Column{}, 150, 60)
		f := &textfield.TextField{Text: "value"}
		s.Ctx.SetHeader(f)
		s.Frame()
		s.Ctx.FocusNode(f)
		require.NotNil(t, f.ActiveEdit())
		require.Nil(t, s.Ctx.Grab)

		s.Close()
		require.Nil(t, f.ActiveEdit())
		require.Nil(t, f.Ctx())
		require.Nil(t, s.Focus())
	})

	t.Run("close during undo discards redo", func(t *testing.T) {
		b := &checkbox.Checkbox{Label: text.Text{String: "value"}}
		s := coretest.New(b, 150, 60)
		s.Click(b.Box().X+b.Box().W/2, b.Box().Y+b.Box().H/2, 0)

		b.OnChange = func(bool) { s.Close() }

		require.True(t, s.Ctx.History.Undo())
		require.Nil(t, b.Ctx())
		require.False(t, s.Ctx.EventsEnabled())
		require.False(t, s.Ctx.History.Redo())
	})

	t.Run("close during tap", func(t *testing.T) {
		b := &checkbox.Checkbox{Label: text.Text{String: "value"}}
		s := coretest.New(b, 150, 60)

		var events []rasm.Event

		b.OnChange = func(bool) {
			s.Close()
			require.Nil(t, b.Ctx())

			next := coretest.New(b, 150, 60)
			t.Cleanup(next.Close)

			next.Ctx.Tap = func(e rasm.Event) { events = append(events, e) }
		}

		x, y := float32(b.Box().X+b.Box().W/2), float32(b.Box().Y+b.Box().H/2)
		s.Touch(1, input.TouchDown, x, y, 0)
		s.Touch(1, input.TouchUp, x, y, 0)

		require.NotNil(t, b.Ctx())
		require.NotSame(t, s.Ctx, b.Ctx())
		require.Empty(t, events)
		require.Nil(t, s.Ctx.Grab)
		require.False(t, s.Ctx.History.Undo())
	})
}

func TestSession_Advance(t *testing.T) {
	s := coretest.New(rasm.Init(&column.Column{}), 100, 80)
	defer s.Close()

	start := s.Now()
	host := s.Ctx.Host

	var calls []string

	host.After(3*time.Second, func() { calls = append(calls, "last") })

	cancelled := host.After(time.Second, func() { t.Fatal("cancelled timer fired") })
	host.After(time.Second, func() {
		require.Equal(t, start.Add(time.Second), s.Ctx.Now())

		calls = append(calls, "first")

		host.After(time.Second, func() { calls = append(calls, "nested") })
	})
	host.After(time.Second, func() { calls = append(calls, "second") })
	cancelled.Stop()
	s.Advance(2 * time.Second)

	require.Equal(t, []string{"first", "second", "nested"}, calls)
	s.Advance(time.Second)
	require.Equal(t, []string{"first", "second", "nested", "last"}, calls)
	s.Frame()
	require.Equal(t, start.Add(3*time.Second), s.Now())
}
