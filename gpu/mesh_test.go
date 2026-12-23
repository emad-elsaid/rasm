// SPDX-License-Identifier: GPL-3.0-or-later
package gpu

import (
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTexSample(t *testing.T) {
	// R, G, B, W
	rgba := []byte{
		255, 0, 0, 255, 0, 255, 0, 255,
		0, 0, 255, 255, 255, 255, 255, 255,
	}
	tex := NewTexture(2, 2, rgba, 0)

	out := texSample(tex, 0.5, 0.5, false) // the exact middle averages all four
	require.InDeltaSlice(t, []float32{0.5, 0.5, 0.5, 1}, out[:], 1e-6)

	out = texSample(tex, 0.5, 0.5, true) // nearest at the middle: texel (1,1)
	require.Equal(t, [4]float32{1, 1, 1, 1}, out)

	out = texSample(tex, 0.1, 0.1, true) // texel (0,0): red
	require.Equal(t, [4]float32{1, 0, 0, 1}, out)
	tex.Free()
}

func meshQuad(v0, v1, v2, v3 MeshVertex) []MeshVertex {
	return []MeshVertex{v0, v1, v2, v3}
}

func TestRaster_Mesh(t *testing.T) {
	t.Run("MeshFlatQuad", func(t *testing.T) {
		r := NewRaster(20, 20)
		white := uint32(0xFFFFFFFF)
		v := meshQuad(
			MeshVertex{X: 4, Y: 4, U: 0, V: 0, Col: white},
			MeshVertex{X: 16, Y: 4, U: 1, V: 0, Col: white},
			MeshVertex{X: 16, Y: 16, U: 1, V: 1, Col: white},
			MeshVertex{X: 4, Y: 16, U: 0, V: 1, Col: white},
		)
		r.Mesh(v, []uint16{0, 1, 2, 0, 2, 3}, nil, 0, nil, 0, 0)
		require.Equal(t, uint32(0x00FFFFFF), px(r, 10, 10))
		require.Equal(t, uint32(0x00FFFFFF), px(r, 5, 5))
		require.Equal(t, uint32(0), px(r, 3, 3))   // outside, top left
		require.Equal(t, uint32(0), px(r, 17, 17)) // outside, bottom right
	})

	t.Run("MeshSharedEdgeCoveredOnce", func(t *testing.T) {
		r := NewRaster(20, 20)
		blue := uint32(0xFFFF0000) // 0xAABBGGRR: opaque blue
		red := uint32(0xFF0000FF)  // (255, 0, 0, 255)
		// tri1 below the diagonal in blue, drawn first; tri2 above it in red
		r.Mesh([]MeshVertex{
			{X: 2, Y: 2, Col: blue}, {X: 18, Y: 2, Col: blue}, {X: 18, Y: 18, Col: blue},
		}, []uint16{0, 1, 2}, nil, 0, nil, 0, 0)
		r.Mesh([]MeshVertex{
			{X: 2, Y: 2, Col: red}, {X: 18, Y: 18, Col: red}, {X: 2, Y: 18, Col: red},
		}, []uint16{0, 1, 2}, nil, 0, nil, 0, 0)
		require.Equal(t, uint32(0x000000FF), px(r, 10, 10)) // on the diagonal: tri1's alone
		require.Equal(t, uint32(0x000000FF), px(r, 11, 10)) // below the diagonal
		require.Equal(t, uint32(0x00FF0000), px(r, 9, 10))  // above the diagonal
	})

	t.Run("MeshGouraudTexture", func(t *testing.T) {
		rgba := []byte{ // R, G, B, W
			255, 0, 0, 255, 0, 255, 0, 255,
			0, 0, 255, 255, 255, 255, 255, 255,
		}
		tex := NewTexture(2, 2, rgba, 0)

		defer tex.Free()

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
	})

	// TestMeshSinkTextureParity requires the sink path to reproduce the CPU
	// mesh pixel for pixel, textured (bilinear and nearest) or untextured.
	t.Run("MeshSinkTextureParity", func(t *testing.T) {
		rgba := []byte{
			255, 0, 0, 255, 0, 255, 0, 200, 0, 0, 255, 128, 255, 255, 0, 64,
			0, 255, 255, 255, 255, 0, 255, 160, 80, 160, 255, 96, 255, 128, 0, 32,
		}
		tex := NewTexture(4, 2, rgba, 0)
		require.NotNil(t, tex)

		direct := NewRaster(64, 64)
		meshSinkScene(direct, tex)

		viaSink := NewRaster(64, 64)
		ss := NewSoftwareBackend(viaSink)
		src := NewRaster(64, 64)
		src.AttachSink(ss.Sink())
		meshSinkScene(src, tex)
		src.DetachSink()

		// One 8-bit rounding step at most: both paths rasterize the same mesh,
		// but the sink's background fill composites through the coverage
		// accumulator.
		bad, gross, maxd := diffFrames(direct.Pixels(), viaSink.Pixels())
		t.Logf("mesh sink parity: %d differ by >3, %d by >64, max %d", bad, gross, maxd)
		require.Zero(t, bad)
		require.Zero(t, gross)
		require.LessOrEqual(t, maxd, 2)
		require.Equal(t, 2, ss.Stats().Meshes, "textured meshes use the Mesh extension")
		require.Positive(t, ss.Stats().Triangles, "the untextured mesh stays a triangle list")
		// The texture was sampled, not flat-filled: the nearest quad's top-left
		// texel is red and the bilinear quad's lower half is alpha-blended.
		require.Greater(t, int(px(viaSink, 26, 20)>>16&0xFF), 200, "nearest texel is red")
		require.Less(t, int(px(viaSink, 26, 20)>>8&0xFF), 8, "nearest texel has no green")
		require.NotEqual(t, viaSink.Pixels()[8*64+8], viaSink.Pixels()[30*64+8])
	})

	// TestMeshSinkScissor keeps the mesh box scissor through the textured path.
	t.Run("MeshSinkScissor", func(t *testing.T) {
		tex := NewTexture(1, 1, []byte{255, 255, 255, 255}, 0)
		direct := NewRaster(40, 40)
		viaSink := NewRaster(40, 40)
		clip := &[4]float32{0, 0, 12, 40}

		draw := func(r *Raster) {
			r.BeginFrame(40, 40)

			v := meshQuad(
				MeshVertex{X: 4, Y: 4, U: 0, V: 0, Col: 0xFFFFFFFF},
				MeshVertex{X: 34, Y: 4, U: 1, V: 0, Col: 0xFFFFFFFF},
				MeshVertex{X: 34, Y: 34, U: 1, V: 1, Col: 0xFFFFFFFF},
				MeshVertex{X: 4, Y: 34, U: 0, V: 1, Col: 0xFFFFFFFF},
			)
			r.Mesh(v, []uint16{0, 1, 2, 0, 2, 3}, tex, 0, clip, 4, 2)
		}

		draw(direct)

		src := NewRaster(40, 40)
		src.AttachSink(NewSoftwareBackend(viaSink).Sink())
		draw(src)
		src.DetachSink()

		require.Equal(t, direct.Pixels(), viaSink.Pixels())
		require.Equal(t, uint32(0x00FFFFFF), px(viaSink, 12, 10))
		require.Equal(t, uint32(0), px(viaSink, 21, 10), "the mesh clip bounds the draw")
	})
}

func TestRaster_Mesh32(t *testing.T) {
	t.Run("Mesh32ScissorAndOffset", func(t *testing.T) {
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
		r.Mesh32(v, idx, nil, 0, clip, 10, 0) // mesh at (20,10)-(60,50), x cut at 10+25
		require.Equal(t, uint32(0x00FFFFFF), px(r, 30, 30))
		require.Equal(t, uint32(0), px(r, 45, 30)) // past the scissor
		require.Equal(t, uint32(0), px(r, 15, 5))  // outside the mesh
	})

	t.Run("Mesh32RejectsHugeIndices", func(t *testing.T) {
		r := NewRaster(8, 8)
		vtx := []MeshVertex{{X: 0, Y: 0, Col: 0xFFFFFFFF}, {X: 4, Y: 0, Col: 0xFFFFFFFF}, {X: 0, Y: 4, Col: 0xFFFFFFFF}}
		clip := [4]float32{0, 0, 8, 8}

		require.NotPanics(t, func() {
			r.Mesh32(vtx, []uint32{0, 1, 0xFFFFFFFF, 0x80000000, 1, 2}, nil, 0, &clip, 0, 0)
		})
		require.Equal(t, 0, clampIndex(0))
		require.Equal(t, maxInt, clampIndex(math.MaxUint64))
	})
}

// meshSinkScene draws the same meshes directly and through a SoftwareBackend.
func meshSinkScene(r *Raster, tex *Texture) {
	r.BeginFrame(64, 64)
	r.FillRect(0, 0, 64, 64, [4]float32{0.05, 0.1, 0.15, 1})

	white := uint32(0xFFFFFFFF)
	half := uint32(0x80FFFFFF)
	v := meshQuad(
		MeshVertex{X: 4, Y: 4, U: 0, V: 0, Col: white},
		MeshVertex{X: 36, Y: 4, U: 1, V: 0, Col: white},
		MeshVertex{X: 36, Y: 36, U: 1, V: 1, Col: half},
		MeshVertex{X: 4, Y: 36, U: 0, V: 1, Col: half},
	)
	idx := []uint16{0, 1, 2, 0, 2, 3}
	r.Mesh(v, idx, tex, 0, nil, 0, 0)
	r.Mesh(v, idx, tex, MeshNearest, nil, 20, 16)
	r.Mesh(v, idx, nil, 0, nil, 40, 40)
}
