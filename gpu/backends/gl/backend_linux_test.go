//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Headless parity against the software raster; skips with the EGL diagnostic.

package gl

import (
	"fmt"
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
	"github.com/stretchr/testify/require"
)

const (
	parityW = 64
	parityH = 64
)

// parityScene is the shared input: flat and gradient triangles, a point, a
// line, a nearest-scaled pixmap and one fractional-position text run (the
// software path rounds the pen, the GL path snaps to match).
func parityScene(s gpu.Sink) {
	s.BeginFrame(parityW, parityH)
	s.ClearRect(0, 0, parityW, parityH, [4]float32{0.05, 0.05, 0.05, 1})

	flat := [][2]float32{{6, 6}, {40, 6}, {6, 40}}
	red := [4]float32{1, 0, 0, 1}
	s.Triangles(flat, [][4]float32{red, red, red})

	grad := [][2]float32{{40, 6}, {58, 6}, {58, 24}}
	s.Triangles(grad, [][4]float32{
		{0, 0, 1, 1}, {0, 1, 0, 1}, {1, 0, 1, 1},
	})

	s.Points([][2]float32{{18, 18}}, [][4]float32{{1, 1, 0, 1}}, 6)

	s.Lines([][2]float32{{6, 48}, {58, 48}},
		[][4]float32{{0, 1, 0, 1}, {0, 1, 0, 1}})

	img := &gpu.Pixmap{W: 2, H: 2, PX: []uint32{
		0xFFFF0000, 0xFF00FF00, 0xFF0000FF, 0xFFFFFFFF,
	}}
	s.Image(30, 36, 8, 8, img, nil, 1, gpu.ImageNearest)
	s.Image(40, 38, 8, 8, img, nil, 0.5, gpu.ImageNearest)

	s.Text(6.4, 60.3, "Ag", 9, [4]float32{1, 1, 1, 1})
	s.Font("", int(gpu.TextSnap|gpu.TextLCD))
	s.Text(25, 61, "li", 13, [4]float32{0.85, 0.4, 1, 0.75})
	s.Font("", 0)
	s.Text(40, 60, "a", 9, [4]float32{1, 1, 1, 1})

	_ = s.EndFrame()
}

