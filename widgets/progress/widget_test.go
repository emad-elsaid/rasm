// SPDX-License-Identifier: GPL-3.0-or-later

package progress

import (
	"image"
	"image/color"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/colors"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/emad-elsaid/rasm/widgets/canvas"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/scroll"
	"github.com/emad-elsaid/rasm/widgets/scrollbar"
	"github.com/emad-elsaid/rasm/widgets/separator"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestProgress_SetFactor(t *testing.T) {
	p := rasm.Init(&Progress{})
	p.SetFactor(0.25)
	require.InDelta(t, 0.25, p.Factor, 0)
}

func TestProgress_Layout(t *testing.T) {
	t.Run("empty and hidden captions", func(t *testing.T) {
		rd := rasm.NewRenderer()
		w := rasm.Init(&Progress{})
		width, height := rasm.Natural(w, rd)

		rd.TextScale = 2

		cw, ch := rasm.Natural(w, rd)
		require.InDelta(t, width, cw, 0)
		require.InDelta(t, height, ch, 0)
		w.SetText("Loading")

		_, ch = rasm.Natural(w, rd)
		require.Greater(t, ch, height)
		w.Text.SetVisible(false)

		_, ch = rasm.Natural(w, rd)
		require.InDelta(t, height, ch, 0)
	})

	w := rasm.Init(&Progress{String: "60%"})
	w.Text.SetFontScale(4)

	rd := rasm.NewRenderer()
	width, height := rasm.Natural(w, rd)
	rasm.Arrange(w, 0, 0, width, height, rd)

	rd.TextScale = 4
	require.InDelta(t, 6*rd.LayoutUnit(), width, 0)
	require.InDelta(t, max(rd.LayoutUnit(), rd.LineHeight()), w.Text.LayoutRect.H(), 0)
	require.InDelta(t, rd.LayoutPad(), w.Text.LayoutRect.Xmin, 0)

	w.SetText("Downloading files")
	w.Text.SetFontScale(0)

	rd.TextScale = 2
	width, _ = rasm.Natural(w, rd)

	measured, _ := w.CaptionSize(rd)
	require.GreaterOrEqual(t, width, measured+2*rd.LayoutPad())
}

func TestProgress_Draw(t *testing.T) {
	rd := rasm.NewRenderer()
	r := coretest.Frame(rd, 120, 20)
	p := rasm.Init(&Progress{Factor: 0.5})

	p.X, p.Y, p.W, p.H = 0, 0, 100, 20
	p.Draw(rd)

	fill := colors.RGBA(rd.ThemeSnapshot().Progress.Item)
	px := pixelAtRow10(r, 10)
	require.InDelta(t, fill[2], float64(px&0xFF)/255, 0.02, "the left half is the bar color")

	track := colors.RGBA(rd.ThemeSnapshot().Progress.Inner)

	px = pixelAtRow10(r, 90)

	require.InDelta(t, track[2], float64(px&0xFF)/255, 0.02, "the right half is the track")
}

func TestProgress_Init(t *testing.T) {
	pr := rasm.Init(&Progress{Factor: 0.6, String: "60%"})
	require.Equal(t, "progress", pr.Type())
	require.InDelta(t, 0.6, pr.Factor, 1e-9)
	require.Equal(t, "60%", pr.TextValue())

	sep := rasm.Init(&separator.Separator{Factor: 2.0, Line: true})
	require.Equal(t, "separator", sep.Type())
	require.InDelta(t, 2, sep.Factor, 1e-9)
	require.True(t, sep.Line)

	sp := rasm.Init(&separator.Separator{Factor: 1.0})
	require.InDelta(t, 1, sp.Factor, 1e-9)

	tall := rasm.Init(&column.Column{Content: []rasm.Widget{rasm.Init(&text.Text{String: "row"})}})
	sc := rasm.Init(&scroll.Scroll{Content: tall, HeightUnits: 4.0})
	require.Equal(t, "scroll", sc.Type())
	require.InDelta(t, 4, sc.HeightUnits, 0)
	require.Same(t, tall, sc.Child(0))

	sc2 := rasm.Init(&scroll.Scroll{Height: 90})
	_, height := rasm.Natural(sc2, rasm.NewRenderer())
	require.InDelta(t, 90, height, 0)

	sbar := rasm.Init(&scrollbar.Scrollbar{Value: 0.25, Factor: 0.5})
	require.Equal(t, "scrollbar", sbar.Type())
	require.InDelta(t, 0.25, sbar.Value, 1e-9)
	require.InDelta(t, 0.5, sbar.Factor, 1e-9)

	hbar := rasm.Init(&scrollbar.Scrollbar{Horizontal: true})
	require.True(t, hbar.Horizontal)

	cv := rasm.Init(&canvas.Canvas{})
	require.Equal(t, "canvas", cv.Type())
}

func TestDrawBar(t *testing.T) {
	r := gpu.NewRaster(60, 20)
	w := theme.WCol{
		Inner: color.NRGBA{10, 20, 30, 255}, Item: color.NRGBA{200, 100, 50, 255},
		Outline: color.NRGBA{1, 2, 3, 255},
	}
	rd := rasm.NewRenderer()
	rd.BeginFrame(r, r.Width(), r.Height())
	DrawBar(rd, &w, image.Rect(0, 0, 60, 20), rasm.CnrAll, 0.5)
	// the bar covers the left half in the item color
	require.Equal(t, uint32(0x00C86432), coretest.Pixel(r, 10, 10))
	// the rest stays the inner color
	require.Equal(t, uint32(0x000A141E), coretest.Pixel(r, 50, 10))
}

func pixelAtRow10(r *gpu.Raster, x int) uint32 {
	return r.Pixels()[10*r.Width()+x]
}
