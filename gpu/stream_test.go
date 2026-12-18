// Tests for the GPU stream seam: emission order, the software sink and
// pixel parity against the CPU raster.
// SPDX-License-Identifier: GPL-3.0-or-later
package gpu

import (
	"fmt"
	"math"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCurveSegs(t *testing.T) {
	const r = 8192
	for _, tc := range []struct {
		name  string
		sweep float64
		n     int
	}{
		{"corner", math.Pi / 2, arcSegs(r)},
		{"ellipse", 2 * math.Pi, circleSegs(1, r)},
		{"stroke", 2 * math.Pi, curveSegs(r, 2*math.Pi, 6, 16)},
		{"line cap", 2 * math.Pi, curveSegs(r, 2*math.Pi, 24, 16)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.LessOrEqual(t, r*(1-math.Cos(tc.sweep/(2*float64(tc.n)))), 1.0/1024)
		})
	}
	require.LessOrEqual(t, circleSegs(math.MaxFloat32, 1)*3*24, 1<<20)
}

// streamScene exercises every primitive the parity brief lists.
func streamScene(r *Raster) {
	r.BeginFrame(480, 400)
	bg := [4]float32{0.16, 0.16, 0.17, 1}
	r.FillRect(0, 0, 480, 400, bg)

	red := [4]float32{0.9, 0.2, 0.2, 1}
	blue := [4]float32{0.2, 0.4, 0.9, 0.6}
	white := [4]float32{1, 1, 1, 1}
	green := [4]float32{0.3, 0.85, 0.4, 0.8}

	r.FillRect(10.25, 10.5, 60.5, 20.75, red)
	r.FrameRect(80, 10, 60, 30, 2, white)
	r.RoundRect(150.5, 10, 70, 30, 8, blue)
	r.Circle(250, 25, 14, 0, green)
	r.Circle(290, 25, 14, 2.5, white)
	r.Ellipse(340, 25, 30, 12, 0, red)
	r.Ellipse(410, 25, 30, 12, 1.5, white)

	r.Line(10, 60, 120, 95, 1, white)
	r.Line(10, 100, 120, 100, 2, green)
	r.Line(130, 60, 140, 110, 3, red)
	// raw triangle lists keep the CPU's pixel-center rule; the sink's
	// geometric AA fills edge pixels the CPU leaves out, so they are not
	// part of the pixel-parity scene (see TestStreamGeometryInventory).
	star := [][2]float32{{270, 55}, {290, 110}, {240, 75}, {300, 75}, {250, 110}}
	r.Polygon(star, blue)
	concave := [][2]float32{{330, 60}, {380, 60}, {380, 110}, {355, 85}, {330, 110}}
	r.Polygon(concave, green)

	streamSceneWidgets(r)
	// clip/scissor: the same shapes inside and outside a small rect
	r.SetClip(100, 260, 120, 40)
	r.RoundRect(90, 250, 80, 60, 10, red)
	r.Circle(200, 280, 25, 0, green)
	r.Polygon([][2]float32{{120, 260}, {220, 260}, {170, 300}}, blue)
	r.FillRect(95, 270, 30, 30, white) // partially clipped
	r.SetClip(0, 0, 0, 0)
	// alpha over opaque and over alpha
	r.FillRect(20, 320, 90, 30, [4]float32{0.1, 0.8, 0.2, 0.35})
	r.Circle(150, 335, 20, 0, [4]float32{0.2, 0.3, 0.9, 0.5})
	r.RoundRect(360, 240, 100, 80, 12, [4]float32{0.9, 0.5, 0.1, 0.45})
	// raw triangle lists: a tiled quad keeps the shared edge exact
	streamSceneMeshes(r)
	r.EndFrame()
}