func TestBackend_Sink(t *testing.T) {
	// TestHeadlessParity renders one scene both ways and compares pixels.
	t.Run("HeadlessParity", func(t *testing.T) {
		back := headlessBackend(t, Config{Width: parityW, Height: parityH})
		defer back.Close()

		info := back.Info()
		t.Logf("headless GL: %s", info)

		parityScene(back.Sink())

		got := make([]uint32, parityW*parityH)
		require.NoError(t, back.ReadFrame(got))

		fw, fh := back.FrameSize()
		require.Equal(t, parityW, fw)
		require.Equal(t, parityH, fh)

		r := gpu.NewRaster(fw, fh)
		r.AttachSink(back.Sink())

		px, ok := r.Sample(12, 10)

		require.True(t, ok)
		require.Equal(t, got[10*fw+12], px)

		ref := gpu.NewRaster(parityW, parityH)
		parityScene(gpu.NewSoftwareBackend(ref).Sink())

		want := ref.Pixels()

		for y := 51; y < 64; y++ {
			for x := 23; x < 48; x++ {
				i := y*parityW + x
				for shift := 0; shift < 24; shift += 8 {
					require.InDelta(t, (want[i]>>shift)&255, (got[i]>>shift)&255, 2, "text at %d,%d", x, y)
				}
			}
		}

		// Edges differ by design (coverage vs binary fill), so match interiors.
		strict, strictMax := compareNonEdge(got, want)
		t.Logf("strict pixels=%d max channel diff=%d", strict, strictMax)
		require.Greater(t, strict, len(got)*6/10, "too few edge-free pixels to compare")
		require.LessOrEqual(t, strictMax, 4, "edge-free pixels must match the software raster")

		mean, bad := frameDiff(got, want)
		t.Logf("mean channel diff %.4f, %d/%d pixels over tolerance", mean, bad, len(got))
		require.Less(t, mean, 2.2, "mean RGB difference against the software raster")
		require.Less(t, float64(bad)/float64(len(got)), 0.08,
			"share of pixels whose worst channel differs by more than 24")

		// Interior probes are outside every antialiased edge, so they must match.
		checkParityProbes(t, got, want)

		// The point and the line must actually be drawn, not just agree on black.
		require.Greater(t, countNear(got, 0xFFFF00, 8), 20, "point coverage")
		require.Greater(t, countNear(want, 0xFFFF00, 8), 12, "point reference coverage")
		require.Greater(t, countGreen(got), 30, "line coverage")
		require.Greater(t, countGreen(want), 30, "line reference coverage")

		// Software centers a 1px line at y-0.5, the shared quad builder at y.
		glY, glN := lineCentroid(got, parityW, 44, 52, 10, 54)
		swY, swN := lineCentroid(want, parityW, 44, 52, 10, 54)
		t.Logf("line centroid gl=%.2f (%d px) sw=%.2f (%d px)", glY, glN, swY, swN)
		require.Greater(t, glN, 30)
		require.Greater(t, swN, 30)
		require.InDelta(t, swY, glY, 1.0, "1px line centroid")
	})

	// TestCapabilitiesHonoursNoText checks the honest text flag without needing
	// pixels; a context failure still skips like the parity test.
	t.Run("NoTextLeavesCallbackUnset", func(t *testing.T) {
		back := headlessBackend(t, Config{NoText: true})
		defer back.Close()

		require.Nil(t, back.sink.TextFunc, "no text callback when text is off")
		require.NotNil(t, back.sink.BeginFrameFunc)
	})

	// TestMeshTextureParity compares the textured mesh sink path with the
	// software raster: identical geometry, texture sampling and alpha.
	t.Run("MeshTextureParity", func(t *testing.T) {
		back := headlessBackend(t, Config{Width: parityW, Height: parityH})
		defer back.Close()

		tex := meshTestTexture()

		defer tex.Free()

		meshTextureScene(back.Sink(), tex)

		got := make([]uint32, parityW*parityH)
		require.NoError(t, back.ReadFrame(got))

		ref := gpu.NewRaster(parityW, parityH)
		meshTextureScene(gpu.NewSoftwareBackend(ref).Sink(), tex)

		want := ref.Pixels()

		mean, bad := frameDiff(got, want)
		t.Logf("mesh parity mean %.4f, %d/%d over tolerance", mean, bad, len(got))
		require.Less(t, mean, 2.0)
		require.Less(t, float64(bad)/float64(len(got)), 0.06)

		strict, strictMax := compareNonEdge(got, want)
		t.Logf("mesh strict pixels=%d max channel diff=%d", strict, strictMax)
		require.Greater(t, strict, len(got)/2)
		// Linear sampling interpolates premultiplied texels on the GPU and
		// straight texels in software; alpha texels drift a little.
		require.LessOrEqual(t, strictMax, 16)
	})

	// TestGlyphAtlasOverlapFallback draws a run whose glyph ink boxes overlap
	// (bold "ffi"): the atlas must decline it and the whole-run mask must match
	// the software raster, whose run mask adds overlapping coverage.
	t.Run("GlyphAtlasOverlapFallback", func(t *testing.T) {
		back := headlessBackend(t, Config{Width: parityW, Height: parityH})
		defer back.Close()

		scene := func(s gpu.Sink) {
			s.BeginFrame(parityW, parityH)
			s.ClearRect(0, 0, parityW, parityH, [4]float32{0.05, 0.05, 0.05, 1})
			s.Font("", gpu.FontBold)
			s.Text(3.4, 30.3, "ffi", 13, [4]float32{1, 1, 1, 1})
			s.Font("", 0)
			require.NoError(t, s.EndFrame())
		}
		scene(back.Sink())
		require.Zero(t, back.atlas.Len(), "overlapping ink takes the whole-run fallback")
		require.Empty(t, back.atlasPages)

		got := make([]uint32, parityW*parityH)
		require.NoError(t, back.ReadFrame(got))

		ref := gpu.NewRaster(parityW, parityH)
		scene(gpu.NewSoftwareBackend(ref).Sink())

		want := ref.Pixels()

		maxDiff, diff := rgbDiff(got, want)
		t.Logf("overlap run: max channel diff %d, differing channels %d", maxDiff, diff)
		// The fallback draws the raster's own mask; only the usual one-step
		// blend rounding at ink edges separates it from the software blit (the
		// atlas path differed by up to 24 on these overlapping glyphs).
		require.LessOrEqual(t, maxDiff, 1, "the whole-run mask matches the raster")

		strict, strictMax := compareNonEdge(got, want)
		t.Logf("overlap run: strict pixels=%d max channel diff=%d", strict, strictMax)
		require.Greater(t, strict, len(got)/2)
		require.Zero(t, strictMax, "edge-free pixels match the raster exactly")
		require.Greater(t, countBright(got), 40, "text drew")
	})

	// TestGlyphAtlasDisjointInkKeepsAtlas draws bold "T.", whose glyph boxes
	// intersect but whose ink is disjoint: the atlas must still draw it.
	t.Run("GlyphAtlasDisjointInkKeepsAtlas", func(t *testing.T) {
		back := headlessBackend(t, Config{Width: parityW, Height: parityH})
		defer back.Close()

		scene := func(s gpu.Sink) {
			s.BeginFrame(parityW, parityH)
			s.ClearRect(0, 0, parityW, parityH, [4]float32{0.05, 0.05, 0.05, 1})
			s.Font("", gpu.FontBold)
			s.Text(3.4, 30.3, "T.", 13, [4]float32{1, 1, 1, 1})
			s.Font("", 0)
			require.NoError(t, s.EndFrame())
		}
		scene(back.Sink())
		require.Positive(t, back.atlas.Len(), "box overlap without shared ink keeps the atlas")

		got := make([]uint32, parityW*parityH)
		require.NoError(t, back.ReadFrame(got))

		ref := gpu.NewRaster(parityW, parityH)
		scene(gpu.NewSoftwareBackend(ref).Sink())

		want := ref.Pixels()

		strict, strictMax := compareNonEdge(got, want)
		t.Logf("disjoint ink: strict pixels=%d max channel diff=%d", strict, strictMax)
		require.Greater(t, strict, len(got)/2)
		require.Zero(t, strictMax, "edge-free pixels match the raster exactly")
		require.Greater(t, countBright(got), 40, "text drew")
	})

	// raster and requires glyph interiors to line up.
	t.Run("GlyphAtlasParity", func(t *testing.T) {
		back := headlessBackend(t, Config{Width: parityW, Height: parityH})
		defer back.Close()

		textAtlasScene(back.Sink())
		require.Positive(t, back.atlas.Len(), "the atlas path cached glyphs")
		require.NotEmpty(t, back.atlasPages)

		got := make([]uint32, parityW*parityH)
		require.NoError(t, back.ReadFrame(got))

		ref := gpu.NewRaster(parityW, parityH)
		textAtlasScene(gpu.NewSoftwareBackend(ref).Sink())

		want := ref.Pixels()

		mean, bad := frameDiff(got, want)
		t.Logf("atlas text mean %.4f, %d/%d over tolerance", mean, bad, len(got))
		require.Less(t, mean, 2.2)
		require.Less(t, float64(bad)/float64(len(got)), 0.08)

		strict, strictMax := compareNonEdge(got, want)
		t.Logf("atlas text strict pixels=%d max channel diff=%d", strict, strictMax)
		require.Greater(t, strict, len(got)/2)
		require.LessOrEqual(t, strictMax, 4)

		glText := countBright(got)
		swText := countBright(want)
		t.Logf("atlas text coverage gl=%d sw=%d", glText, swText)
		require.Greater(t, swText, 40)
		require.InDelta(t, swText, glText, float64(swText)/4)
	})

	t.Run("TwoBackendsRebindContext", func(t *testing.T) {
		const w, h = 8, 8

		rt := gpu.NewRuntime()
		defer rt.Close()

		cfg := Config{Runtime: rt, Width: w, Height: h}
		a := headlessBackend(t, cfg)

		defer a.Close()

		b := headlessBackend(t, cfg)

		defer b.Close()

		clearTo := func(s gpu.Sink, c [4]float32) { s.ClearRect(0, 0, w, h, c) }
		red, green := [4]float32{1, 0, 0, 1}, [4]float32{0, 1, 0, 1}

		// b is current when a's frame ends: a must rebind before replaying.
		a.Sink().BeginFrame(w, h)
		clearTo(a.Sink(), red)
		require.NoError(t, a.Sink().EndFrame())

		aPix := make([]uint32, w*h)
		require.NoError(t, a.ReadFrame(aPix))
		require.Equal(t, uint32(0x00FF0000), aPix[0], "a keeps its own red frame")

		b.Sink().BeginFrame(w, h)
		clearTo(b.Sink(), green)
		require.NoError(t, b.Sink().EndFrame())

		bPix := make([]uint32, w*h)
		require.NoError(t, b.ReadFrame(bPix))
		require.Equal(t, uint32(0x0000FF00), bPix[0], "b keeps its own green frame")

		// closing a while b is current must not delete b's equally-named objects.
		a.Close()
		b.Sink().BeginFrame(w, h)
		clearTo(b.Sink(), green)
		require.NoError(t, b.Sink().EndFrame())
		require.NoError(t, b.ReadFrame(bPix))
		require.Equal(t, uint32(0x0000FF00), bPix[0], "b survives a's teardown")
	})
}

