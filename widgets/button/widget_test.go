// SPDX-License-Identifier: GPL-3.0-or-later

package button

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/stretchr/testify/require"
)

// shared: frame setup and drawing assertions use the same renderer in serial tests.
var testRD = rasm.NewRenderer()

// drawRig points the shared test renderer at a fresh raster.
func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)

	return r
}

func TestButton_Click(t *testing.T) {
	b := New("Run", Opt{})
	ctx := rasm.NewContext(b)

	defer ctx.Free()

	clicks := 0

	b.OnClick = func() { clicks++ }

	var events int

	ctx.Tap = func(e rasm.Event) {
		if e.EventKind() == rasm.EventKind(rasm.EvClick) {
			events++
		}
	}

	require.Equal(t, 1, b.Press(&rasm.InputEvent{}))
	// the release only clicks inside
	b.Release(&rasm.InputEvent{Inside: false})
	require.Zero(t, clicks)
	b.Release(&rasm.InputEvent{Inside: true})
	require.Equal(t, 1, clicks)
	require.Equal(t, 1, events)

	// Return clicks too
	b.Key(&rasm.InputEvent{Keysym: "Return"})
	require.Equal(t, 2, clicks)
}

func TestButton_SetActiveDefault(t *testing.T) {
	b := New("Save", Opt{})
	require.Zero(t, rasm.StateOf(b)&(rasm.STNoEmboss|rasm.STActiveDefault))
	b.SetActiveDefault(true)
	require.NotZero(t, rasm.StateOf(&b.Base)&rasm.STActiveDefault)
	b.SetActiveDefault(false)
	require.Zero(t, rasm.StateOf(b)&rasm.STActiveDefault)

	icon := New("", Opt{Flat: true, Icon: icons.File})
	require.NotZero(t, rasm.StateOf(icon)&rasm.STNoEmboss)
	require.NotZero(t, icon.Icon)

	w, h := rasm.Natural(icon, testRD)
	require.Equal(t, testRD.Unit(), w)
	require.Equal(t, w, h)
}

func TestButton_Measure(t *testing.T) {
	b := New("Hi", Opt{})
	w, h := rasm.Natural(b, testRD)
	require.Equal(t, testRD.Unit(), h)
	require.GreaterOrEqual(t, w, 3*testRD.Unit())

	empty := New("", Opt{})

	w, _ = rasm.Natural(empty, testRD)
	require.Equal(t, testRD.Unit(), w)
}

func TestButton_Draw(t *testing.T) {
	// a source that never decodes: the ref exists, the size does not
	paint := func(text string) []uint32 {
		n := New(text, Opt{})

		n.X, n.Y, n.W, n.H = 0, 0, 80, 24
		n.SetImageSource("/nonexistent/button.png", rasm.FitContain)

		r := drawRig(80, 24)

		n.Draw(testRD)

		return append([]uint32(nil), r.Pixels()...)
	}
	require.Equal(t, paint(""), paint("Label"), "upstream draws no label when an image ref is set")
}
