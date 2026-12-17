// SPDX-License-Identifier: GPL-3.0-or-later

package hsvcircle_test

import (
	"math"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/swatch"
	"github.com/stretchr/testify/require"
)

func TestPickerWheelMapping(t *testing.T) {
	sw := swatch.New("", kit.Color{1, 0, 0, 1}, swatch.Opt{})
	p := colorpicker.New(sw)
	testRD := kit.NewRenderer()
	w, h := kit.Natural(p, testRD)
	kit.Arrange(p, 0, 0, w, h, testRD)

	// circle: the hue is the angle, red at the bottom, saturation the radius
	area := p.Circle
	cx, cy, r := float32(area.X+area.W/2), float32(area.Y+area.H/2), float32(area.W/2-1)
	area.Drag(&kit.InputEvent{X: int(cx), Y: int(cy + r)})
	require.InDelta(t, 0, p.HSV()[0], 0.02)
	require.InDelta(t, 1, p.HSV()[1], 0.02)

	th := -math.Pi / 3 // hue 1/3
	area.Drag(&kit.InputEvent{
		X: int(float32(cx) + r*float32(math.Sin(th))),
		Y: int(cy - r*float32(math.Cos(th))),
	})
	require.InDelta(t, 1.0/3, p.HSV()[0], 0.02)
	require.InDelta(t, 1, p.HSV()[1], 0.02)

	// wheel over a part steps the value (Blender's 0.05 per notch)
	p.SetHSV(p.HSV()[0], p.HSV()[1], 0.5)
	area.Wheel(&kit.InputEvent{Delta: 2})
	require.InDelta(t, 0.6, p.HSV()[2], 1e-5)
}