func checkParityProbes(t *testing.T, got, want []uint32) {
	t.Helper()

	probes := []struct {
		name string
		x, y int
	}{
		{"flat triangle", 12, 12},
		{"gradient interior", 56, 8},
		{"background", 2, 62},
		{"image red block", 32, 38},
		{"image green block", 35, 38},
		{"image blue block", 32, 42},
		{"image half alpha", 42, 40},
	}
	for _, p := range probes {
		gotRGB := got[p.y*parityW+p.x] & 0xFFFFFF
		wantRGB := want[p.y*parityW+p.x] & 0xFFFFFF
		what := fmt.Sprintf("%s at (%d,%d): gl=#%06X sw=#%06X", p.name, p.x, p.y, gotRGB, wantRGB)
		require.InDelta(t, int(wantRGB>>16&0xFF), int(gotRGB>>16&0xFF), 4, what+" red")
		require.InDelta(t, int(wantRGB>>8&0xFF), int(gotRGB>>8&0xFF), 4, what+" green")
		require.InDelta(t, int(wantRGB&0xFF), int(gotRGB&0xFF), 4, what+" blue")
	}
}

// compareNonEdge returns non-edge pixel count and worst channel diff.
func compareNonEdge(a, b []uint32) (count, worst int) {
	w := parityW
	h := min(len(a), len(b)) / w

	for y := range h {
		for x := range w {
			if parityEdge(a, x, y, h) || parityEdge(b, x, y, h) {
				continue
			}

			i := y*w + x
			count++

			for s := 0; s < 24; s += 8 {
				if d := abs(int(a[i]>>s&0xFF) - int(b[i]>>s&0xFF)); d > worst {
					worst = d
				}
			}
		}
	}

	return count, worst
}

