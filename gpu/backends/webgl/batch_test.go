// Tests for the browser-free half: geometry expansion, batching, texture
// coordinates and capabilities. No GL, no canvas.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package webgl

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/emad-elsaid/bui-go/gpu"
)

type testVertex struct {
	x, y, r, g, b, a, u, v float32
}

func decodeVertices(t *testing.T, data []byte) []testVertex {
	t.Helper()
	require.Zero(t, len(data)%vertexBytes, "vertex data is not whole vertices")
	out := make([]testVertex, len(data)/vertexBytes)
	for i := range out {
		at := func(k int) float32 {
			off := i*vertexBytes + k*4
			return math.Float32frombits(binary.LittleEndian.Uint32(data[off:]))
		}
		out[i] = testVertex{at(0), at(1), at(2), at(3), at(4), at(5), at(6), at(7)}
	}
	return out
}

func tri() ([][2]float32, [][4]float32) {
	co := [][2]float32{{0, 0}, {10, 0}, {0, 10}}
	col := [][4]float32{{1, 0, 0, 1}, {0, 1, 0, 1}, {0, 0, 1, 1}}
	return co, col
}

func TestCapabilitiesMatchCallbacks(t *testing.T) {
	all := capabilities(true)
	require.True(t, all.Text)
	require.True(t, all.Images)
	require.True(t, all.Lines)
	require.True(t, all.Points)
	require.True(t, all.Triangles)

	noText := capabilities(false)
	require.False(t, noText.Text, "text must not be claimed without the fallback")
	require.True(t, noText.Images)
	require.True(t, noText.Lines)
	require.True(t, noText.Points)
	require.True(t, noText.Triangles)
}

func TestBuilderSinkOmitsTextureCallbacks(t *testing.T) {
	b := &Builder{}
	s := b.Sink()
	require.NotNil(t, s.BeginFrame)
	require.NotNil(t, s.Scissor)
	require.NotNil(t, s.ClearRect)
	require.NotNil(t, s.Triangles)
	require.NotNil(t, s.Lines)
	require.NotNil(t, s.Points)
	require.NotNil(t, s.Font)
	require.Nil(t, s.Image, "the presenter owns Image")
	require.Nil(t, s.Text, "the presenter owns Text")
	require.Same(t, s, b.Sink())
}

func TestBeginResetsFrame(t *testing.T) {
	b := &Builder{}
	b.Begin(40, 20)
	co, col := tri()
	b.Triangles(co, col)
	require.Len(t, b.Draws(), 1)

	b.Begin(40, 20)
	require.Empty(t, b.Draws())
	require.Empty(t, b.Data())
	require.Equal(t, 40, b.Width())
	require.Equal(t, 20, b.Height())
}

func TestTrianglesBatchAndPremultiply(t *testing.T) {
	b := &Builder{}
	b.Begin(32, 32)
	co, col := tri()
	b.Triangles(co, col)
	b.Triangles(co, col)

	draws := b.Draws()
	require.Len(t, draws, 1, "same state coalesces into one draw")
	require.Equal(t, DrawTriangles, draws[0].Kind)
	require.Equal(t, 0, draws[0].First)
	require.Equal(t, 6, draws[0].Count)
	require.Equal(t, BlankTexture, draws[0].Texture)

	v := decodeVertices(t, b.Data())
	require.Len(t, v, 6)
	require.Equal(t, testVertex{0, 0, 1, 0, 0, 1, 0, 0}, v[0])

	// straight RGBA 0.5 alpha becomes premultiplied.
	c := [4]float32{0.4, 0.2, 1, 0.5}
	b.Begin(32, 32)
	b.Triangles(co, [][4]float32{c, c, c})
	v = decodeVertices(t, b.Data())
	require.InDelta(t, 0.2, v[0].r, 1e-6)
	require.InDelta(t, 0.1, v[0].g, 1e-6)
	require.InDelta(t, 0.5, v[0].b, 1e-6)
	require.InDelta(t, 0.5, v[0].a, 1e-6)
}

func TestTrianglesIgnoreIncompletePieces(t *testing.T) {
	b := &Builder{}
	b.Begin(8, 8)
	b.Triangles([][2]float32{{0, 0}, {1, 0}}, [][4]float32{{1, 1, 1, 1}, {1, 1, 1, 1}})
	require.Empty(t, b.Draws())

	co, _ := tri()
	b.Triangles(co, [][4]float32{{1, 1, 1, 1}})
	require.Empty(t, b.Draws(), "colors must cover every position")
}