func streamSceneWidgets(r *Raster) {
	in1 := [4]float32{0.35, 0.35, 0.35, 1}
	in2 := [4]float32{0.25, 0.25, 0.25, 1}
	out := [4]float32{0.1, 0.1, 0.1, 1}
	emb := [4]float32{1, 1, 1, 0.1}
	r.Widget(320, 60, 120, 24, 5, CornerAll, &in1, &in2, &out, 1, &emb)
	r.Widget(320, 90, 120, 24, 5, CornerTopLeft|CornerBottomRight, &in1, nil, &out, 2, nil)

	var wb WidgetBase
	wb.Rect = [4]float32{10, 130, 140, 22}
	wb.Rad, wb.Radi, wb.Corners = 4, 3, CornerAll
	wb.Inner1, wb.Inner2 = in1, in2
	wb.Outline, wb.Emboss = out, emb
	wb.Pixelsize = 1
	r.WidgetBase(&wb)

	wb.Rect[0] = 160
	wb.ShadeHorizontal = true
	r.WidgetBase(&wb)

	wb.Rect[0] = 310
	wb.ShadeHorizontal = false
	wb.Inner1[3], wb.Inner2[3] = 0.5, 0.5
	r.WidgetBase(&wb)

	zeroTop := [4]float32{0, 0, 0, 0}
	greenBot := [4]float32{0.2, 0.8, 0.3, 1}
	r.Widget(150, 156, 70, 20, 5, CornerAll, &zeroTop, &greenBot, &out, 1, nil)
	r.Widget(230, 156, 30, 20, 4, CornerAll, &in1, &in2, &out, 20, nil)

	c0 := [4]float32{1, 0, 0, 1}
	c1 := [4]float32{0, 1, 0, 1}
	c2 := [4]float32{0, 0, 1, 1}
	c3 := [4]float32{1, 1, 0, 0.5}
	r.Gradient(170, 180, 100, 60, c0, c1, c2, c3)
	r.HSVCircle(320, 210, 30, 0.9)
}

func streamSceneMeshes(r *Raster) {
	var triCo [][2]float32
	var triCol [][4]float32
	tl, tr, br, bl := vec2{20, 365}, vec2{100, 365}, vec2{100, 395}, vec2{20, 395}
	tc := [4]float32{0.2, 0.7, 0.3, 1}

	triCo = append(triCo, tl, tr, br, tl, br, bl)
	for range 6 {
		triCol = append(triCol, tc)
	}
	r.Triangles(triCo, triCol)
	// Mesh quad with the same tiling.
	mv := []MeshVertex{
		{20, 0, 0, 0, 0xFF3070C0},
		{80, 0, 0, 0, 0xFF3070C0},
		{80, 30, 0, 0, 0xFF3070C0},
		{20, 30, 0, 0, 0xFF3070C0},
	}
	mi := []uint16{0, 1, 2, 0, 2, 3}
	r.Mesh(mv, mi, 0, 0, nil, 110, 365)
	// image (the SoftwareBackend Image extension draws the pixels)
	img := make([]uint32, 16*12)
	for i := range img {
		if (i%16+i/16)&1 != 0 {
			img[i] = 0xFFFF8000
		} else {
			img[i] = 0x80202080
		}
	}
	pm := &Pixmap{PX: img, W: 16, H: 12}
	r.DrawImage(200, 365, 64, 48, pm, nil, 0.9, 0)
	r.DrawImage(280, 365, 32, 24, pm, nil, 1, ImageNearest)
}

func diffFrames(a, b []uint32) (bad, gross, maxd int) {
	for i := range a {
		d := 0

		for s := 0; s < 32; s += 8 {
			da := int((a[i]>>s)&0xFF) - int((b[i]>>s)&0xFF)
			if da < 0 {
				da = -da
			}
			if da > d {
				d = da
			}
		}
		if d > maxd {
			maxd = d
		}
		if d > 3 {
			bad++
		}
		if d > 64 {
			gross++
		}
	}

	return bad, gross, maxd
}

func diffRect(a, b []uint32, width, x0, y0, x1, y1 int) (bad, gross, maxd int) {
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			i := y*width + x
			d := 0

			for s := 0; s < 32; s += 8 {
				da := int((a[i]>>s)&0xFF) - int((b[i]>>s)&0xFF)
				if da < 0 {
					da = -da
				}
				if da > d {
					d = da
				}
			}
			if d > maxd {
				maxd = d
			}
			if d > 3 {
				bad++
			}
			if d > 64 {
				gross++
			}
		}
	}

	return bad, gross, maxd
}

