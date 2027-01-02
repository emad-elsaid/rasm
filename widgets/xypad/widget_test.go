// SPDX-License-Identifier: GPL-3.0-or-later

package xypad

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/flex"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestXYPad_Layout(t *testing.T) {
	t.Run("value change invalidates natural width", func(t *testing.T) {
		w := rasm.Init(&XYPad{Label: text.Text{String: "Position"}})
		s := coretest.New(w, 400, 300)

		defer s.Close()

		s.Ctx.RD.TextScale = 1.5
		s.Frame()

		before, _ := rasm.Natural(w, s.Ctx.RD)
		w.SetValues(.12345, .67891)

		after, _ := rasm.Natural(w, s.Ctx.RD)
		require.Greater(t, after, before)
	})

	rd := rasm.NewRenderer()
	w := rasm.Init(&XYPad{})
	width, height := w.Layout(rd, rasm.Constraints{})

	rd.TextScale = 4

	largeWidth, largeHeight := w.Layout(rd, rasm.Constraints{})
	require.GreaterOrEqual(t, largeWidth, width)
	require.GreaterOrEqual(t, largeHeight, height)
	require.GreaterOrEqual(t, largeHeight-9*rd.LayoutUnit(), rd.LineHeight())

	w.Label.String, w.Label.FontScale = "Position", 5

	_, scaledHeight := w.Layout(rd, rasm.Constraints{})
	require.Greater(t, scaledHeight, largeHeight)
	require.InDelta(t, 4, rd.TextScale, 0)

	w.Label.String = ""

	_, emptyHeight := w.Layout(rd, rasm.Constraints{})
	require.InDelta(t, largeHeight, emptyHeight, 0)

	w.Label.String, w.Label.FontScale = "Position", 6

	naturalWidth, naturalHeight := w.Layout(rd, rasm.Constraints{})
	lw, _ := w.Label.CaptionSize(rd)
	vw, _ := w.valueCaption.LineSize(rd, w.Display())
	require.GreaterOrEqual(t, naturalWidth, lw+vw+4*float32(rd.Pad()))

	rasm.Arrange(w, 0, 0, naturalWidth, naturalHeight, rd)

	plot := w.plot
	require.Equal(t, plot.Dx(), plot.Dy())
	rasm.Arrange(w, 0, 0, naturalWidth+40, naturalHeight, rd)
	require.Equal(t, plot.Dx()+40, w.plot.Dx())

	w.Label.String = ""

	w.valueCaption.FontScale = 7

	_, valueHeight := w.valueCaption.LineSize(rd, w.Display())

	_, naturalHeight = w.Layout(rd, rasm.Constraints{})

	require.GreaterOrEqual(t, naturalHeight-9*rd.LayoutUnit(), valueHeight)

	rasm.Arrange(w, 0, 0, naturalWidth, naturalHeight, rd)
	require.InDelta(t, valueHeight, float32(w.captionH), .5)
}

func TestXYPad_DrawTree(t *testing.T) {
	w := rasm.Init(&XYPad{})
	ctx := coretest.Bind(w)

	defer ctx.Free()

	rd := ctx.RD
	rasm.Arrange(w, 0, 0, 160, 180, rd)

	withoutLabel := coretest.Frame(rd, 160, 180)
	rasm.DrawTree(w, rd)

	w.Label.String = "A very long label"
	w.Label.Meta.Overhang = 1

	withLabel := coretest.Frame(rd, 160, 180)
	rasm.DrawTree(w, rd)

	split := max(w.X, w.X+w.W-int(text.PlainWidth(rd, w.Display()))-2*rd.Pad())
	require.Greater(t, split, w.X)

	for y := w.Y + w.H - w.captionH; y < w.Y+w.H; y++ {
		start, end := y*160+split, y*160+w.X+w.W
		require.Equal(t, withoutLabel.Pixels()[start:end], withLabel.Pixels()[start:end])
	}
}

