// SPDX-License-Identifier: GPL-3.0-or-later

package radio

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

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
