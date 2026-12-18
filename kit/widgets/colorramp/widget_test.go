// SPDX-License-Identifier: GPL-3.0-or-later

package colorramp

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/number"
	"github.com/emad-elsaid/bui-go/kit/widgets/ramp"
	"github.com/emad-elsaid/bui-go/kit/widgets/swatch"
	"github.com/stretchr/testify/require"
)

func requireStops(t *testing.T, want, got []ColorStop) {
	t.Helper()
	require.Len(t, got, len(want))

	for i := range want {
		require.InDelta(t, want[i].Pos, got[i].Pos, 1e-6)

		for c := range want[i].Color {
			require.InDelta(t, want[i].Color[c], got[i].Color[c], 1e-6)
		}
	}
}

func TestColorRampStops(t *testing.T) {
	t.Run("replace and extend large gradient", func(t *testing.T) {
		stops := make([]ColorStop, 33)
		for i := range stops {
			stops[i] = ColorStop{Pos: float64(i) / 32, Color: kit.Color{float32(i) / 32, 0, 0, 1}}
		}
		var got []ColorStop
		editor := New(nil, Opt{OnChange: func(s []ColorStop) { got = s }})
		SetColorRampStops(editor, stops)
		requireStops(t, stops, got)
		require.Equal(t, stops[32].Color, ColorRampEvaluate(editor, 1))
		ColorRampAddStop(editor, 63.0/64)
		require.Len(t, got, 34)
		require.Equal(t, float32(63.0/64), ColorRampActive(editor).Color[0])
	})

	red := kit.Color{1, 0, 0, 1}
	black := kit.Color{0, 0, 0, 1}
	white := kit.Color{1, 1, 1, 1}
	defaults := New(nil, Opt{})
	requireStops(t, fallbackColorStops(), ColorRampStops(defaults))
	require.InDelta(t, 0.5, ColorRampEvaluate(defaults, 0.5)[0], 1e-6)
	var got []ColorStop
	editor := New([]ColorStop{
		{Pos: 0.8, Color: red}, {Pos: 0, Color: black}, {Pos: 0.4, Color: white},
	}, Opt{
		Interpolation: "Ease",
		OnChange:      func(stops []ColorStop) { got = stops },
	})
	band, pos, sw := checkRampControls(t, editor, red, black, white)

	checkRampInterpolation(t, editor)

	// active selection, position and color
	SetColorRampActive(editor, 1)
	require.InDelta(t, 0, ColorRampActive(editor).Pos, 1e-6)
	require.InDelta(t, 0, pos.Value, 1e-6)
	require.InDelta(t, 0, sw.Color[0], 1e-6)
	SetColorRampActivePos(editor, 0.1)
	require.InDelta(t, 0.1, ColorRampActive(editor).Pos, 1e-6)
	require.InDelta(t, 0.1, pos.Value, 1e-6)
	require.NotEmpty(t, got)
	require.InDelta(t, 0.1, got[0].Pos, 1e-6)
	green := kit.Color{0, 1, 0, 1}
	SetColorRampActiveColor(editor, green)
	require.InDelta(t, 1, ColorRampActive(editor).Color[1], 1e-6)
	require.InDelta(t, 1, sw.Color[1], 1e-6)

	// add halfway to the next stop; remove makes the first stop active
	ColorRampAddStop(editor)
	require.Equal(t, 4, ramp.RampCount(band))
	require.InDelta(t, 0.25, ColorRampStops(editor)[3].Pos, 1e-6)
	require.InDelta(t, 0.25, ColorRampActive(editor).Pos, 1e-6)
	require.Len(t, got, 4)
	ColorRampRemoveStop(editor)
	require.Equal(t, 3, ramp.RampCount(band))
	require.InDelta(t, 0.1, ColorRampActive(editor).Pos, 1e-6)
	require.Len(t, got, 3)

	// Replacing stops notifies the listener.
	SetColorRampStops(editor, []ColorStop{{0, black}, {1, white}})
	requireStops(t, []ColorStop{{0, black}, {1, white}}, ColorRampStops(editor))
	require.InDelta(t, 0.5, ColorRampEvaluate(editor, 0.5)[0], 1e-6)
	require.Len(t, got, 2)
}

