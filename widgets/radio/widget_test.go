// SPDX-License-Identifier: GPL-3.0-or-later

package radio

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

func TestRadio_Layout(t *testing.T) {
	t.Run("empty and hidden captions", func(t *testing.T) {
		rd := rasm.NewRenderer()
		r := rasm.Init(&Radio{})

		rd.TextScale = 1

		width, height := rasm.Natural(r, rd)

		rd.TextScale = 2

		w, h := rasm.Natural(r, rd)
		require.InDelta(t, width, w, 0)
		require.InDelta(t, height, h, 0)
		r.Label.SetText("Pick")

		_, h = rasm.Natural(r, rd)
		require.Greater(t, h, height)
		r.Label.SetVisible(false)

		w, h = rasm.Natural(r, rd)
		require.InDelta(t, width, w, 0)
		require.InDelta(t, height, h, 0)
	})

	r := rasm.Init(&Radio{})
	r.Label.SetText("Pick")

	rd := rasm.NewRenderer()
	coretest.Frame(rd, 200, 80)

	rd.ViewScale = 1.5

	w, h := rasm.Natural(r, rd)
	rasm.Arrange(r, 0, 0, w, h, rd)

	require.GreaterOrEqual(t, float32(r.Label.W), rd.TextWidth("Pick", false))

	rasm.Arrange(r, 0, 0, w, h*4, rd)
	require.GreaterOrEqual(t, float32(r.Label.W), rd.TextWidth("Pick", false))
	require.LessOrEqual(t, r.Label.X, int(rd.LayoutUnit()+rd.LayoutPad()))

	rasm.Arrange(r, 0, 0, 3, h*4, rd)
	require.LessOrEqual(t, r.Label.X+r.Label.W, r.X+r.W)
}

func TestRadio_Press(t *testing.T) {
	rd := rasm.NewRenderer()
	r := rasm.Init(&Radio{})

	r.Label.SetText("Pick")

	w, h := rasm.Natural(r, rd)
	require.InDelta(t, rd.LayoutUnit()+rd.TextWidth(r.LabelValue(), false)+rd.LayoutPad(), w, 0)
	require.InDelta(t, rd.Unit(), h, 0)
	require.Zero(t, r.Value)

	require.Equal(t, 1, r.Press(&input.Event{}))
	require.InDelta(t, 1.0, r.Value, 0)

	text, ok := r.ToText()
	require.True(t, ok)
	require.Equal(t, "1", text)
	// a radio only ever turns itself on
	r.Press(&input.Event{})
	require.InDelta(t, 1.0, r.Value, 0)
}
