// SPDX-License-Identifier: GPL-3.0-or-later

package waveformmonitor_test

import (
	"image"
	"image/color"
	"slices"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/frame"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/waveformmonitor"
	"github.com/stretchr/testify/require"
)

func TestWaveformMonitor_SetImage(t *testing.T) {
	t.Run("uniform frame spans all columns", func(t *testing.T) {
		w := rasm.Init(&waveformmonitor.WaveformMonitor{Input: image.NewUniform(color.White)})
		require.Nil(t, w.Input)

		rd := rasm.NewRenderer()
		r := gpu.NewRaster(257, 63)
		rd.BeginFrame(r, 257, 63)
		rd.ClipReset(257, 63)
		rasm.Arrange(w, 0, 0, 257, 63, rd)
		rasm.DrawTree(w, rd)

		for _, x := range []int{0, 128, 256} {
			require.Greater(t, r.Pixels()[x]>>8&255, r.Pixels()[62*257+x]>>8&255)
		}
	})

	for _, tc := range []struct {
		name   string
		parade bool
		points [][2]int
	}{
		{"luma", false, [][2]int{{64, 202}, {192, 73}}},
		{"parade", true, [][2]int{{64, 0}, {192, 256}, {321, 256}, {449, 0}, {578, 256}, {706, 256}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := rasm.Init(&waveformmonitor.WaveformMonitor{Parade: !tc.parade})

			w.Parade = tc.parade
			w.SetImage(nil)

			rd := rasm.NewRenderer()
			u := rd.Unit()
			width := 257

			if tc.parade {
				width *= 3
			}

			width += 2 * u

			height := 257 + 2*(u/2)
			r := gpu.NewRaster(width, height)
			rd.BeginFrame(r, width, height)
			rd.ClipReset(width, height)
			rasm.Arrange(w, 0, 0, float32(width), float32(height), rd)
			rasm.DrawTree(w, rd)

			grid := slices.Clone(r.Pixels())

			frame := image.NewNRGBA(image.Rect(4, 3, 6, 5))
			frame.SetNRGBA(4, 3, color.NRGBA{255, 0, 0, 255})
			frame.SetNRGBA(5, 4, color.NRGBA{0, 255, 0, 255})
			w.SetImage(frame)
			rasm.DrawTree(w, rd)

			for _, p := range tc.points {
				i := (p[1]+u/2)*width + 2*u + p[0]
				require.NotEqual(t, grid[i], r.Pixels()[i], "%v", p)
			}

			w.SetImage(nil)
			rasm.DrawTree(w, rd)
			require.True(t, slices.Equal(grid, r.Pixels()))
		})
	}
}

func TestWaveformMonitor_DrawTree(t *testing.T) {
	w := rasm.Init(&waveformmonitor.WaveformMonitor{})
	root := rasm.Init(&frame.Frame{Content: []rasm.Widget{w}})
	root.SetChildLayout(w, frame.Item{Manager: frame.GeomPlace, Relwidth: 1, Relheight: 1})

	ctx := coretest.Bind(root)

	defer ctx.Free()

	ctx.SetFontSize(24)
	ctx.SetTextShadow(false)

	r := gpu.NewRaster(256, 192)
	buf := gpu.NewCommandBuffer()
	r.AttachSink(buf)

	_, err := ctx.Render(r, 256, 192, true)
	require.NoError(t, err)

	var labels []string

	for _, cmd := range buf.Commands() {
		if cmd.Kind == gpu.CommandText {
			labels = append(labels, cmd.Text)
		}
	}

	require.Equal(t, []string{"100", "80", "60", "40", "20", "0"}, labels)

	caption, ok := w.Child(0).(*text.Text)
	require.True(t, ok)
	caption.SetFontScale(2)
	buf.Reset()

	_, err = ctx.Render(r, 256, 192, true)
	require.NoError(t, err)

	childCommands := slices.Clone(buf.Commands())

	caption.SetFontScale(0)
	ctx.SetFontSize(48)
	buf.Reset()

	_, err = ctx.Render(r, 256, 192, true)
	require.NoError(t, err)
	require.Equal(t, childCommands, buf.Commands())

	var enlarged []string

	for _, cmd := range buf.Commands() {
		if cmd.Kind == gpu.CommandText {
			enlarged = append(enlarged, cmd.Text)
		}
	}

	require.Greater(t, len(enlarged), 1)
	require.NotEqual(t, labels, enlarged)
}