func TestScissorSplitsDraws(t *testing.T) {
	b := &Builder{}
	b.Begin(100, 100)
	co, col := tri()
	b.Triangles(co, col)
	b.Scissor(5, 6, 20, 10)
	b.Triangles(co, col)
	b.Scissor(0, 0, 0, 0)
	b.Triangles(co, col)

	draws := b.Draws()
	require.Len(t, draws, 3)
	require.Equal(t, [4]int{}, draws[0].Scissor)
	require.Equal(t, [4]int{5, 6, 20, 10}, draws[1].Scissor)
	require.Equal(t, [4]int{}, draws[2].Scissor)
	require.Equal(t, 3, draws[1].First)
}

func TestLinesExpandToThinQuads(t *testing.T) {
	b := &Builder{}
	b.Begin(40, 40)
	b.Lines([][2]float32{{10, 10}, {20, 10}}, [][4]float32{{1, 1, 1, 1}, {1, 1, 1, 1}})

	draws := b.Draws()
	require.Len(t, draws, 1)
	require.Equal(t, 6, draws[0].Count)
	v := decodeVertices(t, b.Data())
	for _, p := range v {
		require.InDelta(t, 0.5, math.Abs(float64(p.y-10)), 1e-6, "1px wide around y")
		require.GreaterOrEqual(t, p.x, float32(10-1e-6))
		require.LessOrEqual(t, p.x, float32(20+1e-6))
	}

	b.Begin(40, 40)
	b.Lines([][2]float32{{4, 4}, {4, 4}}, [][4]float32{{1, 1, 1, 1}, {1, 1, 1, 1}})
	require.Empty(t, b.Draws(), "a zero-length segment draws nothing")
}

func TestPointsAreDiscs(t *testing.T) {
	b := &Builder{}
	b.Begin(100, 100)
	b.Points([][2]float32{{50, 50}}, [][4]float32{{1, 1, 1, 1}}, 4)

	draws := b.Draws()
	require.Len(t, draws, 1)
	segs := pointSegs(2) // radius max(size/2, 0.5)
	require.Equal(t, 12, segs)
	require.Equal(t, segs*3, draws[0].Count)

	v := decodeVertices(t, b.Data())
	require.Equal(t, float32(50), v[0].x)
	require.Equal(t, float32(50), v[0].y)
	for _, p := range v {
		d := math.Hypot(float64(p.x-50), float64(p.y-50))
		require.LessOrEqual(t, d, 2+1e-5)
	}
}

func TestPointSizeFloorsAtHalfPixel(t *testing.T) {
	b := &Builder{}
	b.Begin(10, 10)
	b.Points([][2]float32{{5, 5}}, [][4]float32{{1, 1, 1, 1}}, 0)
	v := decodeVertices(t, b.Data())
	maxR := 0.0
	for _, p := range v {
		maxR = math.Max(maxR, math.Hypot(float64(p.x-5), float64(p.y-5)))
	}
	require.InDelta(t, 0.5, maxR, 1e-6)
}

func TestClearIntersectsScissor(t *testing.T) {
	b := &Builder{}
	b.Begin(100, 100)
	b.Scissor(10, 10, 20, 20)
	b.Clear(0, 0, 100, 100, [4]float32{0.5, 0.5, 0.5, 0.5})

	draws := b.Draws()
	require.Len(t, draws, 1)
	require.Equal(t, DrawClear, draws[0].Kind)
	require.Equal(t, [4]int{10, 10, 20, 20}, draws[0].Scissor)
	require.Equal(t, [4]float32{0.25, 0.25, 0.25, 0.5}, draws[0].Color)
	require.Equal(t, 0, draws[0].Count)
}

func TestClearOutsideScissorSkips(t *testing.T) {
	b := &Builder{}
	b.Begin(100, 100)
	b.Scissor(50, 50, 10, 10)
	b.Clear(0, 0, 20, 20, [4]float32{1, 1, 1, 1})
	require.Empty(t, b.Draws())
}

func TestClearAlwaysStartsNewDraw(t *testing.T) {
	b := &Builder{}
	b.Begin(32, 32)
	co, col := tri()
	b.Clear(0, 0, 32, 32, [4]float32{})
	b.Triangles(co, col)
	b.Clear(0, 0, 32, 32, [4]float32{})
	draws := b.Draws()
	require.Len(t, draws, 3)
	require.Equal(t, DrawClear, draws[0].Kind)
	require.Equal(t, DrawTriangles, draws[1].Kind)
	require.Equal(t, DrawClear, draws[2].Kind)
	require.Equal(t, 3, draws[1].Count)
}

