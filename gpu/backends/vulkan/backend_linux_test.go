//go:build linux && !js

// SPDX-License-Identifier: GPL-3.0-or-later

// Headless parity against the software raster; skips with the loader
// diagnostic when no Vulkan device is present. The size test pins the
// struct ABI that the purego calls depend on.

package vulkan

import (
	"bytes"
	"fmt"
	"image"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"unsafe"

	"github.com/stretchr/testify/require"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/frame"
	"github.com/emad-elsaid/rasm/gpu/backends/internal/parity"
)

func TestBackend_MappedMemoryType(t *testing.T) {
	const host = vkMemoryPropertyHostVisible | vkMemoryPropertyHostCoherent

	b := &Backend{}

	b.memProp.MemoryTypeCount = 3
	b.memProp.MemoryTypes[0].PropertyFlags = vkMemoryPropertyHostVisible | vkMemoryPropertyHostCached
	b.memProp.MemoryTypes[1].PropertyFlags = host
	b.memProp.MemoryTypes[2].PropertyFlags = host | vkMemoryPropertyHostCached

	for _, tt := range []struct {
		name              string
		bits, usage, want uint32
	}{
		{"prefer cached readback", 7, vkBufferUsageTransferDst, 2},
		{"uncached fallback", 3, vkBufferUsageTransferDst, 1},
		{"upload", 7, vkBufferUsageTransferSrc, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := b.mappedMemoryType(tt.bits, tt.usage)
			require.NoError(t, err)
			require.Equal(t, tt.want, got)
		})
	}

	_, err := b.mappedMemoryType(1, vkBufferUsageTransferDst)
	require.ErrorIs(t, err, ErrNoMemory)
}

func TestBackend_SetAndroidWindow(t *testing.T) {
	b := headlessBackend(t, Config{Validation: true})
	defer b.Close()

	b.direct = &directSwap{window: 1, index: -1}
	b.swapW, b.swapH = 32, 32
	b.api.acquireNextImage = func(uint64, uint64, uint64, uint64, uint64, *uint32) int32 {
		return vkErrorOutOfDate
	}
	b.api.destroySurface = func(uint64, uint64, unsafe.Pointer) {}

	r := gpu.NewRaster(16, 16)
	r.AttachSink(b.Sink())

	draw := func() error {
		r.BeginFrame(16, 16)
		r.FillRect(0, 0, 16, 16, [4]float32{0, 1, 0, 1})

		return r.EndFrame()
	}

	require.ErrorIs(t, draw(), ErrPresent)
	require.Nil(t, b.readback.ptr)
	require.NoError(t, b.SetAndroidWindow(0, image.Point{}, image.Point{}))
	require.NoError(t, draw())

	pixels := make([]uint32, 16*16)
	require.NoError(t, b.ReadFrame(pixels))
	require.Equal(t, uint32(0xff00ff00), pixels[8*16+8])
}

