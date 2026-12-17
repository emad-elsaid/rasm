// SPDX-License-Identifier: GPL-3.0-or-later

package huestrip_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/swatch"
	"github.com/stretchr/testify/require"
)

func TestPickerHueStripMapping(t *testing.T) {
	sqSw := swatch.New("", kit.Color{1, 0, 0, 1}, swatch.Opt{Picker: "square"})
	sp := colorpicker.New(sqSw)
	testRD := kit.NewRenderer()
	w, h := kit.Natural(sp, testRD)
	kit.Arrange(sp, 0, 0, w, h, testRD)
	// hue strip: x is the hue, clamped just below 1 at the right edge
	hue := sp.HueStrip
	hue.Drag(&kit.InputEvent{X: hue.X + hue.W/2, Y: hue.Y + 2})
	require.InDelta(t, 0.5, sp.HSV()[0], 0.01)
	hue.Drag(&kit.InputEvent{X: hue.X + hue.W + 20, Y: hue.Y + 2})
	require.InDelta(t, 0.9999, sp.HSV()[0], 1e-6)
}