func TestRaster_AttachSink(t *testing.T) {
	t.Run("DetachDuringScissor", func(t *testing.T) {
		r := NewRaster(64, 64)
		r.AttachSink(&FuncSink{ScissorFunc: func(_, _, _, _ int) { r.DetachSink() }})
		r.Triangles(make([][2]float32, 3), make([][4]float32, 3))
		require.False(t, r.SinkAttached())
	})

	t.Run("DetachDuringWidget", func(t *testing.T) {
		r := NewRaster(64, 64)
		r.AttachSink(&FuncSink{BorrowTriangles: true, TrianglesFunc: func(_ [][2]float32, _ [][4]float32) {
			r.DetachSink()
		}})
		red := [4]float32{1, 0, 0, 1}
		r.Widget(0, 0, 32, 16, 4, CornerAll, &red, nil, &red, 1, &red)
		require.False(t, r.SinkAttached())
	})

	t.Run("RetainedTriangles", func(t *testing.T) {
		r := NewRaster(64, 64)
		var first [][2]float32
		var colors [][4]float32
		r.AttachSink(&FuncSink{TrianglesFunc: func(co [][2]float32, col [][4]float32) {
			if first == nil {
				first, colors = co, col
			}
		}})
		red := [4]float32{1, 0, 0, 1}
		r.FillRect(1, 2, 8, 8, red)
		r.FillRect(9, 10, 8, 8, [4]float32{0, 0, 1, 1})
		require.Equal(t, [2]float32{1, 2}, first[0])
		require.Equal(t, red, colors[0])
	})

	t.Run("BorrowedTrianglesSurviveNestedDraw", func(t *testing.T) {
		r := NewRaster(64, 64)
		calls := 0
		red := [4]float32{1, 0, 0, 1}
		r.AttachSink(&FuncSink{BorrowTriangles: true, TrianglesFunc: func(co [][2]float32, col [][4]float32) {
			calls++
			if calls == 2 {
				r.FillRect(9, 10, 8, 8, [4]float32{0, 0, 1, 1})
				require.Equal(t, [2]float32{1, 2}, co[0])
				require.Equal(t, red, col[0])
			}
		}})
		r.FillRect(0, 0, 8, 8, red)
		r.FillRect(1, 2, 8, 8, red)
		require.Equal(t, 3, calls)
	})

	t.Run("StreamParity", func(t *testing.T) {
		const W, H = 480, 400
		cpu := NewRaster(W, H)
		streamScene(cpu)

		src := NewRaster(W, H)
		dst := NewRaster(W, H)
		ss := NewSoftwareBackend(dst)
		src.AttachSink(ss.Sink())
		streamScene(src)
		src.DetachSink()

		bad, gross, maxd := diffFrames(cpu.Pixels(), dst.Pixels())
		total := W * H
		t.Logf("stream parity: %d of %d pixels differ by more than 3, %d by more than 64 (max %d)",
			bad, total, gross, maxd)
		require.LessOrEqual(t, bad, total/400, "geometric AA differs from the CPU's analytic SDF on curved edges")
		require.LessOrEqual(t, gross, total/2000)
		require.Equal(t, 1, ss.Stats().Frames)
		require.Greater(t, ss.Stats().Triangles, 500)
		require.Greater(t, ss.Stats().Lines, 0)
		require.Greater(t, ss.Stats().Scissors, 2)
	})

	t.Run("StreamParityAlpha", func(t *testing.T) {
		const W, H = 200, 160
		draw := func(r *Raster) {
			r.SetAlpha(true)
			r.BeginFrame(W, H)
			r.Clear(0, 0, W, H)
			r.FillRect(20, 20, 80, 60, [4]float32{0.9, 0.2, 0.2, 0.5})
			r.Circle(100, 80, 40, 0, [4]float32{0.2, 0.6, 0.9, 0.7})
			r.RoundRect(60, 50, 90, 70, 12, [4]float32{0.1, 0.9, 0.3, 0.4})
			r.EndFrame()
		}

		cpu := NewRaster(W, H)
		draw(cpu)

		src := NewRaster(W, H)
		dst := NewRaster(W, H)
		dst.SetAlpha(true)
		ss := NewSoftwareBackend(dst)
		src.AttachSink(ss.Sink())
		draw(src)
		src.DetachSink()

		bad, gross, maxd := diffFrames(cpu.Pixels(), dst.Pixels())
		t.Logf("alpha stream parity: %d of %d differ by more than 3, %d by more than 64 (max %d)",
			bad, W*H, gross, maxd)
		require.LessOrEqual(t, bad, W*H/500)
		require.LessOrEqual(t, gross, W*H/2000)
		require.Equal(t, cpu.Pixels()[0], dst.Pixels()[0]) // both cleared
	})

	t.Run("StreamParityApprox", func(t *testing.T) {
		const W, H = 480, 440
		cpu := NewRaster(W, H)
		approxScene(cpu)

		src := NewRaster(W, H)
		dst := NewRaster(W, H)
		ss := NewSoftwareBackend(dst)
		src.AttachSink(ss.Sink())
		approxScene(src)
		src.DetachSink()

		bad, gross, maxd := diffFrames(cpu.Pixels(), dst.Pixels())
		total := W * H
		t.Logf("approx parity: %d of %d differ by more than 3, %d by more than 64 (max %d)",
			bad, total, gross, maxd)

		for _, rg := range []struct {
			name           string
			x0, y0, x1, y1 int
		}{
			{"raw-triangle", 0, 0, 110, 110},
			{"shadows", 110, 0, 480, 110},
			{"sphere", 0, 150, 200, 300},
		} {
			b, g, m := diffRect(cpu.Pixels(), dst.Pixels(), W, rg.x0, rg.y0, rg.x1, rg.y1)
			t.Logf("  %-12s bad=%d gross=%d max=%d", rg.name, b, g, m)
		}
		require.LessOrEqual(
			t,
			bad,
			total/500,
			"raw triangle AA and the sampled sphere are the remaining approximations",
		)
		require.LessOrEqual(t, gross, total/2000)
		// Apply opacity once to the ring and leave the hole transparent.
		require.Equal(t, cpu.Pixels()[23*W+420], dst.Pixels()[23*W+420])
		require.Equal(t, cpu.Pixels()[45*W+420], dst.Pixels()[45*W+420])
		require.Greater(t, ss.Stats().Triangles, 5000)
	})

	t.Run("StreamCallbackOrder", func(t *testing.T) {
		var events []string
		r := NewRaster(64, 64)
		r.AttachSink(&FuncSink{
			BeginFrameFunc: func(w, h int) { events = append(events, fmt.Sprintf("begin:%dx%d", w, h)) },
			ScissorFunc: func(x, y, w, h int) {
				events = append(events, fmt.Sprintf("scissor:%d,%d,%d,%d", x, y, w, h))
			},
			TrianglesFunc: func(co [][2]float32, col [][4]float32) {
				events = append(events, fmt.Sprintf("tris:%d", len(co)/3))
			},
			LinesFunc: func(co [][2]float32, col [][4]float32) {
				events = append(events, fmt.Sprintf("lines:%d", len(co)))
			},
			PointsFunc: func(co [][2]float32, col [][4]float32, size float32) {
				events = append(events, fmt.Sprintf("points:%d", len(co)))
			},
			TextFunc: func(x, y float32, text string, size float32, rgba [4]float32) {
				events = append(events, "text:"+text)
			},
			EndFrameFunc: func() { events = append(events, "end") },
		})
		require.True(t, r.SinkAttached())

		r.BeginFrame(64, 64)
		r.FillRect(1, 2, 10, 20, [4]float32{1, 1, 1, 1})

		r.SetClip(4, 5, 20, 20)
		r.FillRect(2, 3, 10, 10, [4]float32{1, 1, 1, 1})
		r.FillRect(6, 7, 10, 10, [4]float32{1, 1, 1, 1}) // same scissor: no third call
		r.Line(3, 3, 40, 40, 1, [4]float32{1, 1, 1, 1})
		r.Points([][2]float32{{8, 8}}, [][4]float32{{1, 1, 1, 1}}, 2)
		r.DrawText(5, 30, "hi", 12, [4]float32{1, 1, 1, 1})

		r.SetClip(0, 0, 0, 0)
		r.EndFrame()
		r.DetachSink()

		require.False(t, r.SinkAttached())
		require.Equal(t, []string{
			"begin:64x64",
			"scissor:0,0,0,0",
			"tris:2",
			"scissor:4,5,20,20",
			"tris:2",
			"tris:2",
			"lines:2",
			"points:1",
			"text:hi",
			"scissor:0,0,0,0",
			"end",
		}, events)
	})

	t.Run("StreamGeometryInventory", func(t *testing.T) {
		var tris, lines, points, texts, scissor int
		r := NewRaster(128, 128)
		r.AttachSink(&FuncSink{
			ScissorFunc: func(x, y, w, h int) { scissor++ },
			TrianglesFunc: func(co [][2]float32, col [][4]float32) {
				tris += len(co) / 3
			},
			LinesFunc: func(co [][2]float32, col [][4]float32) { lines += len(co) / 2 },
			PointsFunc: func(co [][2]float32, col [][4]float32, size float32) {
				points += len(co)
			},
			TextFunc: func(x, y float32, s string, size float32, c [4]float32) { texts++ },
		})

		r.BeginFrame(128, 128)
		r.FillRect(1, 1, 20, 20, [4]float32{1, 1, 1, 1})
		r.RoundRect(2, 2, 20, 20, 5, [4]float32{1, 1, 1, 1})
		r.Circle(10, 10, 5, 0, [4]float32{1, 1, 1, 1})
		r.Circle(10, 10, 5, 2, [4]float32{1, 1, 1, 1})
		r.Ellipse(10, 10, 8, 4, 0, [4]float32{1, 1, 1, 1})

		r.Line(1, 1, 100, 100, 1, [4]float32{1, 1, 1, 1})
		r.Line(1, 1, 100, 100, 3, [4]float32{1, 1, 1, 1})
		r.Polygon([][2]float32{{1, 1}, {20, 1}, {10, 20}}, [4]float32{1, 1, 1, 1})
		r.FillRect(0, 0, 0, 0, [4]float32{1, 1, 1, 1})

		r.Shadow(20, 20, 30, 20, 4, 8, 0.5)
		r.BoxShadow([4]float32{10, 10, 40, 30}, 6, 6, [4]float32{0, 0, 0, 0.5}, [4]float32{10, 10, 40, 30}, 6)
		r.Points([][2]float32{{5, 5}}, [][4]float32{{1, 1, 1, 1}}, 2)
		r.DrawText(1, 20, "x", 10, [4]float32{1, 1, 1, 1})

		r.SetClip(2, 2, 20, 20)
		var pm Pixmap
		pm.W, pm.H, pm.PX = 2, 2, []uint32{0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF, 0xFFFFFFFF}
		r.DrawImage(10, 10, 20, 20, &pm, nil, 1, 0)
		r.Mesh([]MeshVertex{{0, 0, 0, 0, 0xFFFFFFFF}, {8, 0, 0, 0, 0xFFFFFFFF}, {0, 8, 0, 0, 0xFFFFFFFF}},
			[]uint16{0, 1, 2}, 0, 0, nil, 10, 10)
		r.EndFrame()

		require.Greater(t, tris, 100)
		require.Equal(t, 1, lines)
		require.Equal(t, 1, points)
		require.Equal(t, 1, texts)
		require.Greater(t, scissor, 1)
	})

	t.Run("StreamFontAndImageExtensions", func(t *testing.T) {
		pm := &Pixmap{W: 4, H: 4, Format: PixmapARGB, PX: make([]uint32, 16)}
		for i := range pm.PX {
			pm.PX[i] = 0xFF000000 | uint32(i)*0x010101
		}
		var gotFont string
		var gotFlags int
		var gotImage *Pixmap
		var gotAlpha float32
		var gotFlagsImg int

		r := NewRaster(64, 64)
		r.AttachSink(&FuncSink{
			FontFunc: func(family string, flags int) { gotFont, gotFlags = family, flags },
			ImageFunc: func(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int) {
				gotImage, gotAlpha, gotFlagsImg = img, alpha, flags
			},
		})

		r.BeginFrame(64, 64)
		r.SetFont("Test, Sans", FontBold)
		r.DrawImage(4, 4, 32, 32, pm, nil, 0.75, ImageNearest)
		r.EndFrame()
		r.DetachSink()

		require.Equal(t, "Test, Sans", gotFont)
		require.Equal(t, FontBold, gotFlags)
		require.Same(t, pm, gotImage)
		require.Equal(t, float32(0.75), gotAlpha)
		require.Equal(t, ImageNearest, gotFlagsImg)
	})

	t.Run("StreamEmptyClipBlocksEmission", func(t *testing.T) {
		var tris, lines, points, texts, images, scissor int
		r := NewRaster(64, 64)
		r.AttachSink(&FuncSink{
			ScissorFunc:   func(x, y, w, h int) { scissor++ },
			TrianglesFunc: func(co [][2]float32, col [][4]float32) { tris++ },
			LinesFunc:     func(co [][2]float32, col [][4]float32) { lines++ },
			PointsFunc:    func(co [][2]float32, col [][4]float32, size float32) { points++ },
			TextFunc:      func(x, y float32, s string, size float32, c [4]float32) { texts++ },
			ImageFunc: func(x, y, w, h float32, img *Pixmap, src *[4]float32, alpha float32, flags int) {
				images++
			},
		})

		r.BeginFrame(64, 64)
		r.SetClip(100, 10, 10, 10) // entirely right of the frame: empty clip
		white := [4]float32{1, 1, 1, 1}

		r.FillRect(0, 0, 10, 10, white)
		r.RoundRect(0, 0, 10, 10, 3, white)
		r.Circle(5, 5, 5, 0, white)
		r.Line(1, 1, 40, 40, 1, white)
		r.Polygon([][2]float32{{0, 0}, {10, 0}, {5, 10}}, white)
		r.Triangles([][2]float32{{0, 0}, {10, 0}, {5, 10}}, [][4]float32{white, white, white})
		r.Points([][2]float32{{5, 5}}, [][4]float32{white}, 2)

		r.DrawText(2, 20, "x", 10, white)
		r.DrawImage(0, 0, 10, 10, &Pixmap{W: 1, H: 1, PX: []uint32{0xFFFFFFFF}}, nil, 1, 0)
		r.Mesh([]MeshVertex{{0, 0, 0, 0, 0xFFFFFFFF}, {8, 0, 0, 0, 0xFFFFFFFF}, {0, 8, 0, 0, 0xFFFFFFFF}},
			[]uint16{0, 1, 2}, 0, 0, nil, 0, 0)
		r.EndFrame()
		r.DetachSink()

		require.Zero(t, tris, "no triangle batch may leak through an empty clip")
		require.Zero(t, lines)
		require.Zero(t, points)
		require.Zero(t, texts)
		require.Zero(t, images)
		require.NotZero(t, scissor) // SetClip itself still reports the state
	})
}

