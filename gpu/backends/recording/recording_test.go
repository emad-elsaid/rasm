// SPDX-License-Identifier: GPL-3.0-or-later
package recording_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/recording"
)

func TestRecorder_Sink(t *testing.T) {
	const W, H = 64, 48

	col := [4]float32{1, 0.5, 0.25, 1}

	r := gpu.NewRaster(W, H)
	rec := recording.New()
	r.AttachSink(rec.Sink())
	require.True(t, r.SinkAttached())

	r.BeginFrame(W, H)
	r.Clear(0, 0, W, H)
	r.SetClip(4, 5, 20, 20)
	r.FillRect(6, 7, 10, 20, col)
	r.Line(3, 3, 40, 40, 1, col)
	r.Points([][2]float32{{8, 8}, {10, 10}}, [][4]float32{col, col}, 3)
	r.DrawText(6, 20, "hi", 12, col)

	pm := &gpu.Pixmap{
		W: 2, H: 2, Format: gpu.PixmapARGB,
		PX: []uint32{0xFF000000, 0xFF00FF00, 0xFF0000FF, 0xFFFFFFFF},
	}
	src := [4]float32{0, 0, 2, 2}
	r.DrawImage(6, 7, 8, 8, pm, &src, 0.5, gpu.ImageNearest)

	r.SetFont("Test, Sans", gpu.FontBold)
	r.SetClip(0, 0, 0, 0)
	require.NoError(t, r.EndFrame())
	r.DetachSink()

	ops := rec.Ops()
	checkFrameOrder(t, ops)

	require.Equal(t, [2]int{W, H}, [2]int{ops[1].W, ops[1].H})
	require.Equal(t, [4]int{0, 0, W, H}, ops[2].Rect)
	require.Equal(t, [4]float32{}, ops[2].Color)
	require.Equal(t, [4]int{4, 5, 20, 20}, ops[3].Rect)

	checkPrimitives(t, ops, col)

	require.Equal(t, [4]float32{6, 7, 8, 8}, ops[8].Box)
	require.Equal(t, float32(0.5), ops[8].Alpha)
	require.Equal(t, gpu.ImageNearest, ops[8].Flags)
	require.NotNil(t, ops[8].Src)
	require.Equal(t, src, *ops[8].Src)
	require.Equal(t, 2, ops[8].Pixmap.W)
	require.Equal(t, pm.PX, ops[8].Pixmap.PX)

	require.Equal(t, "Test, Sans", ops[9].Family)
	require.Equal(t, gpu.FontBold, ops[9].Flags)

	require.Equal(t, [4]int{}, ops[10].Rect)
}