func parityEdge(px []uint32, x, y, h int) bool {
	w := parityW

	i := y*w + x
	for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		nx, ny := x+d[0], y+d[1]
		if nx < 0 || ny < 0 || nx >= w || ny >= h {
			continue
		}

		j := ny*w + nx
		for s := 0; s < 24; s += 8 {
			if abs(int(px[i]>>s&0xFF)-int(px[j]>>s&0xFF)) > 8 {
				return true
			}
		}
	}

	return false
}

// lineCentroid returns the green band's vertical center of mass in a box.
func lineCentroid(px []uint32, w, y0, y1, x0, x1 int) (float64, int) {
	var sum float64

	n := 0

	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			v := px[y*w+x]
			g := int(v >> 8 & 0xFF)
			r := int(v >> 16 & 0xFF)
			b := int(v & 0xFF)

			if g > 128 && r < 32 && b < 32 {
				sum += float64(y) + 0.5
				n++
			}
		}
	}

	if n == 0 {
		return 0, 0
	}

	return sum / float64(n), n
}

// frameDiff returns mean RGB diff and the count over 24 per channel.
func frameDiff(a, b []uint32) (mean float64, bad int) {
	n := min(len(a), len(b))

	var sum int64

	for i := range n {
		ar, ag, ab := int(a[i]>>16&0xFF), int(a[i]>>8&0xFF), int(a[i]&0xFF)
		br, bg, bb := int(b[i]>>16&0xFF), int(b[i]>>8&0xFF), int(b[i]&0xFF)
		dr, dg, db := abs(ar-br), abs(ag-bg), abs(ab-bb)

		sum += int64(dr + dg + db)

		if max(dr, max(dg, db)) > 24 {
			bad++
		}
	}

	if n == 0 {
		return 0, 0
	}

	return float64(sum) / float64(n*3), bad
}

