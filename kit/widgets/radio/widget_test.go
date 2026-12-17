// SPDX-License-Identifier: GPL-3.0-or-later

package radio

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

var testRD = kit.NewRenderer()

func TestRadioSelection(t *testing.T) {
	kit.SetScale(1)
	r := New()
	r.Label = "Pick"
	w, h := kit.Natural(r, testRD)
	require.Equal(t, testRD.Unit()+int(testRD.TextWidth(r.Label, false))+testRD.Pad(), w)
	require.Equal(t, testRD.Unit(), h)
	require.Zero(t, r.Value)

	require.Equal(t, 1, r.Press(&kit.InputEvent{}))
	require.InDelta(t, 1.0, r.Value, 0)
	text, ok := r.ToText()
	require.True(t, ok)
	require.Equal(t, "1", text)
	// a radio only ever turns itself on
	r.Press(&kit.InputEvent{})
	require.InDelta(t, 1.0, r.Value, 0)
}
