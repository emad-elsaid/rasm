// SPDX-License-Identifier: GPL-3.0-or-later

// Tests for the browser-free half: geometry expansion, batching, texture
// coordinates and Capabilities. No GL, no canvas.

package frame

import (
	"encoding/binary"
	"math"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/emad-elsaid/rasm/gpu"
)

type testVertex struct {
	x, y, r, g, b, a, u, v float32
}

func decodeVertices(t *testing.T, data []byte) []testVertex {
	t.Helper()
	require.Zero(t, len(data)%VertexBytes, "vertex data is not whole vertices")

	out := make([]testVertex, len(data)/VertexBytes)
	for i := range out {
		at := func(k int) float32 {
			off := i*VertexBytes + k*4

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

func TestBuilder_Sink(t *testing.T) {
	t.Run("BuilderSinkOmitsTextureCallbacks", func(t *testing.T) {
		b := &Builder{}
		s := b.Sink()

		require.NotNil(t, s.BeginFrameFunc)
		require.NotNil(t, s.ScissorFunc)
		require.NotNil(t, s.ClearRectFunc)
		require.NotNil(t, s.TrianglesFunc)
		require.NotNil(t, s.LinesFunc)
		require.NotNil(t, s.PointsFunc)
		require.NotNil(t, s.FontFunc)

		require.Nil(t, s.ImageFunc, "the presenter owns Image")
		require.Nil(t, s.TextFunc, "the presenter owns Text")
		require.Same(t, s, b.Sink())
	})

	t.Run("SinkDrivesFrameThroughRaster", func(t *testing.T) {
		r := gpu.NewRaster(64, 32)
		b := &Builder{}
		r.AttachSink(b.Sink())

		r.BeginFrame(64, 32)
		r.FillRect(2, 3, 10, 4, [4]float32{1, 0, 0, 1})
		require.NoError(t, r.EndFrame())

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
	})
}

func TestBuilder_RoundedRect(t *testing.T) {
	t.Run("Batch", func(t *testing.T) {
		var b Builder

		box := gpu.WidgetBase{
			Rect: [4]float32{1, 2, 30, 40}, Rad: 7, Radi: 3, Pixelsize: 1.5,
			Corners: gpu.CornerTopLeft | gpu.CornerBottomRight,
			Inner1:  [4]float32{1, 0, 0, 0.75}, Inner2: [4]float32{0, 1, 0, 0.25},
			Outline: [4]float32{0, 0, 1, 1}, Emboss: [4]float32{1, 1, 1, 0.5},
		}

		for _, alternate := range []bool{false, true} {
			b.Begin(96, 48)

			for i := range 400 {
				box.ShadeHorizontal = alternate && i%2 == 1
				b.RoundedRect(box)
			}

			require.Equal(t, []Draw{{Kind: DrawRounded, Count: 400, Texture: BlankTexture}}, b.Draws())
			require.Len(t, b.Data(), 400*96)
			require.Empty(t, b.rounded)

			flags := float32(box.Corners)
			if alternate {
				flags += 16
			}

			want := [RoundedVectors][4]float32{
				box.Rect, {7, 3, 1.5, flags}, box.Inner1, box.Inner2, box.Outline, box.Emboss,
			}

			var last [RoundedVectors][4]float32

			_, err := binary.Decode(b.Data()[399*RoundedBytes:], binary.LittleEndian, &last)
			require.NoError(t, err)
			require.Equal(t, want, last)
		}
	})

	t.Run("PaintOrder", func(t *testing.T) {
		var b Builder

		box := gpu.WidgetBase{Rect: [4]float32{1, 2, 30, 40}}

		b.Begin(96, 48)
		b.Triangles(tri())
		b.RoundedRect(box)
		b.Clear(0, 0, 4, 4, box.Inner1)
		b.RoundedRect(box)
		b.TexturedQuad(box.Rect, [4]float32{}, box.Inner1, 7)
		b.RoundedRect(box)

		b.SetFont("", int(gpu.TextLCD))
		b.TextQuad(box.Rect, box.Inner1, 3)
		b.RoundedRect(box)
		require.Equal(t, []Draw{
			{Kind: DrawTriangles, Count: 3, Texture: BlankTexture},
			{Kind: DrawRounded, First: 1, Count: 1, Texture: BlankTexture},
			{Kind: DrawClear, Texture: BlankTexture, Scissor: [4]int{0, 0, 4, 4}},
			{Kind: DrawRounded, First: 2, Count: 1, Texture: BlankTexture},
			{Kind: DrawTriangles, First: 9, Count: 6, Texture: 7},
			{Kind: DrawRounded, First: 5, Count: 1, Texture: BlankTexture},
			{Kind: DrawLCD, First: 18, Count: 6, Texture: 3},
			{Kind: DrawRounded, First: 8, Count: 1, Texture: BlankTexture},
		}, b.Draws())
	})

	var b Builder

	b.Sink().RoundedRectFunc = b.RoundedRect

	r := gpu.NewRaster(96, 48)
	r.AttachSink(b.Sink())
	r.BeginFrame(96, 48)

	red := [4]float32{1, 0, 0, 0.5}
	r.RoundRect(0, 0, 40, 20, 6, red)
	r.RoundRect(50, 0, 44, 24, 6, red)
	r.SetClip(0, 25, 96, 23)
	r.RoundRect(0, 0, 40, 20, 6, red)
	r.RoundRect(0, 25, 40, 20, 6, red)
	r.RoundRect(50, 25, 44, 20, 8, red)
	r.WidgetBase(&gpu.WidgetBase{Rect: [4]float32{0, 25, 40, 20}, AlphaChecker: true})
	require.NoError(t, r.EndFrame())

	draws := b.Draws()
	require.Len(t, draws, 3)
	require.Equal(t, Draw{Kind: DrawRounded, Texture: BlankTexture, Count: 2}, draws[0])
	require.Equal(t, Draw{
		Kind: DrawRounded, Texture: BlankTexture, First: 2, Count: 2, Scissor: [4]int{0, 25, 96, 23},
	}, draws[1])
	require.Equal(t, DrawTriangles, draws[2].Kind, "checkerboard uses the triangle fallback")
	require.Equal(t, 12, draws[2].First)

	for _, box := range []gpu.WidgetBase{{Outline: red}, {Emboss: red}} {
		box.Rect = [4]float32{0.5, 0.5, 1919, 1079}
		box.Rad, box.Radi, box.Corners = 6, 5, gpu.CornerAll

		r.BeginFrame(1920, 1080)
		r.WidgetBase(&box)
		require.NoError(t, r.EndFrame())
		require.Len(t, b.Draws(), 1)
		require.Equal(t, DrawTriangles, b.Draws()[0].Kind, "unfilled boxes draw only the edge geometry")
	}
}

func TestBuilder_RoundedQuad(t *testing.T) {
	var b Builder

	b.Begin(96, 48)

	box := gpu.WidgetBase{Rect: [4]float32{1, 2, 30, 40}, Rad: 6}
	b.RoundedQuad(box)
	b.RoundedQuad(box)

	box.Rad = 8
	b.RoundedQuad(box)
	require.Equal(t, []Draw{
		{Kind: DrawTriangles, Count: 12, Texture: BlankTexture, Rounded: 1},
		{Kind: DrawTriangles, First: 12, Count: 6, Texture: BlankTexture, Rounded: 2},
	}, b.Draws())
	require.InDelta(t, 8, b.RoundedStyle(2)[0][0], 0)
}

func TestBuilder_Begin(t *testing.T) {
	t.Run("AlternatingThenSmall", func(t *testing.T) {
		var b Builder

		co := make([][2]float32, 3000)
		col := make([][4]float32, len(co))

		b.Begin(40, 20)
		b.Triangles(co, col)

		first := &b.Data()[0]
		for _, n := range []int{3, len(co), 0, 0, len(co), 3, 3, 3} {
			b.Begin(40, 20)
			b.Triangles(co[:n], col[:n])

			if n != 0 {
				require.Same(t, first, &b.Data()[0])
			}
		}

		b.Begin(40, 20)
		require.Less(t, cap(b.Data()), len(co)*VertexBytes)
	})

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

func TestBuilder_Triangles(t *testing.T) {
	t.Run("TrianglesBatchAndPremultiply", func(t *testing.T) {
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
	})

	t.Run("TrianglesIgnoreIncompletePieces", func(t *testing.T) {
		b := &Builder{}
		b.Begin(8, 8)
		b.Triangles([][2]float32{{0, 0}, {1, 0}}, [][4]float32{{1, 1, 1, 1}, {1, 1, 1, 1}})
		require.Empty(t, b.Draws())

		co, _ := tri()
		b.Triangles(co, [][4]float32{{1, 1, 1, 1}})
		require.Empty(t, b.Draws(), "colors must cover every position")
	})
}

func TestBuilder_Scissor(t *testing.T) {
	t.Run("ScissorSplitsDraws", func(t *testing.T) {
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
	})

	t.Run("ClearIntersectsScissor", func(t *testing.T) {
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
	})

	t.Run("ClearOutsideScissorSkips", func(t *testing.T) {
		b := &Builder{}
		b.Begin(100, 100)
		b.Scissor(50, 50, 10, 10)
		b.Clear(0, 0, 20, 20, [4]float32{1, 1, 1, 1})
		require.Empty(t, b.Draws())
	})

	t.Run("SinkClipBecomesScissor", func(t *testing.T) {
		r := gpu.NewRaster(64, 32)
		b := &Builder{}
		r.AttachSink(b.Sink())

		r.BeginFrame(64, 32)
		r.SetClip(10, 5, 20, 10)
		r.FillRect(0, 0, 64, 32, [4]float32{0, 1, 0, 1})
		require.NoError(t, r.EndFrame())

		draws := b.Draws()
		require.NotEmpty(t, draws)

		for _, d := range draws {
			require.Equal(t, [4]int{10, 5, 20, 10}, d.Scissor)
		}
	})
}

func TestBuilder_Lines(t *testing.T) {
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

func TestTextureFits(t *testing.T) {
	require.True(t, TextureFits(32768, 1, 32768))
	require.False(t, TextureFits(32768, 1, 16384))
	require.False(t, TextureFits(32768, 32768, 32768))
	require.False(t, TextureFits(math.MaxInt, math.MaxInt, math.MaxInt))
	require.Nil(t, PixmapRGBA(&gpu.Pixmap{W: math.MaxInt, H: 2}))
}

func TestBuilder_Points(t *testing.T) {
	t.Run("LargeDiscChordError", func(t *testing.T) {
		const radius = 4096

		n := pointSegs(radius)
		require.LessOrEqual(t, radius*(1-math.Cos(math.Pi/float64(n))), 1.0/32)
		require.LessOrEqual(t, pointSegs(math.MaxFloat32)*3*VertexBytes, 1<<20)
	})
	t.Run("PointsAreDiscs", func(t *testing.T) {
		b := &Builder{}
		b.Begin(100, 100)
		b.Points([][2]float32{{50, 50}}, [][4]float32{{1, 1, 1, 1}}, 4)

		draws := b.Draws()
		require.Len(t, draws, 1)

		segs := pointSegs(2) // radius max(size/2, 0.5)
		require.Equal(t, 12, segs)
		require.Equal(t, segs*3, draws[0].Count)

		v := decodeVertices(t, b.Data())
		require.InDelta(t, 50, v[0].x, 0)
		require.InDelta(t, 50, v[0].y, 0)

		for _, p := range v {
			d := math.Hypot(float64(p.x-50), float64(p.y-50))
			require.LessOrEqual(t, d, 2+1e-5)
		}
	})

	t.Run("PointSizeFloorsAtHalfPixel", func(t *testing.T) {
		b := &Builder{}
		b.Begin(10, 10)
		b.Points([][2]float32{{5, 5}}, [][4]float32{{1, 1, 1, 1}}, 0)

		v := decodeVertices(t, b.Data())

		maxR := 0.0
		for _, p := range v {
			maxR = math.Max(maxR, math.Hypot(float64(p.x-5), float64(p.y-5)))
		}

		require.InDelta(t, 0.5, maxR, 1e-6)
	})
}

func TestBuilder_Clear(t *testing.T) {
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

func TestBuilder_TexturedQuad(t *testing.T) {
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

func TestBuilder_Draw(t *testing.T) {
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

func TestImageUV(t *testing.T) {
	require.Equal(t, [4]float32{0, 0, 1, 1}, ImageUV(100, 50, nil))

	src := [4]float32{10, 5, 20, 10}
	require.Equal(t, [4]float32{0.1, 0.1, 0.3, 0.3}, ImageUV(100, 50, &src))

	over := [4]float32{90, 40, 30, 30}
	require.Equal(t, [4]float32{0.9, 0.8, 1, 1}, ImageUV(100, 50, &over))

	empty := [4]float32{10, 10, 0, 10}
	require.Equal(t, [4]float32{0, 0, 1, 1}, ImageUV(100, 50, &empty))
}

func TestPixmapRGBA(t *testing.T) {
	t.Run("PixmapRGBASwizzlesAndKeepsAlpha", func(t *testing.T) {
		img := &gpu.Pixmap{
			W: 2, H: 1, Format: gpu.PixmapARGB,
			PX: []uint32{0x80FF0000, 0xFF00FF00},
		}
		got := PixmapRGBA(img)
		require.Equal(t, []byte{
			0xFF, 0x00, 0x00, 0x80,
			0x00, 0xFF, 0x00, 0xFF,
		}, got)
		require.Nil(t, PixmapRGBA(nil))
		require.Nil(t, PixmapRGBA(&gpu.Pixmap{}))
	})

	t.Run("PixmapRGBARejectsMissingPixels", func(t *testing.T) {
		require.Nil(t, PixmapRGBA(&gpu.Pixmap{W: 2, H: 2, Format: gpu.PixmapARGB}))
		require.Nil(t, PixmapRGBA(&gpu.Pixmap{
			W: 2, H: 2, Format: gpu.PixmapNV12BT709,
			NV12: []byte{1, 2, 3},
		}))
	})

	t.Run("PixmapRGBANV12IsOpaque", func(t *testing.T) {
		img := &gpu.Pixmap{
			W: 2, H: 2, Format: gpu.PixmapNV12BT601,
			NV12: []byte{16, 235, 128, 16, 235, 128},
		}
		got := PixmapRGBA(img)
		require.Len(t, got, 2*2*4)

		for i := 3; i < len(got); i += 4 {
			require.Equal(t, byte(0xFF), got[i], "NV12 must convert to opaque pixels")
		}
	})
}

func TestBuilder_Mesh(t *testing.T) {
	// TestBuilderMesh expands an indexed mesh into triangles with UVs and
	// premultiplied vertex colors, translated by the mesh offset.
	t.Run("BuilderMesh", func(t *testing.T) {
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
		require.InDelta(t, 0, verts[0].v, 1e-6)
		require.InDelta(t, 1, verts[0].r, 1e-6)
		require.InDelta(t, 1, verts[0].a, 1e-6)

		require.InDelta(t, 12, verts[1].x, 1e-6)
		require.InDelta(t, 1, verts[1].u, 1e-6)
		require.InDelta(t, 0, verts[1].r, 1e-6)
		require.InDelta(t, 128.0/255.0, verts[1].g, 1e-6, "half alpha is premultiplied")
		require.InDelta(t, 128.0/255.0, verts[1].a, 1e-6)
	})

	t.Run("MeshSkipsInvalidTriangles", func(t *testing.T) {
		var b Builder

		b.Begin(8, 8)

		vtx := []gpu.MeshVertex{{X: 0, Y: 0}, {X: 4, Y: 0}, {X: 0, Y: 4}}

		require.NotPanics(t, func() {
			b.Mesh(vtx, []uint32{0, 1, math.MaxUint32, 0x80000000, 1, 2}, BlankTexture, 0, 0)
		})
		require.Empty(t, b.Draws(), "a mesh of only invalid triangles leaves no empty draw")
		b.Mesh(vtx, []uint32{0, 1, 2}, BlankTexture, 0, 0)
		require.Len(t, b.Draws(), 1)
		require.Equal(t, 3, b.Draws()[0].Count)
	})
}

// TestPremultiplyRGBA is the upload transform mesh textures use.
func TestPremultiplyRGBA(t *testing.T) {
	in := []byte{255, 128, 0, 255, 255, 128, 0, 0, 200, 100, 50, 128}
	out := PremultiplyRGBA(in)
	require.Equal(t, []byte{255, 128, 0, 255, 0, 0, 0, 0, 100, 50, 25, 128}, out)
}

func TestImageQuad(t *testing.T) {
	img := &gpu.Pixmap{W: 8, H: 4}
	uv, tint, ok := ImageQuad(img, &[4]float32{4, 1, 8, 4}, -8, 4, 0.5)
	require.True(t, ok)
	require.Equal(t, [4]float32{0.5, 0.25, 1, 1}, uv)
	require.Equal(t, [4]float32{1, 1, 1, 0.5}, tint)

	_, _, ok = ImageQuad(img, &[4]float32{8, 0, 1, 1}, 8, 4, 1)
	require.False(t, ok)

	for _, v := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		_, _, ok = ImageQuad(img, nil, v, 4, 1)
		require.False(t, ok, "width %v", v)

		_, _, ok = ImageQuad(img, nil, 8, v, 1)
		require.False(t, ok, "height %v", v)

		_, _, ok = ImageQuad(img, nil, 8, 4, v)
		require.False(t, ok, "opacity %v", v)
	}
}

func TestImageSourceUV(t *testing.T) {
	uv, ok := ImageSourceUV(10, 10, nil)
	require.True(t, ok)
	require.Equal(t, [4]float32{0, 0, 1, 1}, uv)

	for _, src := range [][4]float32{
		{0, 0, 0, 5}, {0, 0, 5, 0}, {20, 0, 5, 5}, {0, 20, 5, 5}, {10, 10, 5, 5},
	} {
		_, valid := ImageSourceUV(10, 10, &src)
		require.False(t, valid, "%v draws nothing on the CPU", src)
	}

	// a negative origin clamps to the edge and keeps its size, as the CPU does
	uv, ok = ImageSourceUV(10, 10, &[4]float32{-9, -9, 4, 4})
	require.True(t, ok)
	require.Equal(t, [4]float32{0, 0, 0.4, 0.4}, uv)

	uv, ok = ImageSourceUV(10, 10, &[4]float32{5, 0, 5, 10})
	require.True(t, ok)
	require.Equal(t, [4]float32{0.5, 0, 1, 1}, uv)
}

func TestMeshIndex(t *testing.T) {
	for _, v := range []uint32{3, 0x80000000, math.MaxUint32} {
		_, ok := meshIndex(v, 3)
		require.False(t, ok, "%#x", v)
	}

	i, ok := meshIndex(2, 3)
	require.True(t, ok)
	require.Equal(t, 2, i)
}

func TestBuilder_SetFont(t *testing.T) {
	var b Builder

	all := gpu.FontBold | gpu.FontItalic | gpu.FontUnderline | gpu.FontHanJA
	b.SetFont("Test", all)
	require.Equal(t, all, b.FontFlags())
	b.SetFont("Test", all|1<<30)
	require.Equal(t, all, b.FontFlags(), "unknown bits are still dropped")
}
