// SPDX-License-Identifier: GPL-3.0-or-later

package button

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

var testRD = kit.NewRenderer()

// drawRig points the shared test renderer at a fresh raster.
func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)

	return r
}

func TestButtonClick(t *testing.T) {
	b := New("Run", Opt{})
	ctx := kit.NewContext(b)
	defer ctx.Free()

	clicks := 0
	b.OnClick = func() { clicks++ }
	var events int
	ctx.Tap = func(e kit.Event) {
		if e.EventKind() == kit.EventKind(kit.EvClick) {
			events++
		}
	}
	require.Equal(t, 1, b.Press(&kit.InputEvent{}))
	// the release only clicks inside
	b.Release(&kit.InputEvent{Inside: false})
	require.Zero(t, clicks)
	b.Release(&kit.InputEvent{Inside: true})
	require.Equal(t, 1, clicks)
	require.Equal(t, 1, events)

	// Return clicks too
	b.Key(&kit.InputEvent{Keysym: "Return"})
	require.Equal(t, 2, clicks)
}

func TestButtonThemeState(t *testing.T) {
	b := New("Save", Opt{})
	require.Zero(t, kit.StateOf(b)&(kit.STNoEmboss|kit.STActiveDefault))
	b.SetActiveDefault(true)
	require.NotZero(t, kit.StateOf(&b.Base)&kit.STActiveDefault)
	b.SetActiveDefault(false)
	require.Zero(t, kit.StateOf(b)&kit.STActiveDefault)
	icon := New("", Opt{Flat: true, Icon: "FILE"})
	require.NotZero(t, kit.StateOf(icon)&kit.STNoEmboss)
	require.NotZero(t, icon.Icon)
	w, h := kit.Natural(icon, testRD)
	require.Equal(t, testRD.Unit(), w)
	require.Equal(t, w, h)
}

func TestButtonMeasure(t *testing.T) {
	b := New("Hi", Opt{})
	w, h := kit.Natural(b, testRD)
	require.Equal(t, testRD.Unit(), h)
	require.GreaterOrEqual(t, w, 3*testRD.Unit())

	empty := New("", Opt{})
	w, _ = kit.Natural(empty, testRD)
	require.Equal(t, testRD.Unit(), w)
}

func TestButtonImageRefDrawsNoLabel(t *testing.T) {
	// a source that never decodes: the ref exists, the size does not
	paint := func(text string) []uint32 {
		n := New(text, Opt{})
		n.X, n.Y, n.W, n.H = 0, 0, 80, 24
		n.SetImageSource("/nonexistent/button.png", kit.FitContain)
		r := drawRig(80, 24)
		n.Draw(testRD)

		return append([]uint32(nil), r.Pixels()...)
	}
	require.Equal(t, paint(""), paint("Label"), "upstream draws no label when an image ref is set")
}
