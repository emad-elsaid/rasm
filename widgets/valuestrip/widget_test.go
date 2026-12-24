// SPDX-License-Identifier: GPL-3.0-or-later

package valuestrip_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/stretchr/testify/require"
)

func TestValueStrip_Drag(t *testing.T) {
	sw := swatch.New("", rasm.Color{0.5, 0, 0, 1}, swatch.Opt{})
	p := colorpicker.New(sw)
	testRD := rasm.NewRenderer()
	w, h := rasm.Natural(p, testRD)
	rasm.Arrange(p, 0, 0, w, h, testRD)

	// the value strip: top is v=1, bottom v=0
	strip := p.ValueStrip
	strip.Press(&input.Event{X: strip.X + strip.W/2, Y: strip.Y + 1})
	require.InDelta(t, 1, p.HSV()[2], 0.02)
	strip.Drag(&input.Event{X: strip.X + strip.W/2, Y: strip.Y + strip.H - 1})
	require.InDelta(t, 0, p.HSV()[2], 0.02)
}
