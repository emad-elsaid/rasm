//go:build live

// SPDX-License-Identifier: GPL-3.0-or-later

package d3d11

import (
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func scene(s gpu.Sink, w, h int, id *gpu.Texture) {
	s.BeginFrame(w, h)
	s.ClearRect(0, 0, w, h, [4]float32{0, 0, 1, 1})
	s.ClearRect(3, 3, 20, 20, [4]float32{1, 0, 0, 1})
	s.ClearRect(3, 3, 1, 1, [4]float32{1, 0, 0, 0.5})

	c := [4]float32{0, 1, 0, 0.5}
	s.Triangles([][2]float32{{5, 5}, {21, 5}, {5, 21}}, [][4]float32{c, c, c})

	img := &gpu.Pixmap{W: 2, H: 1, Key: gpu.NewPixmapKey(), PX: []uint32{0xff00ff00, 0xffff0000}}
	s.Image(24, 4, 16, 16, img, nil, 1, gpu.ImageNearest)
	s.Mesh([]gpu.MeshVertex{
		{X: 44, Y: 5, Col: 0xffffffff}, {X: 60, Y: 5, Col: 0xffffffff}, {X: 44, Y: 21, Col: 0xffffffff},
	}, []uint32{0, 1, 2}, id, gpu.MeshNearest, 0, 0)
	s.Font("", 0)
	s.Text(3, 42, "Ag", 14, [4]float32{1, 1, 1, 1})
	s.Font("", int(gpu.TextSnap|gpu.TextLCD))
	s.Text(32, 42, "li", 14, [4]float32{1, 0.5, 0.25, 0.8})

	_ = s.EndFrame()
}

func TestBackend_ReadFrame(t *testing.T) {
	b, err := New(0)
	require.NoError(t, err)

	defer b.Close()

	id := gpu.NewTexture(1, 1, []byte{255, 255, 0, 255}, 4)
	require.NotNil(t, id)

	defer id.Free()

	s := b.Sink()

	for _, w := range []int{65, 93} {
		const h = 52

		s.BeginFrame(w, h)
		s.ClearRect(1, 1, 1, 1, [4]float32{1, 1, 1, 1})
		require.NoError(t, s.EndFrame())

		blank, err := b.ReadFrame()
		require.NoError(t, err)
		require.Zero(t, blank[0])
		require.Equal(t, uint32(0xffffffff), blank[w+1])
		scene(s, w, h, id)

		got, err := b.ReadFrame()
		require.NoError(t, err)
		require.Equal(t, uint32(0xff0000ff), got[0])
		require.Equal(t, uint32(0x80800000), got[3*w+3])
		require.Equal(t, uint32(0xff00ff00), got[6*w+25])
		require.Equal(t, uint32(0xffff0000), got[6*w+38])
		require.Equal(t, uint32(0xffffff00), got[6*w+45])

		ref := gpu.NewRaster(w, h)
		scene(gpu.NewSoftwareBackend(ref).Sink(), w, h, id)
		compareInk(t, got, ref.Pixels(), w)
		s.BeginFrame(w, h)
		s.Scissor(1, 1, 2, 2)
		s.ClearRect(0, 0, w, h, [4]float32{0, 1, 0, 1})
		require.NoError(t, s.EndFrame())

		updated, err := b.ReadFrame()

		require.NoError(t, err)
		require.Equal(t, uint32(0xff00ff00), updated[w+1])
		require.Equal(t, got[0], updated[0])
		require.Equal(t, got[3*w:], updated[3*w:])
	}
}

func compareInk(t *testing.T, got, want []uint32, w int) {
	t.Helper()

	var ink int

	for i, pixel := range want {
		if i < 24*w && i != 7*w+7 {
			continue
		}

		if got[i]&0xffffff != 0xff {
			ink++
		}

		for shift := 0; shift < 24; shift += 8 {
			require.InDelta(t, (pixel>>shift)&255, (got[i]>>shift)&255, 3, "pixel %d,%d", i%w, i/w)
		}
	}

	require.Greater(t, ink, 15)
}
