//go:build integration && !ios

// SPDX-License-Identifier: GPL-3.0-or-later

package metal

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func scene(s gpu.Sink, w, h int, tex *gpu.Texture) {
	s.BeginFrame(w, h)
	s.ClearRect(0, 0, w, h, [4]float32{0, 0, 1, 1})
	s.ClearRect(3, 5, 24, 19, [4]float32{1, 0, 0, 1})

	green := [4]float32{0, 1, 0, 0.5}
	s.Triangles([][2]float32{{5, 7}, {23, 7}, {5, 21}}, [][4]float32{green, green, green})

	img := &gpu.Pixmap{
		W:   2,
		H:   2,
		Key: gpu.NewPixmapKey(),
		PX:  []uint32{0xffffffff, 0xff00ff00, 0xffff0000, 0xff000000},
	}
	s.Image(30, 4, 16, 16, img, nil, 1, gpu.ImageNearest)
	s.Mesh([]gpu.MeshVertex{
		{X: 49, Y: 5, Col: 0xffffffff}, {X: 62, Y: 5, Col: 0xffffffff}, {X: 49, Y: 22, Col: 0xffffffff},
	}, []uint32{0, 1, 2}, tex, gpu.MeshNearest, 0, 0)
	s.Font("", 0)
	s.Text(4, 42, "Ag", 14, [4]float32{1, 1, 1, 1})
	s.Font("", int(gpu.TextSnap|gpu.TextLCD))
	s.Text(32, 42, "li", 14, [4]float32{1, 0.5, 0.25, 0.8})

	_ = s.EndFrame()
}

func partialClear(s gpu.Sink, w, h int) {
	s.BeginFrame(w, h)
	s.Scissor(1, 1, 2, 2)
	s.ClearRect(0, 0, w, h, [4]float32{0, 1, 0, 1})

	_ = s.EndFrame()
}

func TestBackend_ReadFrame(t *testing.T) {
	back, err := New()
	require.NoError(t, err)

	defer back.Close()

	t.Run("transparent outside first damage", func(t *testing.T) {
		for _, width := range []int{64, 96} {
			partialClear(back.Sink(), width, 32)

			pixels, readErr := back.ReadFrame()
			require.NoError(t, readErr)
			require.Zero(t, pixels[0])
			require.Equal(t, uint32(0xff00ff00), pixels[width+1])
			require.Zero(t, pixels[len(pixels)-1])
		}
	})

	tex := gpu.NewTexture(1, 1, []byte{255, 255, 0, 255}, 4)
	require.NotNil(t, tex)

	defer tex.Free()

	for _, w := range []int{65, 93} {
		const h = 52

		ref := gpu.NewRaster(w, h)
		scene(gpu.NewSoftwareBackend(ref).Sink(), w, h, tex)
		scene(back.Sink(), w, h, tex)

		got, err := back.ReadFrame()

		require.NoError(t, err)
		require.Len(t, got, w*h)
		require.Equal(t, uint32(0xff0000ff), got[0])
		require.Equal(t, uint32(0xffff0000), got[5*w+3])
		require.Equal(t, uint32(0xffffff00), got[9*w+52])

		ink := 0

		for i, pixel := range ref.Pixels() {
			x, y := i%w, i/w
			inside := x >= 5 && x <= 23 && y >= 7 && y <= 21

			if inside && (x != 9 || y != 10) {
				continue
			}

			if y < 26 && x >= 49 && x < 63 {
				continue
			}

			if y >= 26 && got[i]&0xffffff != 0xff {
				ink++
			}

			for shift := 0; shift < 24; shift += 8 {
				require.InDelta(t, (pixel>>shift)&255, (got[i]>>shift)&255, 3, "pixel %d,%d", x, y)
			}
		}

		require.Greater(t, ink, 15)
		partialClear(back.Sink(), w, h)

		updated, err := back.ReadFrame()
		require.NoError(t, err)
		require.Equal(t, uint32(0xff00ff00), updated[w+1])
		require.Equal(t, got[0], updated[0])
		require.Equal(t, got[5*w:], updated[5*w:])
	}
}
