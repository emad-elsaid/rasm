// SPDX-License-Identifier: GPL-3.0-or-later

package huestrip_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/huestrip"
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
	hue.Drag(&rasm.InputEvent{X: hue.X + hue.W/2, Y: hue.Y + 2})
	require.InDelta(t, 0.5, sp.HSV()[0], 0.01)
	hue.Drag(&rasm.InputEvent{X: hue.X + hue.W + 20, Y: hue.Y + 2})
	require.InDelta(t, 0.9999, sp.HSV()[0], 1e-6)
}

func TestHSVRGBA(t *testing.T) {
	cases := []struct {
		h, s, v          float32
		r, g, b          float32
		hOut, sOut, vOut float32
	}{
		{0, 1, 1, 1, 0, 0, 0, 1, 1},
		{1.0 / 3, 1, 1, 0, 1, 0, 1.0 / 3, 1, 1},
		{2.0 / 3, 1, 1, 0, 0, 1, 2.0 / 3, 1, 1},
		{0.5, 1, 1, 0, 1, 1, 0.5, 1, 1},
		{0, 0, 1, 1, 1, 1, 0, 0, 1},
		{0, 0, 0, 0, 0, 0, 0, 0, 0},
	}
	for _, c := range cases {
		r, g, b := huestrip.HSVToRGB(c.h, c.s, c.v)
		require.InDelta(t, c.r, r, 1e-6, "hsv %v rgb", c.h)
		require.InDelta(t, c.g, g, 1e-6)
		require.InDelta(t, c.b, b, 1e-6)

		h, s, v := huestrip.RGBToHSV(r, g, b)
		require.InDelta(t, c.hOut, h, 1e-5)
		require.InDelta(t, c.sOut, s, 1e-5)
		require.InDelta(t, c.vOut, v, 1e-5)
	}

	// a wrap: hue 1 renders as red
	require.Equal(t, huestrip.HSVRGBA(0, 1), huestrip.HSVRGBA(1, 1))
}