// approxScene covers primitives approximated by sampling or tessellation.
func approxScene(r *Raster) {
	const W, H = 480, 440
	r.BeginFrame(W, H)
	bg := [4]float32{0.16, 0.16, 0.17, 1}
	r.FillRect(0, 0, W, H, bg)
	// a single raw triangle: area AA vs the CPU's pixel-center rule
	tri := [][2]float32{{10, 10}, {80, 100}, {10, 100}}
	tc := [][4]float32{{1, 0, 0, 1}, {0, 1, 0, 1}, {0, 0, 1, 1}}
	r.Triangles(tri, tc)
	panel := [4]float32{0.3, 0.3, 0.32, 1}
	// legacy shadow, with its panel drawn over the interior
	r.Shadow(120, 20, 100, 50, 8, 10, 0.5)
	r.RoundRect(120, 22.5, 100, 50, 8, panel)
	// gaussian CSS shadow with the box over its hole
	r.BoxShadow([4]float32{250, 30, 100, 60}, 8, 6, [4]float32{0.1, 0.1, 0.4, 0.6},
		[4]float32{250, 20, 100, 60}, 8)
	r.RoundRect(250, 30, 100, 60, 8, panel)
	// A hard ring between the shape and its box.
	r.BoxShadow([4]float32{390, 20, 80, 60}, 12, 0, [4]float32{0.9, 0.2, 0.2, 0.8},
		[4]float32{396, 26, 68, 48}, 6)
	r.Sphere(80, 220, 30, [3]float32{-0.5, 0.6, 0.8}, [4]float32{0.6, 0.4, 0.2, 1})
	r.EndFrame()
}