func TestTexturedQuadUV(t *testing.T) {
	b := &Builder{}
	b.Begin(64, 64)
	b.TexturedQuad([4]float32{4, 8, 20, 10}, [4]float32{0.5, 0.25, 1, 0.75},
		[4]float32{1, 1, 1, 1}, 7)
	draws := b.Draws()
	require.Len(t, draws, 1)
	require.Equal(t, 7, draws[0].Texture)
	require.Equal(t, 6, draws[0].Count)

	v := decodeVertices(t, b.Data())
	require.Equal(t, testVertex{4, 8, 1, 1, 1, 1, 0.5, 0.25}, v[0])
	require.Equal(t, testVertex{24, 8, 1, 1, 1, 1, 1, 0.25}, v[1])
	require.Equal(t, testVertex{24, 18, 1, 1, 1, 1, 1, 0.75}, v[2])
	require.Equal(t, testVertex{4, 18, 1, 1, 1, 1, 0.5, 0.75}, v[5])
}

func TestTextureChangeSplitsDraw(t *testing.T) {
	b := &Builder{}
	b.Begin(16, 16)
	q := [4]float32{0, 0, 1, 1}
	b.TexturedQuad(q, [4]float32{0, 0, 1, 1}, [4]float32{1, 1, 1, 1}, 0)
	b.TexturedQuad(q, [4]float32{0, 0, 1, 1}, [4]float32{1, 1, 1, 1}, 1)
	b.TexturedQuad(q, [4]float32{0, 0, 1, 1}, [4]float32{1, 1, 1, 1}, 1)
	draws := b.Draws()
	require.Len(t, draws, 2)
	require.Equal(t, 6, draws[0].Count)
	require.Equal(t, 12, draws[1].Count)
}

func TestImageUVMapsSourceRect(t *testing.T) {
	require.Equal(t, [4]float32{0, 0, 1, 1}, imageUV(100, 50, nil))
	src := [4]float32{10, 5, 20, 10}
	require.Equal(t, [4]float32{0.1, 0.1, 0.3, 0.3}, imageUV(100, 50, &src))
	over := [4]float32{90, 40, 30, 30}
	require.Equal(t, [4]float32{0.9, 0.8, 1, 1}, imageUV(100, 50, &over))
	empty := [4]float32{10, 10, 0, 10}
	require.Equal(t, [4]float32{0, 0, 1, 1}, imageUV(100, 50, &empty))
}

func TestPixmapRGBASwizzlesAndKeepsAlpha(t *testing.T) {
	img := &gpu.Pixmap{W: 2, H: 1, Format: gpu.PixmapARGB,
		PX: []uint32{0x80FF0000, 0xFF00FF00}}
	got := pixmapRGBA(img)
	require.Equal(t, []byte{
		0xFF, 0x00, 0x00, 0x80,
		0x00, 0xFF, 0x00, 0xFF,
	}, got)
	require.Nil(t, pixmapRGBA(nil))
	require.Nil(t, pixmapRGBA(&gpu.Pixmap{}))
}

func TestPixmapRGBARejectsMissingPixels(t *testing.T) {
	require.Nil(t, pixmapRGBA(&gpu.Pixmap{W: 2, H: 2, Format: gpu.PixmapARGB}))
	require.Nil(t, pixmapRGBA(&gpu.Pixmap{W: 2, H: 2, Format: gpu.PixmapNV12BT709,
		NV12: []byte{1, 2, 3}}))
}

func TestPixmapRGBANV12IsOpaque(t *testing.T) {
	img := &gpu.Pixmap{W: 2, H: 2, Format: gpu.PixmapNV12BT601,
		NV12: []byte{16, 235, 128, 16, 235, 128}}
	got := pixmapRGBA(img)
	require.Len(t, got, 2*2*4)
	for i := 3; i < len(got); i += 4 {
		require.Equal(t, byte(0xFF), got[i], "NV12 must convert to opaque pixels")
	}
}

