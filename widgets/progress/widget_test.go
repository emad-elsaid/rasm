// SPDX-License-Identifier: GPL-3.0-or-later

package progress

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/canvas"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/scrollbar"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/stretchr/testify/require"
)

func pixelAtRow10(r *gpu.Raster, x int) uint32 {
	return r.Pixels()[10*r.Width()+x]
}

func TestProgress_Draw(t *testing.T) {
	rd := rasm.NewRenderer()
	r := coretest.Frame(rd, 120, 20)
	p := New(0.5, Opt{})

	p.X, p.Y, p.W, p.H = 0, 0, 100, 20
	p.Draw(rd)

	fill := colors.RGBA(rd.ThemeSnapshot().Progress.Item)
	px := pixelAtRow10(r, 10)
	require.InDelta(t, fill[2], float64(px&0xFF)/255, 0.02, "the left half is the bar color")

	track := colors.RGBA(rd.ThemeSnapshot().Progress.Inner)

	px = pixelAtRow10(r, 90)

	require.InDelta(t, track[2], float64(px&0xFF)/255, 0.02, "the right half is the track")
}

func TestNew(t *testing.T) {
	pr := New(0.6, Opt{Text: "60%"})
	require.Equal(t, "progress", pr.Type())
	require.InDelta(t, 0.6, pr.Factor, 1e-9)
	require.Equal(t, "60%", pr.Text)

	sep := separator.New(separator.Opt{Factor: new(2.0), Line: true})
	require.Equal(t, "separator", sep.Type())
	require.InDelta(t, 2, sep.Factor, 1e-9)
	require.True(t, sep.Line)

	sp := separator.New(separator.Opt{Factor: new(1.0), Opt: rasm.Opt{}})
	require.InDelta(t, 1, sp.Factor, 1e-9)
	require.InDelta(t, 1, sp.Weight, 1e-6)

	tall := column.New(column.Opt{}, label.New("row", label.Opt{}))
	sc := scroll.New(tall, scroll.Opt{Rows: new(4.0)})
	require.Equal(t, "scroll", sc.Type())
	require.InDelta(t, 4, sc.HeightUnits, 0)
	require.Same(t, tall, sc.Child(0))

	sc2 := scroll.New(nil, scroll.Opt{Height: 90})
	_, height := rasm.Natural(sc2, rasm.NewRenderer())
	require.InDelta(t, 90, height, 0)

	sbar := scrollbar.New(scrollbar.Opt{Fixed: true, First: 0.25, Last: 0.5})
	require.Equal(t, "scrollbar", sbar.Type())
	require.InDelta(t, 0.25, sbar.Value, 1e-9)
	require.InDelta(t, 0.5, sbar.Factor, 1e-9)
	require.Zero(t, sbar.Weight)

	hbar := scrollbar.New(scrollbar.Opt{Horizontal: true})
	require.False(t, hbar.Vertical)

	cv := canvas.New(canvas.Opt{})
	require.Equal(t, "canvas", cv.Type())
}