func TestRecorder_Ops(t *testing.T) {
	t.Run("TraceIsDetachedFromInputs", func(t *testing.T) {
		rec := recording.New()
		s := rec.Sink()

		co := [][2]float32{{1, 2}, {3, 4}, {5, 6}}
		colors := [][4]float32{{1, 0, 0, 1}, {0, 1, 0, 1}, {0, 0, 1, 1}}
		s.Triangles(co, colors)

		co[0] = [2]float32{99, 99}
		colors[0] = [4]float32{}

		src := [4]float32{1, 2, 3, 4}
		pm := &gpu.Pixmap{W: 1, H: 1, Format: gpu.PixmapARGB, PX: []uint32{0xFFFFFFFF}}
		s.Image(0, 0, 8, 8, pm, &src, 1, 0)

		src[0], src[1] = 90, 91
		pm.W = 9
		pm.PX[0] = 0

		ops := rec.Ops()
		require.Equal(t, [][2]float32{{1, 2}, {3, 4}, {5, 6}}, ops[0].Coords)
		require.Equal(t, [][4]float32{{1, 0, 0, 1}, {0, 1, 0, 1}, {0, 0, 1, 1}}, ops[0].Colors)
		require.Equal(t, [4]float32{1, 2, 3, 4}, *ops[1].Src)
		require.Equal(t, 1, ops[1].Pixmap.W)
		require.Equal(t, []uint32{0xFFFFFFFF}, ops[1].Pixmap.PX)

		// Ops is a snapshot too: mutating it cannot rewrite the recorder.
		ops[0].Coords[0] = [2]float32{99, 99}
		require.Equal(t, [2]float32{1, 2}, rec.Ops()[0].Coords[0])

		rec.Reset()
		require.Empty(t, rec.Ops())
		require.NoError(t, rec.Sink().EndFrame())
		require.Equal(t, []recording.Op{{Kind: recording.EndFrame}}, rec.Ops())
	})

	t.Run("AttachDetach", func(t *testing.T) {
		const W, H = 32, 32

		red := [4]float32{1, 0, 0, 1}

		r := gpu.NewRaster(W, H)
		rec := recording.New()
		r.AttachSink(rec.Sink())

		r.BeginFrame(W, H)
		r.FillRect(4, 4, 8, 8, red)
		require.NoError(t, r.EndFrame())
		require.Equal(t, uint32(0), r.Pixels()[6*W+6], "a sink frame must not touch pixels")

		attached := len(rec.Ops())
		require.NotZero(t, attached)

		r.DetachSink()
		require.False(t, r.SinkAttached())
		r.Clear(0, 0, W, H)
		r.FillRect(4, 4, 8, 8, red)
		require.NoError(t, r.EndFrame())
		require.Len(t, rec.Ops(), attached, "a detached raster must not reach the recorder")

		cpu := r.Pixels()
		require.Equal(t, uint32(0x00FF0000), cpu[6*W+6], "CPU rendering resumes")

		r.AttachSink(rec.Sink())
		require.True(t, r.SinkAttached())
		r.BeginFrame(W, H)
		r.FillRect(4, 4, 8, 8, [4]float32{0, 1, 0, 1})
		require.NoError(t, r.EndFrame())
		require.Greater(t, len(rec.Ops()), attached)
		require.Equal(t, uint32(0x00FF0000), cpu[6*W+6], "the old CPU frame was not modified")
		require.Zero(t, r.Pixels()[6*W+6], "the raster released the old CPU frame")
	})

	t.Run("MeshCapturesTextureIdentityAndUVs", func(t *testing.T) {
		rec := recording.New()
		vtx := []gpu.MeshVertex{{X: 0, Y: 0, U: 0, V: 0}, {X: 4, Y: 0, U: 1, V: 0}, {X: 0, Y: 4, U: 0, V: 1}}
		a, b := gpu.NewTexture(1, 1, nil, 0), gpu.NewTexture(1, 1, nil, 0)
		rec.Sink().Mesh(vtx, []uint32{0, 1, 2}, a, gpu.MeshNearest, 2, 3)

		vtx[1].U = 0.5 // later mutation must not rewrite the trace
		rec.Sink().Mesh([]gpu.MeshVertex{{U: 0.25}, {U: 0.5}, {U: 0.75}}, []uint32{0, 1, 2}, b, 0, 0, 0)

		ops := rec.Ops()
		require.Len(t, ops, 2)

		require.Equal(t, recording.Mesh, ops[0].Kind)
		require.Equal(t, "mesh", ops[0].Kind.String())
		require.Same(t, a, ops[0].MeshTexture)
		require.Equal(t, gpu.MeshNearest, ops[0].Flags)
		require.Equal(t, [2]float32{2, 3}, ops[0].MeshOffset)
		require.Equal(t, float32(1), ops[0].MeshVerts[1].U)
		require.Equal(t, []uint32{0, 1, 2}, ops[0].MeshIndices)

		require.NotEqual(t, ops[0].MeshVerts[1].U, ops[1].MeshVerts[1].U, "two UV mappings are distinguishable")
		require.Same(t, b, ops[1].MeshTexture)

		ops[0].MeshVerts[0].U = 99
		require.Equal(t, float32(0), rec.Ops()[0].MeshVerts[0].U, "Ops is a deep copy")
	})
}

func checkFrameOrder(t testing.TB, ops []recording.Op) {
	t.Helper()

	kinds := make([]recording.Kind, len(ops))
	for i, op := range ops {
		kinds[i] = op.Kind
	}

	require.Equal(t, []recording.Kind{
		recording.Font, // AttachSink forwards the raster's current font
		recording.BeginFrame,
		recording.ClearRect,
		recording.Scissor,
		recording.Triangles,
		recording.Lines,
		recording.Points,
		recording.Text,
		recording.Image,
		recording.Font,
		recording.Scissor,
		recording.EndFrame,
	}, kinds)
}

func checkPrimitives(t *testing.T, ops []recording.Op, col [4]float32) {
	t.Helper()

	fill := [][2]float32{{6, 7}, {16, 7}, {16, 27}, {6, 7}, {16, 27}, {6, 27}}
	require.Equal(t, fill, ops[4].Coords)
	require.Equal(t, [][4]float32{col, col, col, col, col, col}, ops[4].Colors)

	require.Equal(t, [][2]float32{{3.5, 3.5}, {40.5, 40.5}}, ops[5].Coords)
	require.Equal(t, [][4]float32{col, col}, ops[5].Colors)

	require.Equal(t, [][2]float32{{8, 8}, {10, 10}}, ops[6].Coords)
	require.Equal(t, float32(3), ops[6].Size)

	require.Equal(t, [2]float32{6, 20}, ops[7].Pos)
	require.Equal(t, "hi", ops[7].Text)
	require.Equal(t, float32(12), ops[7].Size)
	require.Equal(t, col, ops[7].Color)
}