func TestCSSFont(t *testing.T) {
	require.Equal(t, "16px sans-serif", cssFont("", 0, 16))
	require.Equal(t, "bold 16px Inter", cssFont("Inter", gpu.FontBold, 16))
	require.Equal(t, "italic bold 12.5px Inter, sans-serif",
		cssFont("Inter, sans-serif", gpu.FontBold|gpu.FontItalic, 12.5))
	require.Equal(t, "16px Inter", cssFont("Inter", 8, 16), "unknown flags are ignored")
}

func TestFontBoxFallbacks(t *testing.T) {
	up, down := fontBox(10, 3, 20)
	require.Equal(t, float32(10), up)
	require.Equal(t, float32(3), down)
	up, down = fontBox(0, 0, 20)
	require.Equal(t, float32(16), up)
	require.Equal(t, float32(4), down)
}

func TestSinkDrivesFrameThroughRaster(t *testing.T) {
	r := gpu.NewRaster(64, 32)
	b := &Builder{}
	r.AttachSink(b.Sink())

	r.BeginFrame(64, 32)
	r.FillRect(2, 3, 10, 4, [4]float32{1, 0, 0, 1})
	r.EndFrame()

	draws := b.Draws()
	require.Len(t, draws, 1)
	require.Equal(t, DrawTriangles, draws[0].Kind)
	require.Equal(t, 6, draws[0].Count)
	require.Equal(t, [4]int{}, draws[0].Scissor, "the full frame arrives as no clip")
	require.Equal(t, 64, b.Width())
	require.Equal(t, 32, b.Height())

	v := decodeVertices(t, b.Data())
	require.Len(t, v, 6)
	require.Equal(t, testVertex{2, 3, 1, 0, 0, 1, 0, 0}, v[0])
	require.Equal(t, testVertex{12, 3, 1, 0, 0, 1, 0, 0}, v[1])
	require.Equal(t, testVertex{12, 7, 1, 0, 0, 1, 0, 0}, v[2])
	require.Equal(t, testVertex{2, 7, 1, 0, 0, 1, 0, 0}, v[5])
}

func TestSinkClipBecomesScissor(t *testing.T) {
	r := gpu.NewRaster(64, 32)
	b := &Builder{}
	r.AttachSink(b.Sink())

	r.BeginFrame(64, 32)
	r.SetClip(10, 5, 20, 10)
	r.FillRect(0, 0, 64, 32, [4]float32{0, 1, 0, 1})
	r.EndFrame()

	draws := b.Draws()
	require.NotEmpty(t, draws)
	for _, d := range draws {
		require.Equal(t, [4]int{10, 5, 20, 10}, d.Scissor)
	}
}

// TestBuilderMesh expands an indexed mesh into triangles with UVs and
// premultiplied vertex colors, translated by the mesh offset.
func TestBuilderMesh(t *testing.T) {
	b := &Builder{}
	b.Begin(32, 32)
	v := []gpu.MeshVertex{
		{X: 1, Y: 2, U: 0, V: 0, Col: 0xFF0000FF}, // red, AABBGGRR
		{X: 9, Y: 2, U: 1, V: 0, Col: 0x8000FF00}, // green, half alpha
		{X: 9, Y: 10, U: 1, V: 1, Col: 0xFFFFFFFF},
		{X: 1, Y: 10, U: 0, V: 1, Col: 0xFFFFFFFF},
	}
	b.Mesh(v, []uint32{0, 1, 2, 0, 2, 3}, 0, 3, 4)
	draws := b.Draws()
	require.Len(t, draws, 1)
	require.Equal(t, DrawTriangles, draws[0].Kind)
	require.Equal(t, 0, draws[0].Texture)
	require.Equal(t, 6, draws[0].Count)

	verts := decodeVertices(t, b.Data())
	require.Len(t, verts, 6)
	require.InDelta(t, 4, verts[0].x, 1e-6)
	require.InDelta(t, 6, verts[0].y, 1e-6)
	require.InDelta(t, 0, verts[0].u, 1e-6)
	require.InDelta(t, 1, verts[0].r, 1e-6)
	require.InDelta(t, 1, verts[0].a, 1e-6)

	require.InDelta(t, 12, verts[1].x, 1e-6)
	require.InDelta(t, 1, verts[1].u, 1e-6)
	require.InDelta(t, 0, verts[1].r, 1e-6)
	require.InDelta(t, 128.0/255.0, verts[1].g, 1e-6, "half alpha is premultiplied")
	require.InDelta(t, 128.0/255.0, verts[1].a, 1e-6)
}
