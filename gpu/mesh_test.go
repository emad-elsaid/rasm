// Tests for the texture registry and mesh port, against the C formulas.
// SPDX-License-Identifier: GPL-3.0-or-later
package gpu

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func resetRegistry() {
	texSlots, texSerial, texFreeGen = nil, nil, 0
}

func TestTextureLifecycle(t *testing.T) {
	resetRegistry()
	defer resetRegistry()
	white := make([]byte, 4*4*4)
	for i := 0; i < len(white); i += 4 {
		white[i], white[i+3] = 255, 255
	}
	id := TextureCreate(4, 4, white, 0)
	require.NotZero(t, id)
	w, h, ok := TextureSize(id)
	require.True(t, ok)
	require.Equal(t, 4, w)
	require.Equal(t, 4, h)

	TextureFree(id)
	_, _, ok = TextureSize(id)
	require.False(t, ok)

	// the slot is reused with a fresh serial: a different id
	next := TextureCreate(4, 4, white, 0)
	require.Equal(t, next&0xFFFF, id&0xFFFF)
	require.NotEqual(t, next, id)
	TextureFree(next)
}

func TestTextureUpdateClips(t *testing.T) {
	resetRegistry()
	defer resetRegistry()
	id := TextureCreate(4, 4, nil, 0) // transparent
	tex := texGet(id)
	require.NotNil(t, tex)

	// a 2x2 block at (-1,-1): only (0,0) of the texture is written
	quad := []byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	require.True(t, TextureUpdate(id, -1, -1, 2, 2, quad, 8))
	require.Equal(t, []byte{13, 14, 15, 16}, tex.rgba[0:4]) // source moved by both x and y
	require.Equal(t, make([]byte, 4), tex.rgba[4:8])

	// fully outside: a no-op that still succeeds
	require.True(t, TextureUpdate(id, 10, 10, 2, 2, quad, 8))
	require.False(t, TextureUpdate(id+1, 0, 0, 1, 1, quad, 8)) // bad id
	TextureFree(id)
}

func TestTextureExtremeGeometryNoPanic(t *testing.T) {
	resetRegistry()
	defer resetRegistry()
	// the old product overflowed int; the source is too short, not a panic
	require.NotPanics(t, func() {
		TextureCreate(2, 2, make([]byte, 4), math.MaxInt)
	})
	id := TextureCreate(2, 2, nil, 0)
	require.NotPanics(t, func() {
		TextureUpdate(id, 0, 0, 1, 2, make([]byte, 8), math.MaxInt)
	})
	// one visible column of a huge block: the source is too short
	require.True(t, TextureUpdate(id, -1000, -1000, 1001, 1001, make([]byte, 4), 4))
	// a single row does not read pitch at all
	one := TextureCreate(1, 1, []byte{1, 2, 3, 4}, 100)
	require.Equal(t, []byte{1, 2, 3, 4}, texGet(one).rgba)
	TextureFree(one)
	TextureFree(id)
}

func TestTextureUpdateLogsGen(t *testing.T) {
	resetRegistry()
	defer resetRegistry()
	id := TextureCreate(2, 2, nil, 0)
	tex := texGet(id)
	gen := tex.gen
	require.True(t, TextureUpdate(id, 0, 0, 1, 1, []byte{9, 9, 9, 9}, 4))
	require.Equal(t, gen+1, tex.gen)
	require.Equal(t, [4]int{0, 0, 1, 1}, tex.log[(tex.nlog-1)%texLog].rect)
	TextureFree(id)
}

func TestTexSample(t *testing.T) {
	resetRegistry()
	defer resetRegistry()
	// R, G, B, W
	rgba := []byte{
		255, 0, 0, 255, 0, 255, 0, 255,
		0, 0, 255, 255, 255, 255, 255, 255,
	}
	id := TextureCreate(2, 2, rgba, 0)
	tex := texGet(id)

	var out [4]float32
	texSample(tex, 0.5, 0.5, false, &out) // the exact middle averages all four
	require.InDeltaSlice(t, []float32{0.5, 0.5, 0.5, 1}, out[:], 1e-6)
	texSample(tex, 0.5, 0.5, true, &out) // nearest at the middle: texel (1,1)
	require.Equal(t, [4]float32{1, 1, 1, 1}, out)
	texSample(tex, 0.1, 0.1, true, &out) // texel (0,0): red
	require.Equal(t, [4]float32{1, 0, 0, 1}, out)
	TextureFree(id)
}

func meshQuad(v0, v1, v2, v3 MeshVertex) []MeshVertex {
	return []MeshVertex{v0, v1, v2, v3}
}