func TestRaster_StreamText(t *testing.T) {
	const W, H = 80, 40
	src := NewRaster(W, H)
	dst := NewRaster(W, H)
	ss := NewSoftwareBackend(dst)
	ss.NoText = true
	src.AttachSink(ss.Sink())

	src.BeginFrame(W, H)
	ok := src.DrawText(4, 20, "sink", 14, [4]float32{1, 1, 1, 1})
	src.EndFrame()
	src.DetachSink()

	require.True(t, ok)
	require.Equal(t, 1, ss.Stats().Texts)

	for _, v := range dst.Pixels() { // no glyphs built in: nothing drawn
		require.Zero(t, v)
	}
}

func TestNewSoftwareBackend(t *testing.T) {
	pm := &Pixmap{W: 4, H: 4, Format: PixmapARGB, PX: make([]uint32, 16)}
	for i := range pm.PX {
		pm.PX[i] = 0xFFFFFFFF
	}
	pm.PX[5] = 0x80204080
	draw := func(r *Raster) {
		r.BeginFrame(80, 80)
		r.DrawImage(3.5, 4.25, 40.5, 33.75, pm, nil, 0.8, 0)
		r.DrawImage(50, 50, 20, 20, pm, nil, 1, ImageNearest)
		r.EndFrame()
	}

	cpu := NewRaster(80, 80)
	draw(cpu)

	src := NewRaster(80, 80)
	dst := NewRaster(80, 80)
	ss := NewSoftwareBackend(dst)
	src.AttachSink(ss.Sink())
	draw(src)
	src.DetachSink()

	require.Equal(t, cpu.Pixels(), dst.Pixels())
}

