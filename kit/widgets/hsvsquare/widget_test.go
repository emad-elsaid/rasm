// SPDX-License-Identifier: GPL-3.0-or-later

package hsvsquare_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/colorpicker"
	"github.com/emad-elsaid/bui-go/kit/widgets/swatch"
	"github.com/stretchr/testify/require"
)

func TestPickerSquareMapping(t *testing.T) {
	sqSw := swatch.New("", kit.Color{1, 0, 0, 1}, swatch.Opt{Picker: "square"})
	sp := colorpicker.New(sqSw)
	testRD := kit.NewRenderer()
	w, h := kit.Natural(sp, testRD)
	kit.Arrange(sp, 0, 0, w, h, testRD)
	a := sp.Square
	a.Drag(&kit.InputEvent{X: a.X + 1, Y: a.Y + 1})
	require.InDelta(t, 0, sp.HSV()[1], 0.02)
	require.InDelta(t, 1, sp.HSV()[2], 0.02)
	a.Drag(&kit.InputEvent{X: a.X + a.W - 1, Y: a.Y + a.H - 1})
	require.InDelta(t, 1, sp.HSV()[1], 0.02)
	require.InDelta(t, 0, sp.HSV()[2], 0.02)
}
