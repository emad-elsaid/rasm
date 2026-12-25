// SPDX-License-Identifier: GPL-3.0-or-later

package textline

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/stretchr/testify/require"
)

func TestTextLine_Measure(t *testing.T) {
	w := New("Save")
	s := coretest.New(w, 240, 100)

	defer s.Close()

	width, height := w.Measure(s.Ctx.RD)
	require.Positive(t, width)
	require.InDelta(t, s.Ctx.RD.LineHeight(), height, 0.01)
	w.SetText("Save the current document")

	longer, _ := w.Measure(s.Ctx.RD)
	require.Greater(t, longer, width)
}

func TestTextLine_Draw(t *testing.T) {
	w := New("abcdefghijklmno")
	s := coretest.New(w, 300, 100)

	defer s.Close()

	rasm.Arrange(w, 0, 0, 29, 100, s.Ctx.RD)

	frame := s.Frame()

	require.Equal(t, 29, w.W)

	for i, pixel := range frame.Pixels() {
		if pixel != frame.Pixels()[0] {
			require.Less(t, i%300, w.W)
		}
	}
}

func TestCaption_SetText(t *testing.T) {
	w := New("hello")
	ctx := rasm.NewContext(w)

	defer ctx.Free()

	ctx.LayoutDirty = false

	w.SetText("hello")
	require.Equal(t, "hello", w.Text)
	require.Empty(t, ctx.Dirty)
	require.True(t, ctx.LayoutDirty)
}