func TestBackend_Sink(t *testing.T) {
	t.Run("RoundedBoxes", func(t *testing.T) {
		back := headlessBackend(t, Config{Validation: true})
		defer back.Close()

		ref := gpu.NewRaster(parity.Width, parity.Height)
		src := gpu.NewRaster(parity.Width, parity.Height)
		src.AttachSink(back.Sink())
		require.NoError(t, parity.RoundedBoxes(ref))
		require.NoError(t, parity.RoundedBoxes(src))
		require.Len(t, back.batch.Data(), 4*frame.RoundedBytes+6*frame.VertexBytes)
		require.Len(t, back.batch.Draws(), 4)
		require.Equal(t, frame.DrawRounded, back.batch.Draws()[1].Kind)
		require.Equal(t, 3, back.batch.Draws()[1].Count)

		got := make([]uint32, parity.Width*parity.Height)
		require.NoError(t, back.ReadFrame(got))

		worst, _, _ := rgbaDiff(got, ref.Pixels())
		t.Logf("rounded box max RGBA difference: %d", worst)
		require.LessOrEqual(t, worst, 3)
	})

	t.Run("DisjointClipsSpanTarget", func(t *testing.T) {
		back := headlessBackend(t, Config{Validation: true})
		defer back.Close()

		s := back.Sink()
		s.BeginFrame(7, 5)
		s.ClearRect(0, 0, 7, 5, [4]float32{1, 0, 0, 1})
		require.NoError(t, s.EndFrame())

		s.BeginFrame(7, 5)
		s.ClearRect(0, 0, 1, 1, [4]float32{0, 1, 0, 1})
		s.ClearRect(6, 4, 1, 1, [4]float32{0, 0, 1, 1})
		require.NoError(t, s.EndFrame())

		got := make([]uint32, 35)
		require.NoError(t, back.ReadFrame(got))
		require.Equal(t, uint32(0xff00ff00), got[0])
		require.Equal(t, uint32(0xffff0000), got[17])
		require.Equal(t, uint32(0xff0000ff), got[34])

		s.BeginFrame(7, 5)
		require.NoError(t, s.EndFrame())

		unchanged := make([]uint32, len(got))
		require.NoError(t, back.ReadFrame(unchanged))
		require.Equal(t, got, unchanged)

		r := gpu.NewRaster(7, 5)
		r.AttachSink(s)
		r.BeginFrame(7, 5)
		r.FillRect(1, 1, 2, 2, [4]float32{0, 1, 0, 1})
		require.NoError(t, r.EndFrameRegion(1, 1, 2, 2))
		require.NoError(t, back.ReadFrame(got))
		require.Equal(t, uint32(0xff00ff00), got[8])
		require.Equal(t, uint32(0xffff0000), got[17])
		require.Equal(t, uint32(0xff0000ff), got[34])
	})

	t.Run("PartialFrame", func(t *testing.T) {
		back := headlessBackend(t, Config{Validation: true})
		defer back.Close()

		r := gpu.NewRaster(13, 9)
		r.AttachSink(back.Sink())
		r.BeginFrame(13, 9)
		r.FillRect(0, 0, 13, 9, [4]float32{1, 0, 0, 1})
		require.NoError(t, r.EndFrame())
		r.BeginFrame(13, 9)
		r.SetClip(3, 2, 5, 4)
		r.RoundRect(0, 0, 13, 9, 3, [4]float32{0, 1, 0, 1})
		require.NoError(t, r.EndFrameRegion(3, 2, 5, 4))

		r.BeginFrame(13, 9)
		r.SetClip(0, 0, 1, 1)
		r.FillRect(0, 0, 1, 1, [4]float32{0, 0, 1, 0.5})
		require.NoError(t, r.EndFrameRegion(0, 0, 1, 1))

		got := make([]uint32, 13*9)

		require.NoError(t, back.ReadFrameRegions(got, [][4]int{{3, 2, 5, 4}, {12, 8, 1, 1}}))
		require.Zero(t, got[0])
		require.Equal(t, uint32(0xff00ff00), got[2*13+3])
		require.Equal(t, uint32(0xff00ff00), got[5*13+7])
		require.Zero(t, got[5*13+8])
		require.Equal(t, uint32(0xffff0000), got[8*13+12])

		require.Error(t, back.ReadFrameRegions(got, [][4]int{{12, 8, 2, 1}}))
		require.NoError(t, back.ReadFrame(got))
		require.Equal(t, uint32(255), got[0]>>24)
		require.InDelta(t, 128, got[0]&255, 1)

		for i, px := range got {
			if i == 0 {
				continue
			}

			want := uint32(0xffff0000)
			if x, y := i%13, i/13; x >= 3 && x < 8 && y >= 2 && y < 6 {
				want = 0xff00ff00
			}

			require.Equal(t, want, px, "pixel %d", i)
		}
	})

	// TestHeadlessParity renders one scene both ways and compares pixels.
	t.Run("HeadlessParity", func(t *testing.T) {
		back := headlessBackend(t, Config{})
		defer back.Close()

		t.Logf("headless Vulkan: %s", back.Info())
		require.NotNil(t, back.Sink().Text)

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

		// Vulkan renders without MSAA, so edges are hard; compare interiors.
		strict, strictMax := parity.CompareNonEdge(got, want)
		t.Logf("strict pixels=%d max channel diff=%d", strict, strictMax)
		require.Greater(t, strict, len(got)*6/10, "too few edge-free pixels to compare")
		require.LessOrEqual(t, strictMax, 4, "edge-free pixels must match the software raster")

		mean, bad := parity.FrameDiff(got, want)
		t.Logf("mean channel diff %.4f, %d/%d pixels over tolerance", mean, bad, len(got))
		require.Less(t, mean, 2.2, "mean RGB difference against the software raster")
		require.Less(t, float64(bad)/float64(len(got)), 0.08,
			"share of pixels whose worst channel differs by more than 24")

		checkParityProbes(t, got, want)

		require.Greater(t, parity.CountNear(got, 0xFFFF00, 8), 20, "point coverage")
		require.Greater(t, parity.CountNear(want, 0xFFFF00, 8), 12, "point reference coverage")
		require.Greater(t, countGreen(got), 30, "line coverage")
		require.Greater(t, countGreen(want), 30, "line reference coverage")

		vkY, vkN := parity.LineCentroid(got)
		swY, swN := parity.LineCentroid(want)
		t.Logf("line centroid vk=%.2f (%d px) sw=%.2f (%d px)", vkY, vkN, swY, swN)
		require.Greater(t, vkN, 30)
		require.Greater(t, swN, 30)
		require.InDelta(t, swY, vkY, 1.0, "1px line centroid")

		// The glyph run must actually land, and land where the software pen put it.
		vkText := brightRegion(got, parity.Width, 4, 52, 44, 64)
		swText := brightRegion(want, parity.Width, 4, 52, 44, 64)
		t.Logf("text coverage vk=%d sw=%d", vkText, swText)
		require.Greater(t, swText, 20, "software text reference coverage")
		require.InDelta(t, swText, vkText, float64(swText)/4, "glyph coverage")
	})

	// TestNoTextLeavesCallbackUnset checks that a frame without an atlas presents.
	t.Run("NoTextLeavesCallbackUnset", func(t *testing.T) {
		back := headlessBackend(t, Config{NoText: true})
		defer back.Close()

		require.Nil(t, back.sink.TextFunc, "no text callback when text is off")

		s := back.Sink()
		s.BeginFrame(16, 16)
		s.ClearRect(0, 0, 16, 16, [4]float32{1, 0, 0, 1})
		require.NoError(t, s.EndFrame()) // no atlas pages to clear

		px := make([]uint32, 16*16)
		require.NoError(t, back.ReadFrame(px))
		require.Equal(t, uint32(0xFF0000), px[8*16+8]&0xFFFFFF)
	})

	// TestMeshTextureParity compares the textured mesh sink path with the
	// software raster: identical geometry, sampling and alpha blending.
	t.Run("MeshTextureParity", func(t *testing.T) {
		back := headlessBackend(t, Config{})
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
		// Premultiplied GPU interpolation vs straight software sampling.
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

	t.Run("SnappedTextReusesGlyphs", func(t *testing.T) {
		back := headlessBackend(t, Config{MaxTextures: 1})
		defer back.Close()

		draw := func(s gpu.Sink) {
			s.BeginFrame(192, 64)
			s.ClearRect(0, 0, 192, 64, [4]float32{0, 0, 0, 1})
			s.Font("", int(gpu.TextSnap))

			for i, label := range []string{"Hello", "Hello World", "World"} {
				s.Text(3.75, float32(17+i*20), label, 16, [4]float32{1, 1, 1, 1})
			}

			require.NoError(t, s.EndFrame())
		}
		ref := gpu.NewRaster(192, 64)
		draw(gpu.NewSoftwareBackend(ref).Sink())

		draw(back.Sink())
		require.Len(t, back.atlasPages, 1)

		page := back.atlasPages[0]

		draw(back.Sink())
		require.Zero(t, back.texts.Len())
		require.Same(t, page.tex, back.atlasPages[0].tex)
		require.Equal(t, page.gen, back.atlasPages[0].gen)

		got := make([]uint32, 192*64)
		require.NoError(t, back.ReadFrame(got))

		diff, _ := parity.RGBDiff(got, ref.Pixels())
		require.LessOrEqual(t, diff, 1)
	})

	t.Run("ArabicAtlas", func(t *testing.T) {
		back := headlessBackend(t, Config{MaxTextures: 1})
		defer back.Close()

		draw := func(s gpu.Sink, flags int) {
			s.BeginFrame(320, 192)
			s.ClearRect(0, 0, 320, 192, [4]float32{0, 0, 0, 1})
			s.Font("", flags)

			for i, label := range []string{"ب بِ بب ببب", "السَّلَامُ عليكم", "ملف 123 main.go", "مرحبا بالعالم"} {
				s.Text(4, float32(i*46+32), label, 24, [4]float32{1, 1, 1, 1})
			}

			require.NoError(t, s.EndFrame())
		}

		for _, flags := range []int{0, int(gpu.TextSnap)} {
			ref := gpu.NewRaster(320, 192)
			draw(gpu.NewSoftwareBackend(ref).Sink(), flags)
			draw(back.Sink(), flags)

			count := back.atlas.Len()
			require.Positive(t, count)
			draw(back.Sink(), flags)
			require.Equal(t, count, back.atlas.Len())
			require.Zero(t, back.texts.Len())

			got := make([]uint32, 320*192)
			require.NoError(t, back.ReadFrame(got))

			diff, _ := parity.RGBDiff(got, ref.Pixels())
			require.LessOrEqual(t, diff, 1)
		}
	})

	t.Run("GlyphAtlasParity", func(t *testing.T) {
		back := headlessBackend(t, Config{})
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

		vkText := parity.CountBright(got)
		swText := parity.CountBright(want)
		t.Logf("atlas text coverage vk=%d sw=%d", vkText, swText)
		require.Greater(t, swText, 40)
		require.InDelta(t, swText, vkText, float64(swText)/4)
	})

	// TestGlyphAtlasFallback forces packing to fail and checks the whole-run
	// mask still draws.
	t.Run("GlyphAtlasFallback", func(t *testing.T) {
		back := headlessBackend(t, Config{})
		defer back.Close()

		back.atlas = frame.NewGlyphAtlas(1) // no glyph fits

		require.NoError(t, parity.TextAtlas(back.Sink()))

		got := make([]uint32, parity.Width*parity.Height)
		require.NoError(t, back.ReadFrame(got))
		require.Zero(t, back.atlas.Len(), "fallback caches no glyphs")
		require.Greater(t, parity.CountBright(got), 40,
			"the whole-run mask still paints")
	})

	// TestHeadlessAlphaParity compares premultiplied alpha frames, alpha included.
	t.Run("HeadlessAlphaParity", func(t *testing.T) {
		back := headlessBackend(t, Config{})
		defer back.Close()

		alphaScene(back.Sink())

		got := make([]uint32, parity.Width*parity.Height)
		require.NoError(t, back.ReadFrame(got))

		ref := gpu.NewRaster(parity.Width, parity.Height)
		ref.SetAlpha(true)
		alphaScene(gpu.NewSoftwareBackend(ref).Sink())

		want := ref.Pixels()

		worst, bad, transparent := rgbaDiff(got, want)
		t.Logf(
			"alpha parity: worst channel diff %d, %d/%d over 24, %d transparent px",
			worst,
			bad,
			len(got),
			transparent,
		)
		require.Less(t, float64(bad)/float64(len(got)), 0.05)
		require.Greater(t, transparent, len(got)/10, "transparent background keeps alpha 0")

		for _, p := range [][2]int{{12, 12}, {40, 40}, {2, 62}} {
			g, w := got[p[1]*parity.Width+p[0]], want[p[1]*parity.Width+p[0]]
			for s := 0; s < 32; s += 8 {
				require.InDelta(t, int(w>>s&0xFF), int(g>>s&0xFF), 4, "probe %v shift %d", p, s)
			}
		}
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

func checkParityProbes(t *testing.T, got, want []uint32) {
	t.Helper()

	for y := 51; y < 64; y++ {
		for x := 23; x < 48; x++ {
			i := y*parity.Width + x
			for shift := 0; shift < 24; shift += 8 {
				require.InDelta(t, (want[i]>>shift)&255, (got[i]>>shift)&255, 2, "text at %d,%d", x, y)
			}
		}
	}

	for _, p := range parity.Probes() {
		gotRGB := got[p.Y*parity.Width+p.X] & 0xFFFFFF
		wantRGB := want[p.Y*parity.Width+p.X] & 0xFFFFFF
		what := fmt.Sprintf("%s at (%d,%d): vk=#%06X sw=#%06X", p.Name, p.X, p.Y, gotRGB, wantRGB)
		require.InDelta(t, int(wantRGB>>16&0xFF), int(gotRGB>>16&0xFF), 4, what+" red")
		require.InDelta(t, int(wantRGB>>8&0xFF), int(gotRGB>>8&0xFF), 4, what+" green")
		require.InDelta(t, int(wantRGB&0xFF), int(gotRGB&0xFF), 4, what+" blue")
	}
}

func descriptorPoolScene(s gpu.Sink, width int) {
	s.BeginFrame(width, 1)

	for i := range width {
		img := &gpu.Pixmap{W: 1, H: 1, Key: gpu.NewPixmapKey(), PX: []uint32{0xff000000 | uint32(i+1)}}
		s.Image(float32(i), 0, 1, 1, img, nil, 1, gpu.ImageNearest)
	}

	_ = s.EndFrame()
}

func TestNewWithConfig(t *testing.T) {
	t.Run("ValidationOptIn", func(t *testing.T) {
		back, err := NewWithConfig(Config{Validation: true})
		require.NoError(t, err, "Vulkan validation requires a Vulkan device")

		defer back.Close()

		require.True(t, back.Info().Validation, "VK_LAYER_KHRONOS_validation is required")
		require.NoError(t, parity.Scene(back.Sink()))

		px := make([]uint32, parity.Width*parity.Height)
		require.NoError(t, back.ReadFrame(px))
		require.Greater(t, parity.CountNear(px, 0xFFFF00, 8), 12, "validated frame draws")
	})

	t.Run("FrameOutgrowsDescriptorPool", func(t *testing.T) {
		back := headlessBackend(t, Config{MaxTextures: 1})
		defer back.Close()

		const width = 300

		for iteration := range 2 {
			descriptorPoolScene(back.Sink(), width)

			px := make([]uint32, width)
			require.NoError(t, back.ReadFrame(px))

			for i, v := range px {
				require.Equal(t, uint32(i+1), v&0xffffff, "frame %d pixel %d", iteration, i)
			}

			require.Equal(t, 1, back.images.Len())
		}
	})

	// TestTextureCacheChurn pushes more distinct pixmaps and text runs than the
	// cache holds, so eviction runs mid-frame and the descriptor pool must keep
	// handing out sets until the frame's fence frees them.
	t.Run("TextureCacheChurn", func(t *testing.T) {
		back := headlessBackend(t, Config{MaxTextures: 4})
		defer back.Close()

		for frame := range 6 {
			s := back.Sink()
			s.BeginFrame(64, 64)
			s.ClearRect(0, 0, 64, 64, [4]float32{0, 0, 0, 1})

			for i := range 8 {
				img := &gpu.Pixmap{W: 1, H: 1, PX: []uint32{0xFF000000 | uint32(i*24)<<16}}
				s.Image(float32(2+i*7), 4, 6, 6, img, nil, 1, gpu.ImageNearest)
				s.Text(float32(2+i*6), 32, "t"+string(rune('0'+i)), 8, [4]float32{1, 1, 1, 1})
			}

			require.NoError(t, s.EndFrame())

			px := make([]uint32, 64*64)
			require.NoError(t, back.ReadFrame(px))
			require.Greater(t, brightRegion(px, 64, 0, 26, 64, 44), 8, "frame %d text", frame)

			// every pixmap keeps its own colour even after its slot retires
			for i := range 8 {
				require.Equal(t, uint32(i*24)<<16, px[6*64+4+i*7]&0xFFFFFF,
					"frame %d image %d", frame, i)
			}
		}

		// retired slots are compacted at the next frame, not accumulated
		require.Less(t, len(back.textures), 64, "slot array stays bounded")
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

	// TestGlyphAtlasChurn rolls small atlas pages, keeps drawing after they
	// fill (fallback), and never grows past the page cap.
	t.Run("GlyphAtlasChurn", func(t *testing.T) {
		back := headlessBackend(t, Config{AtlasSize: 24})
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
}

// TestBackend_OpenDevice pins the ABI of every struct passed to the driver. A
// mismatch means purego would hand Vulkan a differently laid out buffer.
func TestBackend_OpenDevice(t *testing.T) {
	cases := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"VkApplicationInfo", unsafe.Sizeof(applicationInfo{}), 48},
		{"VkInstanceCreateInfo", unsafe.Sizeof(instanceCreateInfo{}), 64},
		{"VkExtensionProperties", unsafe.Sizeof(extensionProperties{}), 260},
		{"VkPhysicalDeviceProperties", unsafe.Sizeof(physicalDeviceProperties{}), 832},
		{"VkQueueFamilyProperties", unsafe.Sizeof(queueFamilyProperties{}), 24},
		{"VkExtent3D", unsafe.Sizeof(extent3D{}), 12},
		{"VkDeviceQueueCreateInfo", unsafe.Sizeof(deviceQueueCreateInfo{}), 40},
		{"VkPhysicalDeviceFeatures", unsafe.Sizeof(physicalDeviceFeatures{}), 220},
		{"VkDeviceCreateInfo", unsafe.Sizeof(deviceCreateInfo{}), 72},
		{"VkMemoryType", unsafe.Sizeof(memoryType{}), 8},
		{"VkMemoryHeap", unsafe.Sizeof(memoryHeap{}), 16},
		{"VkPhysicalDeviceMemoryProperties", unsafe.Sizeof(physicalDeviceMemoryProperties{}), 520},
		{"VkMemoryRequirements", unsafe.Sizeof(memoryRequirements{}), 24},
		{"VkMemoryAllocateInfo", unsafe.Sizeof(memoryAllocateInfo{}), 32},
		{"VkBufferCreateInfo", unsafe.Sizeof(bufferCreateInfo{}), 56},
		{"VkImageCreateInfo", unsafe.Sizeof(imageCreateInfo{}), 88},
		{"VkImageViewCreateInfo", unsafe.Sizeof(imageViewCreateInfo{}), 80},

		{"VkShaderModuleCreateInfo", unsafe.Sizeof(shaderModuleCreateInfo{}), 40},
		{"VkPipelineShaderStageCreateInfo", unsafe.Sizeof(pipelineShaderStageCreateInfo{}), 48},
		{"VkVertexInputBindingDescription", unsafe.Sizeof(vertexInputBindingDescription{}), 12},
		{"VkVertexInputAttributeDescription", unsafe.Sizeof(vertexInputAttributeDescription{}), 16},
		{"VkPipelineVertexInputStateCreateInfo", unsafe.Sizeof(pipelineVertexInputStateCreateInfo{}), 48},
		{"VkPipelineInputAssemblyStateCreateInfo", unsafe.Sizeof(pipelineInputAssemblyStateCreateInfo{}), 32},
		{"VkViewport", unsafe.Sizeof(viewport{}), 24},
		{"VkRect2D", unsafe.Sizeof(rect2D{}), 16},
		{"VkPipelineViewportStateCreateInfo", unsafe.Sizeof(pipelineViewportStateCreateInfo{}), 48},
		{"VkPipelineRasterizationStateCreateInfo", unsafe.Sizeof(pipelineRasterizationStateCreateInfo{}), 64},
		{"VkPipelineMultisampleStateCreateInfo", unsafe.Sizeof(pipelineMultisampleStateCreateInfo{}), 48},
		{"VkPipelineColorBlendAttachmentState", unsafe.Sizeof(pipelineColorBlendAttachmentState{}), 32},
		{"VkPipelineColorBlendStateCreateInfo", unsafe.Sizeof(pipelineColorBlendStateCreateInfo{}), 56},
		{"VkPipelineDynamicStateCreateInfo", unsafe.Sizeof(pipelineDynamicStateCreateInfo{}), 32},
		{"VkPushConstantRange", unsafe.Sizeof(pushConstantRange{}), 12},
		{"VkPipelineLayoutCreateInfo", unsafe.Sizeof(pipelineLayoutCreateInfo{}), 48},
		{"VkGraphicsPipelineCreateInfo", unsafe.Sizeof(graphicsPipelineCreateInfo{}), 144},

		{"VkAttachmentDescription", unsafe.Sizeof(attachmentDescription{}), 36},
		{"VkAttachmentReference", unsafe.Sizeof(attachmentReference{}), 8},
		{"VkSubpassDescription", unsafe.Sizeof(subpassDescription{}), 72},
		{"VkSubpassDependency", unsafe.Sizeof(subpassDependency{}), 28},
		{"VkRenderPassCreateInfo", unsafe.Sizeof(renderPassCreateInfo{}), 64},
		{"VkFramebufferCreateInfo", unsafe.Sizeof(framebufferCreateInfo{}), 64},
		{"VkClearValue", unsafe.Sizeof(clearValue{}), 16},
		{"VkClearAttachment", unsafe.Sizeof(clearAttachment{}), 24},
		{"VkClearRect", unsafe.Sizeof(clearRect{}), 24},

		{"VkFormatProperties2", unsafe.Sizeof(formatProperties2{}), 32},
		{"VkDrmFormatModifierPropertiesListEXT", unsafe.Sizeof(drmFormatModifierPropertiesList{}), 32},
		{"VkDrmFormatModifierPropertiesEXT", unsafe.Sizeof(drmFormatModifierProperties{}), 16},
		{"VkPhysicalDeviceImageFormatInfo2", unsafe.Sizeof(physicalDeviceImageFormatInfo2{}), 40},
		{"VkPhysicalDeviceImageDrmFormatModifierInfoEXT", unsafe.Sizeof(physicalDeviceImageDrmModifierInfo{}), 40},
		{"VkImageFormatProperties2", unsafe.Sizeof(imageFormatProperties2{}), 48},
		{"VkExternalImageFormatProperties", unsafe.Sizeof(externalImageFormatProperties{}), 32},
		{"VkImageDrmFormatModifierListCreateInfoEXT", unsafe.Sizeof(imageDrmModifierListCreateInfo{}), 32},
		{"VkImageDrmFormatModifierExplicitCreateInfoEXT", unsafe.Sizeof(imageDrmModifierExplicitCreateInfo{}), 40},
		{"VkMemoryDedicatedAllocateInfo", unsafe.Sizeof(memoryDedicatedAllocateInfo{}), 32},
		{"VkImportMemoryFdInfoKHR", unsafe.Sizeof(importMemoryFdInfoKHR{}), 24},
		{"VkMemoryGetFdInfoKHR", unsafe.Sizeof(memoryGetFdInfoKHR{}), 32},
		{"VkPhysicalDeviceExternalImageFormatInfo", unsafe.Sizeof(physicalDeviceExternalImageFormatInfo{}), 24},
		{"VkExternalMemoryImageCreateInfo", unsafe.Sizeof(externalMemoryImageCreateInfo{}), 24},
		{"VkImageDrmFormatModifierPropertiesEXT", unsafe.Sizeof(imageDrmFormatModifierPropertiesEXT{}), 24},
		{"VkImageSubresource", unsafe.Sizeof(imageSubresource{}), 12},
		{"VkSubresourceLayout", unsafe.Sizeof(subresourceLayout{}), 40},
		{"VkImageMemoryBarrier", unsafe.Sizeof(imageMemoryBarrier{}), 72},
		{"VkBufferImageCopy", unsafe.Sizeof(bufferImageCopy{}), 72},

		{"VkCommandPoolCreateInfo", unsafe.Sizeof(commandPoolCreateInfo{}), 24},
		{"VkCommandBufferAllocateInfo", unsafe.Sizeof(commandBufferAllocateInfo{}), 32},
		{"VkCommandBufferBeginInfo", unsafe.Sizeof(commandBufferBeginInfo{}), 32},
		{"VkRenderPassBeginInfo", unsafe.Sizeof(renderPassBeginInfo{}), 64},
		{"VkFenceCreateInfo", unsafe.Sizeof(fenceCreateInfo{}), 24},
		{"VkSubmitInfo", unsafe.Sizeof(submitInfo{}), 72},
		{"VkSamplerCreateInfo", unsafe.Sizeof(samplerCreateInfo{}), 80},
		{"VkDescriptorSetLayoutBinding", unsafe.Sizeof(descriptorSetLayoutBinding{}), 24},
		{"VkDescriptorSetLayoutCreateInfo", unsafe.Sizeof(descriptorSetLayoutCreateInfo{}), 32},
		{"VkDescriptorPoolSize", unsafe.Sizeof(descriptorPoolSize{}), 8},
		{"VkDescriptorPoolCreateInfo", unsafe.Sizeof(descriptorPoolCreateInfo{}), 40},
		{"VkDescriptorSetAllocateInfo", unsafe.Sizeof(descriptorSetAllocateInfo{}), 40},
		{"VkDescriptorImageInfo", unsafe.Sizeof(descriptorImageInfo{}), 24},
		{"VkWriteDescriptorSet", unsafe.Sizeof(writeDescriptorSet{}), 64},

		{"VkHeadlessSurfaceCreateInfoEXT", unsafe.Sizeof(headlessSurfaceCreateInfoEXT{}), 24},
		{"VkXlibSurfaceCreateInfoKHR", unsafe.Sizeof(xlibSurfaceCreateInfoKHR{}), 40},
		{"VkSurfaceCapabilitiesKHR", unsafe.Sizeof(surfaceCapabilities{}), 52},
		{"VkSurfaceFormatKHR", unsafe.Sizeof(surfaceFormat{}), 8},
		{"VkSwapchainCreateInfoKHR", unsafe.Sizeof(swapchainCreateInfo{}), 104},
		{"VkPresentInfoKHR", unsafe.Sizeof(presentInfo{}), 64},
		{"VkSemaphoreCreateInfo", unsafe.Sizeof(semaphoreCreateInfo{}), 24},
		{"VkImageCopy2", unsafe.Sizeof(imageCopy2{}), 88},
		{"VkCopyImageInfo2", unsafe.Sizeof(copyImageInfo2{}), 56},
		{"VkImageBlit2", unsafe.Sizeof(imageBlit2{}), 96},
		{"VkBlitImageInfo2", unsafe.Sizeof(blitImageInfo2{}), 64},
		{"VkLayerProperties", unsafe.Sizeof(layerProperties{}), 520},
		{"VkDebugUtilsMessengerCreateInfoEXT", unsafe.Sizeof(debugUtilsMessengerCreateInfoEXT{}), 48},
		{"VkDebugUtilsMessengerCallbackDataEXT", unsafe.Sizeof(debugCallbackData{}), 48},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			require.Equal(t, c.want, c.got, "%s size", c.name)
		})
	}
}

func brightRegion(px []uint32, w, x0, y0, x1, y1 int) int {
	n := 0
	for y := y0; y < y1; y++ {
		n += parity.CountBright(px[y*w+x0 : y*w+x1])
	}

	return n
}

// countGreen counts strongly green pixels.
func countGreen(px []uint32) int {
	n := 0

	for _, v := range px {
		if v>>8&0xFF > 128 && v>>16&0xFF < 32 && v&0xFF < 32 {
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

func alphaScene(s gpu.Sink) {
	s.BeginFrame(parity.Width, parity.Height)
	s.ClearRect(0, 0, parity.Width, parity.Height, [4]float32{})

	half := [4]float32{0.5, 0, 0, 0.5}
	s.Triangles([][2]float32{{6, 6}, {40, 6}, {6, 40}}, [][4]float32{half, half, half})

	blue := [4]float32{0, 0, 0.25, 0.25}
	s.Triangles([][2]float32{{20, 20}, {58, 20}, {20, 58}}, [][4]float32{blue, blue, blue})

	img := &gpu.Pixmap{W: 2, H: 2, PX: []uint32{
		0xFFFF0000, 0x80008000, 0xFF0000FF, 0xFFFFFFFF,
	}}
	s.Image(36, 36, 8, 8, img, nil, 0.5, gpu.ImageNearest)
	s.Text(6.4, 60.3, "Ag", 9, [4]float32{1, 1, 1, 1})

	_ = s.EndFrame()
}

func TestBackend_InitSink(t *testing.T) {
	for _, shader := range []struct {
		command  *exec.Cmd
		embedded string
	}{
		{exec.CommandContext(t.Context(), "glslc", "--target-env=vulkan1.1", "-O", "-o", "-", "shaders/sink.vert"), vertSPV},
		{exec.CommandContext(t.Context(), "glslc", "--target-env=vulkan1.1", "-O", "-o", "-", "shaders/sink.frag"), fragSPV},
		{exec.CommandContext(t.Context(), "glslc", "--target-env=vulkan1.1", "-O", "-o", "-", "shaders/rounded.vert"), roundedVertSPV},
		{exec.CommandContext(t.Context(), "glslc", "--target-env=vulkan1.1", "-O", "-o", "-", "shaders/rounded.frag"), roundedFragSPV},
	} {
		var log bytes.Buffer

		shader.command.Stderr = &log

		out, err := shader.command.Output()
		require.NoError(t, err, "%s", log.String())
		require.Equal(t, shaderAssembly(t, []byte(shader.embedded)), shaderAssembly(t, out), shader.command.String())
	}
}

func shaderAssembly(t *testing.T, code []byte) []string {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), "spirv-dis", "--raw-id")

	cmd.Stdin = bytes.NewReader(code)

	out, err := cmd.Output()
	require.NoError(t, err)

	lines := strings.Split(string(out), "\n")
	start := 0

	// Shaderc versions emit equivalent decorations in different orders.
	for i, line := range lines {
		op := strings.TrimSpace(line)
		if strings.HasPrefix(op, "OpDecorate ") || strings.HasPrefix(op, "OpMemberDecorate ") {
			continue
		}

		slices.Sort(lines[start:i])

		start = i + 1
	}

	return lines
}

func headlessBackend(t *testing.T, cfg Config) *Backend {
	t.Helper()

	b, err := NewWithConfig(cfg)
	if err != nil {
		t.Fatalf("no headless Vulkan device: %v", err)
	}

	return b
}

func rgbaDiff(got, want []uint32) (worst, bad, transparent int) {
	for i := range got {
		w := 0
		for s := 0; s < 32; s += 8 {
			w = max(w, abs(int(got[i]>>s&0xFF)-int(want[i]>>s&0xFF)))
		}

		if w > 24 {
			bad++
		}

		worst = max(worst, w)

		if got[i] == 0 && want[i] == 0 {
			transparent++
		}
	}

	return worst, bad, transparent
}

func TestDmabufImageInfo(t *testing.T) {
	ci := dmabufImageInfo(4, 4, nil)
	require.NotZero(t, ci.Usage&vkImageUsageTransferSrc, "ReadDmabufImage copies the image out")
	require.NotZero(t, ci.Usage&vkImageUsageColorAttachment)
}
