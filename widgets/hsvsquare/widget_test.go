// SPDX-License-Identifier: GPL-3.0-or-later

package hsvsquare_test

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/colorpicker"
	"github.com/emad-elsaid/rasm/widgets/swatch"
	"github.com/stretchr/testify/require"
)

func TestHSVSquare_Drag(t *testing.T) {
	sqSw := swatch.New("", rasm.Color{1, 0, 0, 1}, swatch.Opt{Picker: "square"})
	sp := colorpicker.New(sqSw)
	testRD := rasm.NewRenderer()
	w, h := rasm.Natural(sp, testRD)
	rasm.Arrange(sp, 0, 0, w, h, testRD)

	a := sp.Square
	a.Press(&input.Event{X: a.X + 1, Y: a.Y + 1})
	require.InDelta(t, 0, sp.HSV()[1], 0.02)
	require.InDelta(t, 1, sp.HSV()[2], 0.02)

	a.Drag(&input.Event{X: a.X + a.W - 1, Y: a.Y + a.H - 1})
	require.InDelta(t, 1, sp.HSV()[1], 0.02)
	require.InDelta(t, 0, sp.HSV()[2], 0.02)
}