// countGreen counts the covered line pixels in either coverage convention.
func countGreen(px []uint32) int {
	n := 0

	for _, v := range px {
		if v>>8&0xFF > 100 && v>>16&0xFF < 40 && v&0xFF < 40 {
			n++
		}
	}

	return n
}

// countNear counts pixels within tolerance of an RGB triple.
func countNear(px []uint32, rgb uint32, tol int) int {
	n := 0

	for _, v := range px {
		dr := abs(int(v>>16&0xFF) - int(rgb>>16&0xFF))
		dg := abs(int(v>>8&0xFF) - int(rgb>>8&0xFF))
		db := abs(int(v&0xFF) - int(rgb&0xFF))

		if max(dr, max(dg, db)) <= tol {
			n++
		}
	}

	return n
}

func abs(v int) int {
	if v < 0 {
		return -v
	}

	return v
}

// meshTextureScene draws one nearest, one linear and one untextured mesh,
// plus a clipped mesh, through the shared sink contract.
func meshTextureScene(s gpu.Sink, tex *gpu.Texture) {
	s.BeginFrame(parityW, parityH)
	s.ClearRect(0, 0, parityW, parityH, [4]float32{0.05, 0.1, 0.15, 1})

	v := []gpu.MeshVertex{
		{X: 2, Y: 2, U: 0, V: 0, Col: 0xFFFFFFFF},
		{X: 30, Y: 2, U: 1, V: 0, Col: 0xFFFFFFFF},
		{X: 30, Y: 30, U: 1, V: 1, Col: 0x80FFFFFF},
		{X: 2, Y: 30, U: 0, V: 1, Col: 0x80FFFFFF},
	}
	idx := []uint32{0, 1, 2, 0, 2, 3}

	s.Mesh(v, idx, tex, gpu.MeshNearest, 4, 4)
	s.Mesh(v, idx, tex, 0, 22, 20)
	s.Mesh(v, idx, nil, 0, 40, 32)

	s.Scissor(4, 34, 8, 20)
	s.Mesh(v, idx, tex, gpu.MeshNearest, 4, 34)
	s.Scissor(0, 0, 0, 0)

	_ = s.EndFrame()
}

// meshTestTexture is a 4x2 pattern with per-texel alpha: red, green, blue,
// yellow, cyan, magenta, purple and half-alpha red.
func meshTestTexture() *gpu.Texture {
	return gpu.NewTexture(4, 2, []byte{
		255, 0, 0, 255, 0, 255, 0, 200, 0, 0, 255, 128, 255, 255, 0, 64,
		0, 255, 255, 255, 255, 0, 255, 160, 80, 160, 255, 96, 255, 128, 0, 32,
	}, 0)
}

// textAtlasScene draws several fractional-pen runs in the three styles so
// the per-glyph atlas sees phases, synthetic bold and synthetic italic.
func textAtlasScene(s gpu.Sink) {
	s.BeginFrame(parityW, parityH)
	s.ClearRect(0, 0, parityW, parityH, [4]float32{0.05, 0.05, 0.05, 1})

	white := [4]float32{1, 1, 1, 1}

	s.Font("", 0)
	s.Text(3.4, 14.3, "Agy", 13, white)
	s.Font("", gpu.FontBold)
	s.Text(2.2, 32.7, "WjQ", 14, [4]float32{1, 0.8, 0.2, 0.8})
	s.Font("", gpu.FontItalic)
	s.Text(18.5, 54.2, "fi 2", 11, [4]float32{0.4, 0.9, 1, 1})

	s.Font("", 0)

	_ = s.EndFrame()
}

// TestGlyphAtlasParity checks the per-glyph atlas against the software