func TestRaster_StreamMesh(t *testing.T) {
	var events []string
	cur := [4]int{}
	r := NewRaster(64, 64)
	r.AttachSink(&FuncSink{
		ScissorFunc: func(x, y, w, h int) {
			cur = [4]int{x, y, w, h}
			events = append(events, fmt.Sprintf("scissor:%d,%d,%d,%d", x, y, w, h))
		},
		TrianglesFunc: func(co [][2]float32, col [][4]float32) {
			events = append(events, "tris")
			if cur != [4]int{10, 10, 20, 20} {
				events = append(events, fmt.Sprintf("WRONG:%v", cur))
			}
		},
	})

	r.BeginFrame(64, 64)
	r.SetClip(0, 0, 64, 64)

	mv := []MeshVertex{
		{0, 0, 0, 0, 0xFFFFFFFF},
		{40, 0, 0, 0, 0xFFFFFFFF},
		{40, 40, 0, 0, 0xFFFFFFFF},
		{0, 40, 0, 0, 0xFFFFFFFF},
	}
	mi := []uint16{0, 1, 2, 0, 2, 3}
	clip := [4]float32{10, 10, 30, 30}
	r.Mesh(mv, mi, 0, 0, &clip, 0, 0)
	r.EndFrame()
	r.DetachSink()

	require.Equal(t, []string{
		"scissor:0,0,0,0", // SetClip full frame
		"scissor:10,10,20,20",
		"tris",
		"scissor:0,0,0,0", // restored raster clip
	}, events)
}

