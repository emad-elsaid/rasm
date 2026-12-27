//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Headless parity against the software raster; skips with the loader
// diagnostic when no Vulkan device is present. The size test pins the
// struct ABI that the purego calls depend on.

package vulkan

import (
	"runtime"
	"testing"
	"weak"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

func TestBackend_CompactTextures(t *testing.T) {
	b := &Backend{
		textures:   []*texture{nil, {}},
		atlasPages: []vkAtlasPage{{slot: -1}, {slot: 1}},
	}
	b.compactTextures()
	require.Equal(t, -1, b.atlasPages[0].slot, "a page without a texture keeps -1")
	require.Equal(t, 0, b.atlasPages[1].slot, "a live page follows its texture remap")
}

func TestBackend_DrawMesh(t *testing.T) {
	v := []gpu.MeshVertex{{Col: 0xffffffff}, {X: 8, Col: 0xffffffff}, {Y: 8, Col: 0xffffffff}}
	idx := []uint32{0, 1, 2}

	t.Run("DrawTimeGeneration", func(t *testing.T) {
		b := headlessBackend(t, Config{MaxTextures: 1})
		defer b.Close()

		id := gpu.NewTexture(1, 1, []byte{255, 0, 0, 255}, 0)

		defer id.Free()

		s := b.Sink()
		s.BeginFrame(16, 8)
		s.Mesh(v, idx, id, 0, 0, 0)
		require.True(t, id.Update(0, 0, 1, 1, []byte{0, 0, 255, 255}, 0))
		s.Mesh(v, idx, id, 0, 8, 0)
		require.NoError(t, s.EndFrame())

		px := make([]uint32, 16*8)

		require.NoError(t, b.ReadFrame(px))
		require.Equal(t, uint32(0xff0000), px[17]&0xffffff)
		require.Equal(t, uint32(0x0000ff), px[25]&0xffffff)
	})
	t.Run("BeyondDevice", func(t *testing.T) {
		b := headlessBackend(t, Config{})
		defer b.Close()

		id := gpu.NewTexture(b.maxTexDim+1, 1, nil, 0)
		require.NotNil(t, id)

		defer id.Free()

		b.Sink().BeginFrame(8, 8)
		b.Sink().Mesh(v, idx, id, 0, 0, 0)
		require.Error(t, b.Sink().EndFrame())
		require.ErrorContains(t, b.Err(), "mesh texture")
		require.Empty(t, b.batch.Draws())
	})
}

func TestBackend_ImageSlot(t *testing.T) {
	back, err := New()
	if err != nil {
		t.Skipf("no headless Vulkan device: %v", err)
	}
	defer back.Close()

	img := &gpu.Pixmap{W: back.maxTexDim + 1, H: 1, Key: gpu.NewPixmapKey()}
	require.Equal(t, -1, back.imageSlot(img, 0))
	require.NoError(t, back.err)

	t.Run("VolatileStorage", func(t *testing.T) {
		s := back.Sink()
		s.BeginFrame(32, 16)

		img := &gpu.Pixmap{W: 16, H: 16, PX: make([]uint32, 256)}
		words := weak.Make(&img.PX[0])
		s.Image(0, 0, 16, 16, img, nil, 1, 0)

		*img = gpu.Pixmap{W: 16, H: 16, Format: gpu.PixmapNV12BT709, NV12: make([]byte, 384)}

		video := weak.Make(&img.NV12[0])
		s.Image(16, 0, 16, 16, img, nil, 1, 0)

		img.NV12 = nil

		runtime.GC()
		require.NotNil(t, words.Value())
		require.NotNil(t, video.Value())
		require.NoError(t, s.EndFrame())
		require.Empty(t, back.volatilePixels)
	})

	t.Run("ReleaseOnError", func(t *testing.T) {
		s := back.Sink()
		img := &gpu.Pixmap{W: 1, H: 1, PX: []uint32{0xffffffff}}

		s.BeginFrame(1, 1)
		s.Image(0, 0, 1, 1, img, nil, 1, 0)
		require.NoError(t, s.EndFrame())

		s.BeginFrame(1, 1)
		s.Image(0, 0, 1, 1, img, nil, 1, 0)

		held := back.volatilePixels
		require.Len(t, held, 1)
		require.Same(t, &img.PX[0], held[0])

		back.err = ErrNoPresent
		require.ErrorIs(t, s.EndFrame(), ErrNoPresent)
		require.Nil(t, held[0])
		require.Empty(t, back.volatilePixels)
	})
}