func TestXYPad_Drag(t *testing.T) {
	t.Run("drag fits captions without moving the plot", func(t *testing.T) {
		w := rasm.Init(&XYPad{Label: text.Text{String: "Position"}, XValue: .4, YValue: .6})
		root := rasm.Init(&flex.Flex{Content: []rasm.Widget{w}})
		s := coretest.New(root, 800, 400)

		defer s.Close()

		s.Ctx.SetFontSize(24)
		s.Frame()

		before := w.W
		plot := w.plot
		s.Press(plot.Min.X+plot.Dx()*2/5, plot.Max.Y-plot.Dy()*3/5, 0)

		x, y := plot.Min.X+plot.Dx()/3, plot.Min.Y+plot.Dy()/3
		s.Motion(x, y, 0)
		s.Frame()

		required, _ := w.captionSize(s.Ctx.RD)
		require.Greater(t, w.W, before)
		require.GreaterOrEqual(t, float32(w.W), required)
		require.Equal(t, plot, w.plot)

		dragX, dragY := w.Values()

		s.Release(x, y, 0)
		s.Frame()
		require.GreaterOrEqual(t, float32(w.W), required)

		releaseX, releaseY := w.Values()
		require.Equal(t, [2]float64{dragX, dragY}, [2]float64{releaseX, releaseY})
	})
	t.Run("Detach ends drag", func(t *testing.T) {
		w := rasm.Init(&XYPad{XValue: .2, YValue: .7})
		s := coretest.New(w, 300, 160)
		s.Frame()
		s.Press(135, 10, 0)
		s.Close()
		require.False(t, w.dragging)
	})

	t.Run("Cancel preserves redo", func(t *testing.T) {
		w := rasm.Init(&XYPad{XValue: .2, YValue: .7})
		s := coretest.New(w, 300, 160)

		defer s.Close()

		s.Frame()

		s.Ctx.History.Limit = 1
		s.Click(135, 10, 0)
		require.True(t, s.Ctx.History.Undo())
		s.Press(170, 10, 0)
		s.Motion(200, 10, 0)
		s.Cancel(0)
		require.True(t, s.Ctx.History.Redo())
	})

	t.Run("Undo both axes after switching", func(t *testing.T) {
		w := rasm.Init(&XYPad{XValue: .2, YValue: .7})
		s := coretest.New(w, 300, 160)

		defer s.Close()

		s.Frame()
		s.Press(135, 10, 0)
		s.Motion(160, 10, 0)
		s.Release(160, 10, 0)

		x, y := w.Values()

		s.Key("", "space", 0)
		require.True(t, s.Ctx.History.Undo())

		a, b := w.Values()
		require.Equal(t, []float64{.2, .7}, []float64{a, b})
		require.True(t, s.Ctx.History.Redo())

		a, b = w.Values()
		require.Equal(t, []float64{x, y}, []float64{a, b})
	})

	t.Run("release completes the drag", func(t *testing.T) {
		var changes [][2]float64

		w := rasm.Init(&XYPad{
			Horizontal: Axis{Step: .5},
			Vertical:   Axis{Step: .5},
			OnChange:   func(x, y float64) { changes = append(changes, [2]float64{x, y}) },
		})
		s := coretest.New(w, 200, 220)

		defer s.Close()

		s.Frame()
		s.Press(100, 100, 0)
		s.Motion(-20, -30, 0)
		s.Release(230, 240, 0)
		require.Equal(t, [][2]float64{{.5, .5}, {0, 1}, {1, 0}}, changes)
		s.Press(100, 100, 0)
		s.Release(-20, -30, 0)
		require.Equal(t, [2]float64{0, 1}, changes[len(changes)-1])
	})
	t.Run("caption is outside the plot", func(t *testing.T) {
		w := rasm.Init(&XYPad{Label: text.Text{String: "Position"}, XValue: .5, YValue: .5})
		s := coretest.New(w, 200, 280)

		defer s.Close()

		s.Frame()
		s.Click(20, w.Y+w.H-2, 0)

		x, y := w.Values()
		require.InDelta(t, .5, x, 0)
		require.InDelta(t, .5, y, 0)
	})
	t.Run("signed axes snap independently and cancel atomically", func(t *testing.T) {
		var changes [][2]float64

		w := rasm.Init(&XYPad{
			Label:      text.Text{String: "Offset"},
			Horizontal: Axis{Min: -2, Max: 2, Step: 1},
			Vertical:   Axis{Max: 10, Step: 2},
			OnChange:   func(x, y float64) { changes = append(changes, [2]float64{x, y}) },
		})
		s := coretest.New(w, 200, 220)

		defer s.Close()

		s.Frame()
		s.Press(149, 46, 0)
		s.Motion(-20, -30, 0)
		s.Cancel(0)
		require.Equal(t, [][2]float64{{1, 8}, {-2, 10}, {0, 0}}, changes)
	})
	t.Run("keyboard selects accessible axis", func(t *testing.T) {
		w := rasm.Init(&XYPad{Vertical: Axis{Max: 10, Step: 2}})
		s := coretest.New(w, 200, 280)

		defer s.Close()

		s.Frame()

		r := w.plot

		s.Click(r.Min.X, r.Max.Y-1, 0)
		s.Key("", "Up", 0)
		require.InDelta(t, 2., w.ScalarValue(), 0)

		_, hi, step, _, _ := w.Bounds()
		require.InDelta(t, 10., hi, 0)
		require.InDelta(t, 2., step, 0)
		s.Key("", "Right", 0)
		require.InDelta(t, .01, w.ScalarValue(), 0)
	})
}