func TestRaster_StreamImage(t *testing.T) {
	var tris int
	r := NewRaster(32, 32)
	r.AttachSink(&FuncSink{TrianglesFunc: func(co [][2]float32, col [][4]float32) { tris++ }})
	r.BeginFrame(32, 32)
	r.DrawImage(4, 4, 16, 16, &Pixmap{W: 2, H: 2, Format: PixmapARGB, PX: nil}, nil, 1, 0)
	r.DrawImage(4, 4, 16, 16, &Pixmap{
		W: 2, H: 2, Format: PixmapARGB,
		PX: []uint32{0x00112233, 0x00445566, 0x00778899, 0x00AABBCC},
	}, nil, 1, 0)
	r.EndFrame()
	r.DetachSink()
	require.Zero(t, tris, "a transparent or pixel-less image must emit nothing")
}

func TestRaster_StreamBoxShadow(t *testing.T) {
	const W, H = 120, 100
	shadow := func(r *Raster) {
		r.BeginFrame(W, H)
		r.FillRect(0, 0, W, H, [4]float32{0.16, 0.16, 0.17, 1})
		r.BoxShadow([4]float32{10, 10, 80, 60}, 5, 0,
			[4]float32{0.1, 0.1, 0.4, 0.5}, [4]float32{20, 20, 60, 40}, 5)
		r.EndFrame()
	}

	cpu := NewRaster(W, H)
	shadow(cpu)

	src := NewRaster(W, H)
	dst := NewRaster(W, H)
	ss := NewSoftwareBackend(dst)
	src.AttachSink(ss.Sink())
	shadow(src)
	src.DetachSink()

	bad, gross, maxd := diffFrames(cpu.Pixels(), dst.Pixels())
	t.Logf("hard box shadow: %d bad, %d gross, max %d", bad, gross, maxd)
	// the ring interior is a solid alpha; double application would double it
	i := 15*W + 15
	require.Equal(t, cpu.Pixels()[i], dst.Pixels()[i])
	require.LessOrEqual(t, bad, W*H/100)
	require.Zero(t, gross)
}

