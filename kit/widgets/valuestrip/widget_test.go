// SPDX-License-Identifier: GPL-3.0-or-later

package valuestrip_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/swatch"
	"github.com/stretchr/testify/require"
)

func TestPickerValueStripMapping(t *testing.T) {
	sw := swatch.New("", kit.Color{1, 0, 0, 1}, swatch.Opt{})
	p := colorpicker.New(sw)
	testRD := kit.NewRenderer()
	w, h := kit.Natural(p, testRD)
	kit.Arrange(p, 0, 0, w, h, testRD)

	// the value strip: top is v=1, bottom v=0
	strip := p.ValueStrip
	strip.Drag(&kit.InputEvent{X: strip.X + strip.W/2, Y: strip.Y + 1})
	require.InDelta(t, 1, p.HSV()[2], 0.02)
	strip.Drag(&kit.InputEvent{X: strip.X + strip.W/2, Y: strip.Y + strip.H - 1})
	require.InDelta(t, 0, p.HSV()[2], 0.02)
}