func TestColorRampAddStop(t *testing.T) {
	t.Run("ColorRampAddStopAt", func(t *testing.T) {
		n := New(nil, Opt{})
		ColorRampAddStop(n, 0.25)
		stops := ColorRampStops(n)
		require.Len(t, stops, 3)
		found := false

		for _, st := range stops {
			if st.Pos == 0.25 {
				found = true
			}
		}
		require.True(t, found, "upstream's add_stop(pos)")
	})

	t.Run("OnKeepsEditorState", func(t *testing.T) {
		var got []ColorStop
		r := New(nil, Opt{OnChange: func(s []ColorStop) { got = s }})
		kit.On(r, kit.Handlers{Click: func() {}})
		ColorRampAddStop(r)
		require.Len(t, got, 3, "the ramp still reports after On")
	})
}

func TestColorRampInterpolation(t *testing.T) {
	r := New(nil, Opt{Interpolation: "Ease"})
	SetColorRampInterpolation(r, "Ease2")
	require.Equal(t, "Ease", ColorRampInterpolation(r))
}

func checkRampInterpolation(t *testing.T, editor *ColorRamp) {
	t.Helper()
	// alternative interpolation evaluates as the kit's ease curve
	out := ColorRampEvaluate(editor, 0.2)
	require.InDelta(t, 0.5, out[0], 1e-6)
	SetColorRampInterpolation(editor, "Constant")
	require.Equal(t, "Constant", ColorRampInterpolation(editor))
	require.InDelta(t, 0, ColorRampEvaluate(editor, 0.2)[0], 1e-6)
	require.InDelta(t, 1, ColorRampEvaluate(editor, 0.5)[0], 1e-6)
	SetColorRampInterpolation(editor, "Linear")
}

func checkRampControls(t *testing.T, editor *ColorRamp, red, black, white kit.Color) (
	*ramp.Ramp, *number.Number, *swatch.Swatch,
) {
	t.Helper()
	require.Equal(t, "column", editor.Type())
	require.Len(t, editor.Kids, 3)
	band := editor.band
	require.NotNil(t, band)
	require.Equal(t, "ramp", band.Type())
	require.Equal(t, 3, ramp.RampCount(band))
	require.Equal(t, 0, ramp.RampActive(band))
	require.Equal(t, "Ease", ColorRampInterpolation(editor))
	requireStops(t, []ColorStop{{0.8, red}, {0, black}, {0.4, white}}, ColorRampStops(editor))
	requireStops(t, []ColorStop{{0, black}, {0.4, white}, {0.8, red}}, ColorRampSortedStops(editor))

	// the active stop is mirrored into the Pos field and the swatch
	pos := editor.position
	sw := editor.swatch
	require.NotNil(t, pos)
	require.NotNil(t, sw)
	require.InDelta(t, 0.8, pos.Value, 1e-6)
	require.InDelta(t, 1, sw.Color[0], 1e-6)
	require.InDelta(t, 0, sw.Color[1], 1e-6)

	return band, pos, sw
}

func TestColorRampActive(t *testing.T) {
	var got []ColorStop
	editor := New(nil, Opt{OnChange: func(stops []ColorStop) { got = stops }})
	band, pos, sw := editor.band, editor.position, editor.swatch

	// the band's own change reports and re-syncs the controls
	root := column.New(column.Opt{}, editor)
	coretest.Bind(root)
	ramp.RampAddStopAt(band, 0.75)
	require.Equal(t, 3, ramp.RampCount(band))
	require.InDelta(t, 0.75, editor.position.Value, 1e-6)
	require.Len(t, got, 3)
	require.InDelta(t, 0.75, got[1].Pos, 1e-6)

	// the Pos field moves and reports the active stop
	pos.SetValue(0.3)
	require.InDelta(t, 0.3, ColorRampActive(editor).Pos, 1e-6)
	require.InDelta(t, 0.3, got[1].Pos, 1e-6)

	// the swatch recolors and reports the active stop
	sw.SetValueColor([4]float32{0, 1, 0, 1})
	require.InDelta(t, 1, ColorRampActive(editor).Color[1], 1e-6)
	require.InDelta(t, 1, got[1].Color[1], 1e-6)
}