func TestSoftwareBackend_Sink(t *testing.T) {
	t.Run("clear preserves adjacent pixels and respects scissor", func(t *testing.T) {
		r := NewRaster(65, 32)
		s := NewSoftwareBackend(r).Sink()
		s.BeginFrame(65, 32)
		s.ClearRect(0, 0, 65, 32, [4]float32{0, 0, 1, 1})
		s.ClearRect(3, 5, 24, 19, [4]float32{1, 0, 0, 1})
		s.Scissor(4, 6, 2, 2)
		s.ClearRect(0, 0, 9, 9, [4]float32{0, 1, 0, 1})
		s.EndFrame()
		require.Equal(t, uint32(0xff), px(r, 27, 5))
		require.Equal(t, uint32(0xff0000), px(r, 26, 5))
		require.Equal(t, uint32(0xff0000), px(r, 3, 6))
		require.Equal(t, uint32(0xff00), px(r, 4, 6))
	})
	t.Run("SoftwareBackendEndFrame", func(t *testing.T) {
		src := NewRaster(32, 24)
		dst := NewRaster(32, 24)
		ss := NewSoftwareBackend(dst)
		src.AttachSink(ss.Sink())
		src.BeginFrame(32, 24)
		src.FillRect(2, 2, 10, 10, [4]float32{1, 0, 0, 1})
		src.EndFrame()
		src.DetachSink()
		require.NotEmpty(t, dst.Damage())
	})

	t.Run("SinkDamageHonorsFullFrame", func(t *testing.T) {
		dst := NewRaster(40, 30)
		var regions int
		ss := NewSoftwareBackend(dst)
		ss.Sink().(*FuncSink).EndFrameFunc = func() { regions++ }

		src := NewRaster(40, 30)
		src.AttachSink(ss.Sink())
		src.BeginFrame(40, 30)
		src.SetAlpha(true)
		src.Clear(0, 0, 40, 30)
		src.EndFrameRegion(5, 5, 10, 10) // fullDamage from SetAlpha: must report the full frame

		d := src.Damage()
		require.Len(t, d, 1)
		require.Equal(t, [4]int{0, 0, 40, 30}, d[0])
		require.Equal(t, 1, regions)
		src.DetachSink()
	})

	t.Run("SinkEmptyRegionReportsFullFrame", func(t *testing.T) {
		dst := NewRaster(20, 10)
		ss := NewSoftwareBackend(dst)
		src := NewRaster(20, 10)
		src.AttachSink(ss.Sink())
		src.BeginFrame(20, 10)
		src.EndFrameRegion(3, 3, 0, 5) // An empty region reports the full frame.

		d := src.Damage()
		require.Len(t, d, 1)
		require.Equal(t, [4]int{0, 0, 20, 10}, d[0])
		src.DetachSink()
	})
}

func TestRaster_DetachSink(t *testing.T) {
	r := NewRaster(20, 20)
	r.BeginFrame(20, 20)
	r.AttachSink(&FuncSink{})
	r.FillRect(0, 0, 10, 10, [4]float32{1, 0, 0, 1})
	r.DetachSink()
	r.FillRect(0, 0, 20, 20, [4]float32{0, 1, 0, 1}) // back on the CPU path
	require.Equal(t, uint32(0x0000FF00), px(r, 5, 5))
}
