// SPDX-License-Identifier: GPL-3.0-or-later

package huestrip_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/stretchr/testify/require"
)

func TestHueStrip_Drag(t *testing.T) {
	sqSw := swatch.New("", rasm.Color{1, 0, 0, 1}, swatch.Opt{Picker: "square"})
	sp := colorpicker.New(sqSw)
	testRD := rasm.NewRenderer()
	w, h := rasm.Natural(sp, testRD)
	rasm.Arrange(sp, 0, 0, w, h, testRD)

	// hue strip: x is the hue, clamped just below 1 at the right edge
	hue := sp.HueStrip
	hue.Press(&input.Event{X: hue.X + hue.W/2, Y: hue.Y + 2})
	require.InDelta(t, 0.5, sp.HSV()[0], 0.01)
	hue.Drag(&input.Event{X: hue.X + hue.W + 20, Y: hue.Y + 2})
	require.InDelta(t, 0.9999, sp.HSV()[0], 1e-6)
}
