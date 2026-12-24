// SPDX-License-Identifier: GPL-3.0-or-later

package hsvcircle_test

import (
	"math"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/stretchr/testify/require"
)

func TestHSVCircle_Drag(t *testing.T) {
	sw := swatch.New("", rasm.Color{0, 1, 0, 1}, swatch.Opt{})
	p := colorpicker.New(sw)
	testRD := rasm.NewRenderer()
	w, h := rasm.Natural(p, testRD)
	rasm.Arrange(p, 0, 0, w, h, testRD)

	// circle: the hue is the angle, red at the bottom, saturation the radius
	area := p.Circle
	cx, cy, r := float32(area.X+area.W/2), float32(area.Y+area.H/2), float32(area.W/2-1)
	area.Press(&input.Event{X: int(cx), Y: int(cy + r)})
	require.InDelta(t, 0, p.HSV()[0], 0.02)
	require.InDelta(t, 1, p.HSV()[1], 0.02)

	th := -math.Pi / 3 // hue 1/3
	area.Drag(&input.Event{
		X: int(float32(cx) + r*float32(math.Sin(th))),
		Y: int(cy - r*float32(math.Cos(th))),
	})
	require.InDelta(t, 1.0/3, p.HSV()[0], 0.02)
	require.InDelta(t, 1, p.HSV()[1], 0.02)

	// Each wheel notch changes the value by 0.05.
	p.SetHSV(p.HSV()[0], p.HSV()[1], 0.5)
	area.Wheel(&input.Event{Delta: 2})
	require.InDelta(t, 0.6, p.HSV()[2], 1e-5)
}
