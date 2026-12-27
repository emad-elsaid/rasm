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
	t.Run("default lifetime starts on display", func(t *testing.T) {
		w := rasm.Init(&Toast{Message: text.Text{Text: "Saved"}})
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
		w := rasm.Init(&Toast{Message: text.Text{Text: "Saved"}, Duration: time.Second, OnDismiss: func() { count++ }})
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
		w := rasm.Init(&Toast{Message: text.Text{Text: "Offline"}, Duration: -1, OnDismiss: func() { count++ }})
		s := coretest.New(w, 360, 100)

		defer s.Close()

		s.Frame()
		s.Advance(time.Minute)
		s.Frame()
		require.True(t, w.Visible())

		closeButton := w.ChildBase(0).ChildBase(1)
		s.Click(closeButton.X+5, closeButton.Y+5, 0)
		s.Frame()
		require.False(t, w.Visible())
		require.Equal(t, 1, count)

		w.Show("Online")
		s.Frame()
		require.True(t, w.Visible())
	})
}