func TestNewWithConfig(t *testing.T) {
	t.Run("requires display owner", func(t *testing.T) {
		_, err := NewWithConfig(Config{})
		require.ErrorIs(t, err, gpu.ErrNoRuntime)
	})

	t.Run("TargetBeyondDevice", func(t *testing.T) {
		back := headlessBackend(t, Config{})
		defer back.Close()

		back.Sink().BeginFrame(back.maxTexDim+1, 1)
		require.ErrorContains(t, back.Err(), "unsupported target size")
	})

	// TestGlyphAtlasFallback forces packing to fail and checks the whole-run
	// mask still draws.
	t.Run("GlyphAtlasFallback", func(t *testing.T) {
		back := headlessBackend(t, Config{Width: parityW, Height: parityH})
		defer back.Close()

		back.atlas = frame.NewGlyphAtlas(1) // no glyph fits

		textAtlasScene(back.Sink())

		got := make([]uint32, parityW*parityH)
		require.NoError(t, back.ReadFrame(got))
		require.Zero(t, back.atlas.Len(), "fallback caches no glyphs")
		require.Greater(t, countBright(got), 40,
			"the whole-run mask still paints")
	})

	// TestGlyphAtlasChurn rolls small atlas pages, keeps drawing after they
	// fill (fallback), and never grows past the page cap.
	t.Run("GlyphAtlasChurn", func(t *testing.T) {
		back := headlessBackend(t, Config{Width: 96, Height: 64, AtlasSize: 24})
		defer back.Close()

		white := [4]float32{1, 1, 1, 1}

		for frame := range 8 {
			s := back.Sink()
			s.BeginFrame(96, 64)
			s.ClearRect(0, 0, 96, 64, [4]float32{0, 0, 0, 1})

			for i := range 8 {
				txt := string(rune('A'+i)) + string(rune('a'+frame))
				s.Text(float32(2+i*11)+float32(frame%3)*0.3, 30, txt, 13, white)
			}

			require.NoError(t, s.EndFrame())

			px := make([]uint32, 96*64)
			require.NoError(t, back.ReadFrame(px))
			require.Positive(t, countBright(px), "frame %d text", frame)
		}

		require.Positive(t, back.atlas.Len())
		require.Greater(t, len(back.atlas.Pages), 1, "small pages roll over")
		require.LessOrEqual(t, len(back.atlas.Pages), back.atlas.MaxPages)
	})

	// TestMeshTextureUpdate uploads the same texture again after an update
	// and evicts through more textures than the cache holds.
	t.Run("MeshTextureUpdate", func(t *testing.T) {
		back := headlessBackend(t, Config{MaxTextures: 3})
		defer back.Close()

		tex := gpu.NewTexture(1, 1, []byte{255, 0, 0, 255}, 0)

		defer tex.Free()

		draw := func() uint32 {
			s := back.Sink()
			s.BeginFrame(16, 16)
			s.ClearRect(0, 0, 16, 16, [4]float32{0, 0, 0, 1})

			v := []gpu.MeshVertex{
				{X: 0, Y: 0, U: 0, V: 0, Col: 0xFFFFFFFF},
				{X: 16, Y: 0, U: 1, V: 0, Col: 0xFFFFFFFF},
				{X: 16, Y: 16, U: 1, V: 1, Col: 0xFFFFFFFF},
				{X: 0, Y: 16, U: 0, V: 1, Col: 0xFFFFFFFF},
			}

			for range 5 {
				other := gpu.NewTexture(1, 1, []byte{0, 0, 255, 255}, 0)
				s.Mesh(v, []uint32{0, 1, 2}, other, 0, 0, 0)
				other.Free()
			}

			s.Mesh(v, []uint32{0, 1, 2, 0, 2, 3}, tex, gpu.MeshNearest, 0, 0)
			require.NoError(t, s.EndFrame())

			px := make([]uint32, 16*16)
			require.NoError(t, back.ReadFrame(px))

			return px[8*16+8] & 0xFFFFFF
		}
		require.Equal(t, uint32(0xFF0000), draw())
		require.True(t, tex.Update(0, 0, 1, 1, []byte{0, 255, 0, 255}, 0))
		require.Equal(t, uint32(0x00FF00), draw(), "updated texture contents are re-uploaded")
	})

	t.Run("ImageCacheKeysFilter", func(t *testing.T) {
		back := headlessBackend(t, Config{})
		defer back.Close()

		img := &gpu.Pixmap{W: 1, H: 1, Key: gpu.NewPixmapKey(), PX: []uint32{0xFFFFFFFF}}
		s := back.Sink()
		s.BeginFrame(8, 8)
		s.Image(0, 0, 4, 4, img, nil, 1, gpu.ImageNearest)
		s.Image(4, 4, 4, 4, img, nil, 1, 0)
		require.NoError(t, s.EndFrame())
		require.Equal(t, 2, back.images.Len())
	})
}

