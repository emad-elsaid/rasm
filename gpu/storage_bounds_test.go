// Regression tests for registry capacity, index and storage bounds.
// SPDX-License-Identifier: GPL-3.0-or-later
package gpu

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTextureRegistryStopsAtRepresentableSlots(t *testing.T) {
	resetRegistry()
	defer resetRegistry()
	var last int
	for i := 0; i < texMaxSlots; i++ {
		last = TextureCreate(1, 1, nil, 0)
		require.NotZero(t, last, "slot %d", i)
	}
	_, _, ok := TextureSize(last)
	require.True(t, ok, "the final slot's id must resolve")
	require.Zero(t, TextureCreate(1, 1, nil, 0), "a full registry refuses before allocating")
	TextureFree(last)
	require.NotZero(t, TextureCreate(1, 1, nil, 0), "a freed slot is reusable")
}

func TestTextureUpdateSurvivesHugeGeometry(t *testing.T) {
	resetRegistry()
	defer resetRegistry()
	id := TextureCreate(2, 2, nil, 0)
	px := make([]byte, 16)
	require.NotPanics(t, func() {
		require.True(t, TextureUpdate(id, math.MaxInt, 0, 1, 1, px, 0))
		require.True(t, TextureUpdate(id, 0, 0, math.MaxInt, math.MaxInt, px, 0))
		require.True(t, TextureUpdate(id, math.MinInt, math.MinInt, math.MaxInt, math.MaxInt, px, 4))
	})
	_, _, _, gen, _ := TextureData(id)
	require.Equal(t, uint32(1), gen, "a rejected copy does not advance the generation")
	require.True(t, TextureUpdate(id, 1, 1, 1, 1, px, 0))
	_, _, _, gen, _ = TextureData(id)
	require.Equal(t, uint32(2), gen)
}

func TestMesh32RejectsHugeIndices(t *testing.T) {
	r := NewRaster(8, 8)
	vtx := []MeshVertex{{X: 0, Y: 0, Col: 0xFFFFFFFF}, {X: 4, Y: 0, Col: 0xFFFFFFFF}, {X: 0, Y: 4, Col: 0xFFFFFFFF}}
	clip := [4]float32{0, 0, 8, 8}
	require.NotPanics(t, func() {
		r.Mesh32(vtx, []uint32{0, 1, 0xFFFFFFFF, 0x80000000, 1, 2}, 0, 0, &clip, 0, 0)
	})
	require.Equal(t, 0, clampIndex(0))
	require.Equal(t, maxInt, clampIndex(math.MaxUint64))
}

func TestDrawImageIgnoresShortStorage(t *testing.T) {
	r := NewRaster(4, 4)
	for _, p := range []*Pixmap{
		{W: 2, H: 2, Format: PixmapARGB, PX: []uint32{0xFFFFFFFF}},
		{W: 2, H: 2, Format: PixmapNV12BT709, NV12: []byte{1, 2, 3}},
		{W: 3, H: 2, Format: PixmapNV12BT709, NV12: make([]byte, 64)},
		{W: math.MaxInt, H: 2, Format: PixmapARGB, PX: []uint32{1}},
	} {
		require.False(t, pixmapStorageOK(p))
		require.NotPanics(t, func() { r.DrawImage(0, 0, 2, 2, p, nil, 1, 0) })
		r.AttachSink(&FuncSink{TrianglesFunc: func([][2]float32, [][4]float32) {}})
		require.NotPanics(t, func() { r.DrawImage(0, 0, 2, 2, p, nil, 1, 0) })
		r.DetachSink()
	}
	require.True(t, pixmapStorageOK(&Pixmap{W: 2, H: 2, Format: PixmapARGB, PX: make([]uint32, 4)}))
	require.True(t, pixmapStorageOK(&Pixmap{W: 2, H: 2, Format: PixmapNV12BT709, NV12: make([]byte, 6)}))
}
