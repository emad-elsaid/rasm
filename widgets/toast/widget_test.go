// SPDX-License-Identifier: GPL-3.0-or-later

package toast

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestToast_Init(t *testing.T) {
	t.Run("mounted button keeps its owner", func(t *testing.T) {
		w := &Toast{}
		button := w.Child(1)
		s := coretest.New(button, 100, 50)

		defer s.Close()

		require.Panics(t, w.Init)
		require.Same(t, s.Ctx, button.BaseWidget().Ctx())
		require.Nil(t, button.BaseWidget().Parent())
	})

	t.Run("wrapping changes the control height", func(t *testing.T) {
		w := &Toast{Message: text.Text{String: "Saved", Wrap: true}}
		s := coretest.New(w, 180, 160)

		defer s.Close()

		s.Frame()

		height := w.Message.Box().H
		require.Equal(t, height, w.closeButton.Box().H)

		w.Message.String = "The project has been saved in the selected directory."
		w.Redraw()
		s.Frame()
		require.Greater(t, w.Message.Box().H, height)
		require.Equal(t, w.Message.Box().H, w.closeButton.Box().H)
		require.Less(t, w.closeButton.Box().H, w.Box().H)
	})

	t.Run("default lifetime starts on display", func(t *testing.T) {
		w := rasm.Init(&Toast{Message: text.Text{String: "Saved"}})
		s := coretest.New(w, 360, 100)

		defer s.Close()

		s.Advance(time.Minute)
		s.Frame()
		s.Advance(4 * time.Second)
		s.Frame()
		require.True(t, w.Visible())
		s.Advance(time.Second)
		s.Frame()
		require.False(t, w.Visible())
	})

	t.Run("restart and resize", func(t *testing.T) {
		count := 0
		w := rasm.Init(
			&Toast{Message: text.Text{String: "Saved"}, Duration: time.Second, OnDismiss: func() { count++ }},
		)
		s := coretest.New(w, 360, 100)

		defer s.Close()

		s.Frame()
		s.Advance(600 * time.Millisecond)
		w.Show("Uploaded")
		s.Frame()
		s.Advance(400 * time.Millisecond)
		s.Resize(420, 100)
		s.Frame()
		require.True(t, w.Visible())
		require.Zero(t, count)

		s.Advance(600 * time.Millisecond)
		s.Frame()
		require.False(t, w.Visible())
		w.Dismiss()
		require.Equal(t, 1, count)
	})

	t.Run("manual dismissal", func(t *testing.T) {
		count := 0
		w := rasm.Init(&Toast{Message: text.Text{String: "Offline"}, Duration: -1, OnDismiss: func() { count++ }})
		s := coretest.New(w, 360, 100)

		defer s.Close()

		s.Frame()
		s.Advance(time.Minute)
		s.Frame()
		require.True(t, w.Visible())

		require.Same(t, &w.Message, w.Child(0).Child(1))
		require.Same(t, &w.closeButton, w.Child(1))

		closeButton := w.ChildBase(1)
		w.SetEnabled(false)
		s.Click(closeButton.Box().X+5, closeButton.Box().Y+5, 0)
		require.True(t, w.Visible())
		w.SetEnabled(true)
		s.Click(closeButton.Box().X+5, closeButton.Box().Y+5, 0)
		s.Frame()
		require.False(t, w.Visible())
		require.Equal(t, 1, count)

		w.Show("Online")
		s.Frame()
		require.True(t, w.Visible())
	})
}

func TestToast_Frame(t *testing.T) {
	t.Run("disable the timer while hidden", func(t *testing.T) {
		w := &Toast{Duration: time.Second}
		s := coretest.New(w, 360, 100)

		defer s.Close()

		s.Frame()
		w.SetVisible(false)

		w.Duration = -1
		w.Redraw()
		s.Advance(2 * time.Second)
		s.Frame()

		w.Duration = time.Second
		w.SetVisible(true)
		w.Redraw()
		s.Frame()
		require.True(t, w.Visible())
		s.Advance(time.Second)
		s.Frame()
		require.False(t, w.Visible())
	})

	t.Run("redraw shortens the current lifetime", func(t *testing.T) {
		w := &Toast{Duration: time.Minute}
		s := coretest.New(w, 360, 100)

		defer s.Close()

		s.Frame()
		s.Advance(time.Second)

		w.Duration = 2 * time.Second
		w.Redraw()
		s.Frame()
		require.True(t, w.Visible())
		s.Advance(time.Second)
		s.Frame()
		require.False(t, w.Visible())
	})

	t.Run("enable a timer on a visible toast", func(t *testing.T) {
		w := &Toast{Duration: -1}
		s := coretest.New(w, 360, 100)

		defer s.Close()

		s.Frame()
		s.Advance(time.Minute)

		w.Duration = 0

		s.Ctx.Redraw()
		s.Frame()
		require.True(t, w.Visible())
		s.Advance(5 * time.Second)
		s.Frame()
		require.False(t, w.Visible())
	})
}