// countBright counts pixels with all three channels above 64.
func countBright(px []uint32) int {
	n := 0

	for _, v := range px {
		if v>>16&0xFF > 64 && v>>8&0xFF > 64 && v&0xFF > 64 {
			n++
		}
	}

	return n
}

func TestBackend_ReadFrame(t *testing.T) {
	b, err := New(gpu.NewRuntime())
	if err != nil {
		t.Skipf("no native GL context: %v", err)
	}
	defer b.Close()

	const w, h = 64, 32

	white := [4]float32{1, 1, 1, 1}
	r := gpu.NewRaster(w, h)
	r.AttachSink(b.Sink())

	r.BeginFrame(w, h)
	r.Clear(0, 0, w, h)
	r.SetFont("", gpu.FontUnderline)
	r.DrawText(2, 20, "   ", 16, white)
	require.NoError(t, r.EndFrame())

	got := make([]uint32, w*h)
	require.NoError(t, b.ReadFrame(got))

	cpu := gpu.NewRaster(w, h)
	cpu.SetFont("", gpu.FontUnderline)
	cpu.DrawText(2, 20, "   ", 16, white)

	want := 0

	for _, v := range cpu.Pixels() {
		if v != 0 {
			want++
		}
	}

	require.NotZero(t, want, "the software raster underlines spaces")

	have := 0

	for _, v := range got {
		if v != 0 {
			have++
		}
	}

	require.NotZero(t, have, "GL must keep the underline flag, as software does")

	t.Run("PendingDrawError", func(t *testing.T) {
		back := headlessBackend(t, Config{Width: w, Height: h})
		defer back.Close()

		parityScene(back.Sink())

		getError := back.gl.getError

		back.gl.getError = func() uint32 {
			back.gl.getError = getError

			return 0x0502
		}

		px := make([]uint32, parityW*parityH)
		err := back.ReadFrame(px)
		require.ErrorContains(t, err, "0x0502")
		require.ErrorIs(t, back.ReadFrame(px), err)

		parityScene(back.Sink())
		require.NoError(t, back.ReadFrame(px))
	})
}

// TestBackend_SurfaceAttached checks the surface contract on a headless
// backend: nothing attached, readback and present refuse, detach is a no-op
// and an attach without a window fails.
func TestBackend_SurfaceAttached(t *testing.T) {
	back, err := NewWithConfig(Config{Runtime: gpu.NewRuntime(), Width: 16, Height: 16})
	if err != nil {
		t.Skipf("no native GL context: %v", err)
	}
	defer back.Close()

	require.False(t, back.SurfaceAttached())

	got := make([]uint32, 16*16)

	require.ErrorIs(t, back.Present(), ErrNoWindowSurface)
	require.ErrorIs(t, back.ReadSurfacePixels(got), ErrNoWindowSurface)
	require.Error(t, back.AttachWindow(0, 0, 16, 16), "no window on a headless display")

	back.Detach()
	require.False(t, back.SurfaceAttached())
	require.ErrorIs(t, back.Present(), ErrNoWindowSurface)
}

// TestBackend_AttachWindow rejects an attach when the backend was
// created on a headless EGL display.
func TestBackend_AttachWindow(t *testing.T) {
	back, err := NewWithConfig(Config{Runtime: gpu.NewRuntime(), Width: 16, Height: 16})
	if err != nil {
		t.Skipf("no native GL context: %v", err)
	}
	defer back.Close()

	require.ErrorIs(t, back.AttachWindow(0, 1, 16, 16), ErrNoWindowSurface)
	require.False(t, back.SurfaceAttached())
}

func headlessBackend(t *testing.T, cfg Config) *Backend {
	t.Helper()

	if cfg.Runtime == nil {
		cfg.Runtime = gpu.NewRuntime()
		t.Cleanup(cfg.Runtime.Close)
	}

	b, err := NewWithConfig(cfg)
	if err != nil {
		t.Skipf("no native GL context: %v", err)
	}

	return b
}

func rgbDiff(got, want []uint32) (worst, count int) {
	for i := range got {
		for shift := 0; shift < 24; shift += 8 {
			d := abs(int(got[i]>>shift&255) - int(want[i]>>shift&255))

			worst = max(worst, d)

			if d != 0 {
				count++
			}
		}
	}

	return worst, count
}
