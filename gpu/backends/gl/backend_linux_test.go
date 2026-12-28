//go:build !android

// SPDX-License-Identifier: GPL-3.0-or-later

// Headless parity against the software raster; skips with the EGL diagnostic.

package gl

import (
	"fmt"
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/parity"
	"github.com/stretchr/testify/require"
)

func TestBackend_Sink(t *testing.T) {
	t.Run("LargeRoundedBoxEdge", func(t *testing.T) {
		back := headlessBackend(t, Config{Width: 16, Height: 16})
		defer back.Close()

		r := gpu.NewRaster(16, 16)
		r.AttachSink(back.Sink())
		r.BeginFrame(16, 16)
		r.Clear(0, 0, 16, 16)
		r.RoundRect(3, 0, 1<<26, 16, 1, [4]float32{1, 1, 1, 1})
		require.NoError(t, r.EndFrame())

		got := make([]uint32, 16*16)
		require.NoError(t, back.ReadFrame(got))
		require.Zero(t, got[8*16+2])
		require.Equal(t, uint32(0xffffff), got[8*16+3])
	})

	t.Run("RoundedBoxes", func(t *testing.T) {
		back := headlessBackend(t, Config{Width: 16, Height: 32})
		defer back.Close()

		ref := gpu.NewRaster(parity.Width, parity.Height)
		src := gpu.NewRaster(parity.Width, parity.Height)
		src.AttachSink(back.Sink())
		require.NoError(t, parity.RoundedBoxes(ref))

		instanced := back.gl.drawArraysInstanced != 0
		require.Equal(t, instanced, back.boxProg != 0)
		require.Equal(t, instanced || back.boxLoc >= 0, back.sink.RoundedRectFunc != nil)

		got := make([]uint32, parity.Width*parity.Height)

		if back.sink.RoundedRectFunc != nil {
			require.NoError(t, parity.RoundedBoxes(src))

			if instanced {
				require.Len(t, back.batch.Data(), 4*frame.RoundedBytes+6*frame.VertexBytes)
				require.Len(t, back.batch.Draws(), 4)
				require.Equal(t, frame.DrawRounded, back.batch.Draws()[1].Kind)
				require.Equal(t, 3, back.batch.Draws()[1].Count)
			} else {
				require.Len(t, back.batch.Data(), 30*frame.VertexBytes)
			}

			require.NoError(t, back.ReadFrame(got))

			worst, _ := parity.RGBDiff(got, ref.Pixels())
			t.Logf("rounded box max RGB difference: %d", worst)
			require.LessOrEqual(t, worst, 3)
		}

		back.sink.RoundedRectFunc = nil

		require.NoError(t, parity.RoundedBoxes(src))
		require.Greater(t, len(back.batch.Data())/frame.VertexBytes, 30)
		require.NoError(t, back.ReadFrame(got))

		center := 11*parity.Width + 52
		diff, _ := parity.RGBDiff(got[center:center+1], ref.Pixels()[center:center+1])
		require.LessOrEqual(t, diff, 1)
		require.Zero(t, got[3*parity.Width+44], "rounded corner")
		require.Zero(t, got[51*parity.Width+4], "scissor excludes the left edge")
		require.NotZero(t, got[51*parity.Width+5], "gradient inside the clip")
	})

	// TestHeadlessParity renders one scene both ways and compares pixels.
	t.Run("HeadlessParity", func(t *testing.T) {
		back := headlessBackend(t, Config{Width: parity.Width, Height: parity.Height})
		defer back.Close()

		info := back.Info()
		t.Logf("headless GL: %s", info)

		require.NoError(t, parity.Scene(back.Sink()))

		got := make([]uint32, parity.Width*parity.Height)
		require.NoError(t, back.ReadFrame(got))

		fw, fh := back.FrameSize()
		require.Equal(t, parity.Width, fw)
		require.Equal(t, parity.Height, fh)

		r := gpu.NewRaster(fw, fh)
		r.AttachSink(back.Sink())

		px, ok := r.Sample(12, 10)

		require.True(t, ok)
		require.Equal(t, got[10*fw+12], px)

		ref := gpu.NewRaster(parity.Width, parity.Height)
		require.NoError(t, parity.Scene(gpu.NewSoftwareBackend(ref).Sink()))

		want := ref.Pixels()

		for y := 51; y < 64; y++ {
			for x := 23; x < 48; x++ {
				i := y*parity.Width + x
				for shift := 0; shift < 24; shift += 8 {
					require.InDelta(t, (want[i]>>shift)&255, (got[i]>>shift)&255, 2, "text at %d,%d", x, y)
				}
			}
		}

		// Edges differ by design (coverage vs binary fill), so match interiors.
		strict, strictMax := parity.CompareNonEdge(got, want)
		t.Logf("strict pixels=%d max channel diff=%d", strict, strictMax)
		require.Greater(t, strict, len(got)*6/10, "too few edge-free pixels to compare")
		require.LessOrEqual(t, strictMax, 4, "edge-free pixels must match the software raster")

		mean, bad := parity.FrameDiff(got, want)
		t.Logf("mean channel diff %.4f, %d/%d pixels over tolerance", mean, bad, len(got))
		require.Less(t, mean, 2.2, "mean RGB difference against the software raster")
		require.Less(t, float64(bad)/float64(len(got)), 0.08,
			"share of pixels whose worst channel differs by more than 24")

		// Interior probes are outside every antialiased edge, so they must match.
		checkParityProbes(t, got, want)

		// The point and the line must actually be drawn, not just agree on black.
		require.Greater(t, parity.CountNear(got, 0xFFFF00, 8), 20, "point coverage")
		require.Greater(t, parity.CountNear(want, 0xFFFF00, 8), 12, "point reference coverage")
		require.Greater(t, countGreen(got), 30, "line coverage")
		require.Greater(t, countGreen(want), 30, "line reference coverage")

		// Software centers a 1px line at y-0.5, the shared quad builder at y.
		glY, glN := parity.LineCentroid(got)
		swY, swN := parity.LineCentroid(want)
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
		back := headlessBackend(t, Config{Width: parity.Width, Height: parity.Height})
		defer back.Close()

		tex := parity.Texture()

		defer tex.Free()

		require.NoError(t, parity.Mesh(back.Sink(), tex))

		got := make([]uint32, parity.Width*parity.Height)
		require.NoError(t, back.ReadFrame(got))

		ref := gpu.NewRaster(parity.Width, parity.Height)
		require.NoError(t, parity.Mesh(gpu.NewSoftwareBackend(ref).Sink(), tex))

		want := ref.Pixels()

		mean, bad := parity.FrameDiff(got, want)
		t.Logf("mesh parity mean %.4f, %d/%d over tolerance", mean, bad, len(got))
		require.Less(t, mean, 2.0)
		require.Less(t, float64(bad)/float64(len(got)), 0.06)

		strict, strictMax := parity.CompareNonEdge(got, want)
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
		back := headlessBackend(t, Config{Width: parity.Width, Height: parity.Height})
		defer back.Close()

		require.NoError(t, parity.Bold(back.Sink(), "ffi"))
		require.Zero(t, back.atlas.Len(), "overlapping ink takes the whole-run fallback")
		require.Empty(t, back.atlasPages)

		got := make([]uint32, parity.Width*parity.Height)
		require.NoError(t, back.ReadFrame(got))

		ref := gpu.NewRaster(parity.Width, parity.Height)
		require.NoError(t, parity.Bold(gpu.NewSoftwareBackend(ref).Sink(), "ffi"))

		want := ref.Pixels()

		maxDiff, diff := parity.RGBDiff(got, want)
		t.Logf("overlap run: max channel diff %d, differing channels %d", maxDiff, diff)
		// The fallback draws the raster's own mask; only the usual one-step
		// blend rounding at ink edges separates it from the software blit (the
		// atlas path differed by up to 24 on these overlapping glyphs).
		require.LessOrEqual(t, maxDiff, 1, "the whole-run mask matches the raster")

		strict, strictMax := parity.CompareNonEdge(got, want)
		t.Logf("overlap run: strict pixels=%d max channel diff=%d", strict, strictMax)
		require.Greater(t, strict, len(got)/2)
		require.Zero(t, strictMax, "edge-free pixels match the raster exactly")
		require.Greater(t, parity.CountBright(got), 40, "text drew")
	})

	// TestGlyphAtlasDisjointInkKeepsAtlas draws bold "T.", whose glyph boxes
	// intersect but whose ink is disjoint: the atlas must still draw it.
	t.Run("GlyphAtlasDisjointInkKeepsAtlas", func(t *testing.T) {
		back := headlessBackend(t, Config{Width: parity.Width, Height: parity.Height})
		defer back.Close()

		require.NoError(t, parity.Bold(back.Sink(), "T."))
		require.Positive(t, back.atlas.Len(), "box overlap without shared ink keeps the atlas")

		got := make([]uint32, parity.Width*parity.Height)
		require.NoError(t, back.ReadFrame(got))

		ref := gpu.NewRaster(parity.Width, parity.Height)
		require.NoError(t, parity.Bold(gpu.NewSoftwareBackend(ref).Sink(), "T."))

		want := ref.Pixels()

		strict, strictMax := parity.CompareNonEdge(got, want)
		t.Logf("disjoint ink: strict pixels=%d max channel diff=%d", strict, strictMax)
		require.Greater(t, strict, len(got)/2)
		require.Zero(t, strictMax, "edge-free pixels match the raster exactly")
		require.Greater(t, parity.CountBright(got), 40, "text drew")
	})

	t.Run("GlyphAtlasParity", func(t *testing.T) {
		back := headlessBackend(t, Config{Width: parity.Width, Height: parity.Height})
		defer back.Close()

		require.NoError(t, parity.TextAtlas(back.Sink()))
		require.Positive(t, back.atlas.Len(), "the atlas path cached glyphs")
		require.NotEmpty(t, back.atlasPages)

		got := make([]uint32, parity.Width*parity.Height)
		require.NoError(t, back.ReadFrame(got))

		ref := gpu.NewRaster(parity.Width, parity.Height)
		require.NoError(t, parity.TextAtlas(gpu.NewSoftwareBackend(ref).Sink()))

		want := ref.Pixels()

		mean, bad := parity.FrameDiff(got, want)
		t.Logf("atlas text mean %.4f, %d/%d over tolerance", mean, bad, len(got))
		require.Less(t, mean, 2.2)
		require.Less(t, float64(bad)/float64(len(got)), 0.08)

		strict, strictMax := parity.CompareNonEdge(got, want)
		t.Logf("atlas text strict pixels=%d max channel diff=%d", strict, strictMax)
		require.Greater(t, strict, len(got)/2)
		require.LessOrEqual(t, strictMax, 4)

		glText := parity.CountBright(got)
		swText := parity.CountBright(want)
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

	for _, p := range parity.Probes() {
		gotRGB := got[p.Y*parity.Width+p.X] & 0xFFFFFF
		wantRGB := want[p.Y*parity.Width+p.X] & 0xFFFFFF
		what := fmt.Sprintf("%s at (%d,%d): gl=#%06X sw=#%06X", p.Name, p.X, p.Y, gotRGB, wantRGB)
		require.InDelta(t, int(wantRGB>>16&0xFF), int(gotRGB>>16&0xFF), 4, what+" red")
		require.InDelta(t, int(wantRGB>>8&0xFF), int(gotRGB>>8&0xFF), 4, what+" green")
		require.InDelta(t, int(wantRGB&0xFF), int(gotRGB&0xFF), 4, what+" blue")
	}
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
		back := headlessBackend(t, Config{Width: parity.Width, Height: parity.Height})
		defer back.Close()

		back.atlas = frame.NewGlyphAtlas(1) // no glyph fits

		require.NoError(t, parity.TextAtlas(back.Sink()))

		got := make([]uint32, parity.Width*parity.Height)
		require.NoError(t, back.ReadFrame(got))
		require.Zero(t, back.atlas.Len(), "fallback caches no glyphs")
		require.Greater(t, parity.CountBright(got), 40,
			"the whole-run mask still paints")
	})

	// TestGlyphAtlasChurn rolls small atlas pages, keeps drawing after they
	// fill (fallback), and never grows past the page cap.
	t.Run("GlyphAtlasChurn", func(t *testing.T) {
		back := headlessBackend(t, Config{Width: 96, Height: 64, AtlasSize: 24})
		defer back.Close()

		for frame := range 8 {
			require.NoError(t, parity.AtlasChurn(back.Sink(), frame))

			px := make([]uint32, 96*64)
			require.NoError(t, back.ReadFrame(px))
			require.Positive(t, parity.CountBright(px), "frame %d text", frame)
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
			require.NoError(t, parity.MeshChurn(back.Sink(), tex))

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

		require.NoError(t, parity.Scene(back.Sink()))

		getError := back.gl.getError

		back.gl.getError = func() uint32 {
			back.gl.getError = getError

			return 0x0502
		}

		px := make([]uint32, parity.Width*parity.Height)
		err := back.ReadFrame(px)
		require.ErrorContains(t, err, "0x0502")
		require.ErrorIs(t, back.ReadFrame(px), err)

		require.NoError(t, parity.Scene(back.Sink()))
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