func TestMeshFlatQuad(t *testing.T) {
	r := NewRaster(20, 20)
	white := uint32(0xFFFFFFFF)
	v := meshQuad(
		MeshVertex{X: 4, Y: 4, U: 0, V: 0, Col: white},
		MeshVertex{X: 16, Y: 4, U: 1, V: 0, Col: white},
		MeshVertex{X: 16, Y: 16, U: 1, V: 1, Col: white},
		MeshVertex{X: 4, Y: 16, U: 0, V: 1, Col: white},
	)
	r.Mesh(v, []uint16{0, 1, 2, 0, 2, 3}, 0, 0, nil, 0, 0)
	require.Equal(t, uint32(0x00FFFFFF), px(r, 10, 10))
	require.Equal(t, uint32(0x00FFFFFF), px(r, 5, 5))
	require.Equal(t, uint32(0), px(r, 3, 3))   // outside, top left
	require.Equal(t, uint32(0), px(r, 17, 17)) // outside, bottom right
}

func TestMeshSharedEdgeCoveredOnce(t *testing.T) {
	r := NewRaster(20, 20)
	blue := uint32(0xFFFF0000) // IM_COL32 0xAABBGGRR: (0, 0, 255, 255)
	red := uint32(0xFF0000FF)  // (255, 0, 0, 255)
	// tri1 below the diagonal in blue, drawn first; tri2 above it in red
	r.Mesh([]MeshVertex{
		{X: 2, Y: 2, Col: blue}, {X: 18, Y: 2, Col: blue}, {X: 18, Y: 18, Col: blue},
	}, []uint16{0, 1, 2}, 0, 0, nil, 0, 0)
	r.Mesh([]MeshVertex{
		{X: 2, Y: 2, Col: red}, {X: 18, Y: 18, Col: red}, {X: 2, Y: 18, Col: red},
	}, []uint16{0, 1, 2}, 0, 0, nil, 0, 0)
	require.Equal(t, uint32(0x000000FF), px(r, 10, 10)) // on the diagonal: tri1's alone
	require.Equal(t, uint32(0x000000FF), px(r, 11, 10)) // below the diagonal
	require.Equal(t, uint32(0x00FF0000), px(r, 9, 10))  // above the diagonal
}

func TestMeshGouraudTexture(t *testing.T) {
	resetRegistry()
	defer resetRegistry()
	rgba := []byte{ // R, G, B, W
		255, 0, 0, 255, 0, 255, 0, 255,
		0, 0, 255, 255, 255, 255, 255, 255,
	}
	tex := TextureCreate(2, 2, rgba, 0)
	defer TextureFree(tex)
	white := uint32(0xFFFFFFFF)
	v := meshQuad(
		MeshVertex{X: 10, Y: 10, U: 0, V: 0, Col: white},
		MeshVertex{X: 50, Y: 10, U: 1, V: 0, Col: white},
		MeshVertex{X: 50, Y: 50, U: 1, V: 1, Col: white},
		MeshVertex{X: 10, Y: 50, U: 0, V: 1, Col: white},
	)
	idx := []uint16{0, 1, 2, 0, 2, 3}

	near := NewRaster(60, 60)
	near.Mesh(v, idx, tex, MeshNearest, nil, 0, 0)
	require.Equal(t, uint32(0x00FF0000), px(near, 12, 12)) // texel (0,0): red
	require.Equal(t, uint32(0x00FFFFFF), px(near, 48, 48)) // texel (1,1): white

	bil := NewRaster(60, 60)
	bil.Mesh(v, idx, tex, 0, nil, 0, 0)
	require.Equal(t, uint32(0x00808686), px(bil, 30, 30)) // the center: (128, 134, 134)
}

func TestMesh32ScissorAndOffset(t *testing.T) {
	white := uint32(0xFFFFFFFF)
	v := meshQuad(
		MeshVertex{X: 10, Y: 10, Col: white},
		MeshVertex{X: 50, Y: 10, Col: white},
		MeshVertex{X: 50, Y: 50, Col: white},
		MeshVertex{X: 10, Y: 50, Col: white},
	)
	idx := []uint32{0, 1, 2, 0, 2, 3}
	clip := &[4]float32{0, 0, 25, 50} // in vertex space, translated by the offset
	r := NewRaster(60, 60)
	r.Mesh32(v, idx, 0, 0, clip, 10, 0) // mesh at (20,10)-(60,50), x cut at 10+25
	require.Equal(t, uint32(0x00FFFFFF), px(r, 30, 30))
	require.Equal(t, uint32(0), px(r, 45, 30)) // past the scissor
	require.Equal(t, uint32(0), px(r, 15, 5))  // outside the mesh
}
