// SPDX-License-Identifier: GPL-3.0-or-later

package vectorscope_test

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
	"github.com/emad-elsaid/rasm/widgets/vectorscope"
	"github.com/stretchr/testify/require"
)

func TestVectorscope_SetImage(t *testing.T) {
	w := rasm.Init(&vectorscope.Vectorscope{})
	root := rasm.Init(&frame.Frame{Content: []rasm.Widget{w}})
	root.SetChildLayout(w, frame.Item{Manager: frame.GeomPlace, Relwidth: 1, Relheight: 1})

	ctx := coretest.Bind(root)

	defer ctx.Free()

	r := gpu.NewRaster(257, 257)
	_, drawErr := ctx.Render(r, 257, 257, true)
	require.NoError(t, drawErr)

	grid := slices.Clone(r.Pixels())
	require.NotEqual(t, grid[0], grid[128*257+128])

	for _, tc := range []struct {
		name string
		c    color.RGBA
		x, y int
	}{
		{"neutral", color.RGBA{85, 85, 85, 255}, 128, 128},
		{"red", color.RGBA{255, 0, 0, 255}, 105, 26},
		{"blue", color.RGBA{0, 0, 128, 128}, 230, 137},
	} {
		t.Run(tc.name, func(t *testing.T) {
			frame := image.NewRGBA(image.Rect(9, 5, 11, 6))
			frame.SetRGBA(9, 5, tc.c)
			w.SetImage(frame)
			clear(frame.Pix)

			_, drawErr := ctx.Render(r, 257, 257, true)
			require.NoError(t, drawErr)

			i := tc.y*257 + tc.x
			require.NotEqual(t, grid[i], r.Pixels()[i])

			w.SetImage(frame)

			_, drawErr = ctx.Render(r, 257, 257, true)
			require.NoError(t, drawErr)
			require.True(t, slices.Equal(grid, r.Pixels()))
		})
	}
}

func TestVectorscope_DrawTree(t *testing.T) {
	w := rasm.Init(&vectorscope.Vectorscope{})
	root := rasm.Init(&frame.Frame{Content: []rasm.Widget{w}})
	root.SetChildLayout(w, frame.Item{Manager: frame.GeomPlace, Relwidth: 1, Relheight: 1})

	ctx := coretest.Bind(root)

	defer ctx.Free()

	ctx.SetFontSize(24)
	ctx.SetTextShadow(false)

	r := gpu.NewRaster(320, 320)
	buf := gpu.NewCommandBuffer()
	r.AttachSink(buf)

	_, err := ctx.Render(r, 320, 320, true)
	require.NoError(t, err)

	var labels []string

	for _, cmd := range buf.Commands() {
		if cmd.Kind == gpu.CommandText {
			labels = append(labels, cmd.Text)
		}
	}

	require.Equal(t, []string{"R", "Yl", "G", "Cy", "B", "Mg"}, labels)

	caption, ok := w.Child(0).(*text.Text)
	require.True(t, ok)
	caption.SetFontScale(3)
	buf.Reset()

	_, err = ctx.Render(r, 320, 320, true)
	require.NoError(t, err)

	for _, cmd := range buf.Commands() {
		require.NotEqual(t, gpu.CommandText, cmd.Kind)
	}
}
