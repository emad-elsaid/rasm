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
	r := rasm.Init(&Radio{})
	r.Label.SetText("Pick")

	rd := rasm.NewRenderer()
	coretest.Frame(rd, 200, 80)

	rd.ViewScale = 1.5

	w, h := rasm.Layout(r, rd, rasm.Loose(0)).Preferred()
	rasm.Layout(r, rd, rasm.Tight(w, h)).At(rd, 0, 0)

	require.GreaterOrEqual(t, float32(r.Label.Box().W), rd.TextWidth("Pick", false))
}

func TestRadio_Press(t *testing.T) {
	rd := rasm.NewRenderer()
	r := rasm.Init(&Radio{})

	r.Label.SetText("Pick")

	w, h := rasm.Layout(r, rd, rasm.Loose(0)).Preferred()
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
