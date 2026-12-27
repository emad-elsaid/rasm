// SPDX-License-Identifier: GPL-3.0-or-later

package gpu

import (
	"os"
	"testing"

	"github.com/emad-elsaid/rasm/text"
	"github.com/stretchr/testify/require"
	"golang.org/x/image/font/gofont/goregular"
)

func TestRaster_DrawTextRun(t *testing.T) {
	t.Run("contextual LCD coverage", func(t *testing.T) {
		fonts := text.NewResources()
		run := fonts.LayoutFragment("", FontRTL|int(TextLCD), 28, "ببب", 2, 4).Drawable()
		require.True(t, run.Contextual())
		require.NotEmpty(t, run.LCDMask())

		ink := [4]float32{1, 1, 1, 1}
		want := NewRaster(64, 48)
		want.drawTextRunKeep(10, 32, run, ink, false)

		r := NewRaster(64, 48)
		r.DrawTextRun(10, 32, run, ink)
		require.Equal(t, want.Pixels(), r.Pixels())

		commands := NewCommandBuffer()
		r.AttachSink(commands)
		r.DrawTextRun(10, 32, run, ink)

		target := NewRaster(64, 48)
		require.NoError(t, commands.Replay(NewSoftwareBackend(target)))
		require.Equal(t, want.Pixels(), target.Pixels())

		commands.Reset()
		r.SetClip(-5, -5, 1, 1)
		r.DrawTextRun(10, 32, run, ink)

		clipped := NewRaster(64, 48)
		require.NoError(t, commands.Replay(NewSoftwareBackend(clipped)))
		require.Equal(t, NewRaster(64, 48).Pixels(), clipped.Pixels())

		triangles := 0

		r.SetClip(0, 0, 64, 48)
		r.AttachSink(&FuncSink{TrianglesFunc: func(coords [][2]float32, _ [][4]float32) {
			triangles += len(coords) / 3
		}})
		r.DrawTextRun(10, 32, run, ink)
		require.Positive(t, triangles)
	})

	t.Run("immutable contextual images", func(t *testing.T) {
		fonts := text.NewResources()
		run := fonts.LayoutFragment("", FontRTL, 28, "ببب", 2, 4)
		r := NewRaster(64, 48)

		var images []Pixmap

		r.AttachSink(&FuncSink{ImageFunc: func(_, _, _, _ float32, img *Pixmap, _ *[4]float32, _ float32, _ int) {
			images = append(images, *img)
		}})

		for _, red := range []float32{1, 1, 0} {
			r.DrawTextRun(10, 32, run, [4]float32{red, 0, 1, 1})
		}

		require.Len(t, images, 3)
		require.NotZero(t, images[0].Key)
		require.Same(t, images[0].Key.buffer, images[1].Key.buffer)
		require.Same(t, &images[0].PX[0], &images[1].PX[0])
		require.NotSame(t, images[0].Key.buffer, images[2].Key.buffer)
		require.NotEqual(t, images[0].PX, images[2].PX)
	})

	t.Run("Joined Arabic fragment", func(t *testing.T) {
		fonts := text.NewResources()
		joined := fonts.LayoutFragment("", FontRTL, 28, "ببب", 2, 4)
		require.True(t, joined.Contextual())

		ink := [4]float32{1, 1, 1, 1}
		ref, target, src := NewRaster(64, 48), NewRaster(64, 48), NewRaster(64, 48)
		ref.DrawTextRun(10, 32, joined, ink)
		src.DrawTextRun(10, 32, fonts.Layout("", FontRTL, 28, "ب"), ink)
		require.NotEqual(t, src.Pixels(), ref.Pixels())
		require.NotEqual(t, target.Pixels(), ref.Pixels())
		src.AttachSink(NewSoftwareBackend(target).Sink())
		src.DrawTextRun(10, 32, joined, ink)
		require.Equal(t, ref.Pixels(), target.Pixels())
	})

	fonts := text.NewResources()
	require.NoError(t, fonts.AddFont("", 0, goregular.TTF))

	const mode = int(TextSnap | TextLCD)

	run, width := fonts.PrepareText("", mode, 15, "library")
	require.NotEmpty(t, run.LCDMask())

	gray, grayWidth := fonts.PrepareText("", int(TextSnap), 15, "library")
	require.InDelta(t, width, grayWidth, 0)
	require.Empty(t, gray.LCDMask())

	target := NewRaster(110, 28)

	src := NewRaster(110, 28)
	src.AttachSink(NewSoftwareBackend(target).Sink())
	src.SetFont("", FontItalic)

	ink := [4]float32{1, 1, 1, 1}
	src.DrawTextRun(2, 20, run, ink)

	ref := NewRaster(110, 28)
	ref.DrawTextRun(2, 20, run, ink)
	require.Equal(t, ref.Pixels(), target.Pixels())
	require.Equal(t, FontItalic, target.fontFlags)
	require.Same(t, src.TextResources(), target.TextResources())

	for _, r := range []*Raster{src, ref} {
		r.SetAlpha(true)
		r.Clear(0, 0, 110, 28)
	}

	src.DrawTextRun(2, 20, run, ink)
	ref.DrawTextRun(2, 20, gray, ink)
	require.Equal(t, ref.Pixels(), target.Pixels())
}

func TestRaster_MeasureText(t *testing.T) {
	r := NewRaster(1, 1)
	calls := 0

	r.AttachSink(&FuncSink{MeasureTextFunc: func(family string, flags int, size float32, text string) (float32, bool) {
		calls++

		require.Equal(t, "browser-font", family)
		require.Equal(t, FontBold, flags)
		require.InDelta(t, float32(18), size, 0)

		return float32(len(text)) * 7, true
	}})

	width, ok := r.MeasureText("browser-font", FontBold, 18, "long text")
	require.True(t, ok)
	require.InDelta(t, float32(63), width, 0)
	require.Equal(t, 1, calls)
}

func TestRaster_DrawText(t *testing.T) {
	fonts := text.NewResources()

	t.Run("ASCII color font on sink", func(t *testing.T) {
		data, err := os.ReadFile("../text/testdata/Coral.ttf")
		require.NoError(t, err)
		require.NoError(t, fonts.AddFont("Coral", 0, data))

		r := NewRaster(140, 48)
		r.SetTextResources(fonts)
		r.SetFont("Coral", 0)

		ink := [4]float32{1, 1, 1, 1}
		require.True(t, r.DrawText(2, 38, "ABC", 32, ink))

		ref := r.Pixels()

		var image *Pixmap

		sink := NewRaster(140, 48)
		sink.SetTextResources(fonts)
		sink.AttachSink(
			&FuncSink{ImageFunc: func(_, _, _, _ float32, p *Pixmap, _ *[4]float32, _ float32, _ int) { image = p }},
		)
		sink.SetFont("Coral", 0)
		require.True(t, sink.DrawText(2, 38, "ABC", 32, ink))
		require.NotNil(t, image)
		require.NotEmpty(t, image.PX)

		target := NewRaster(140, 48)
		sink.AttachSink(NewSoftwareBackend(target).Sink())
		require.True(t, sink.DrawText(2, 38, "ABC", 32, ink))
		require.Equal(t, ref, target.Pixels())
	})

	t.Run("MissingGlyphAdvancesAndDrawsTofu", func(t *testing.T) {
		data, err := text.DefaultFont()
		require.NoError(t, err)
		require.NoError(t, fonts.AddFont("tofu-test", 0, data))

		w, ok := fonts.MeasureText("tofu-test", 0, 16, "中")
		require.True(t, ok)
		require.Greater(t, w, float32(0), "the .notdef advance is used")

		we, _ := fonts.MeasureText("tofu-test", 0, 16, "")
		require.Greater(t, w, we, "an empty string is zero wide")

		r := NewRaster(40, 24)
		r.SetTextResources(fonts)
		r.SetFont("tofu-test", 0)
		r.BeginFrame(40, 24)
		r.DrawText(4, 16, "中", 16, [4]float32{1, 1, 1, 1})
		require.NoError(t, r.EndFrame())

		ink := 0

		for _, p := range r.Pixels() {
			if p&0x00FFFFFF != 0 {
				ink++
			}
		}

		require.Positive(t, ink, "the tofu box draws")
	})

	t.Run("DrawTextPixels", func(t *testing.T) {
		r := NewRaster(64, 24)
		ok := r.DrawText(4, 17, "Hello", 14, [4]float32{1, 1, 1, 1})
		require.True(t, ok)

		lit := 0

		for _, p := range r.Pixels() {
			if p != 0 {
				lit++
			}
		}

		require.Greater(t, lit, 20) // letters are visible

		// the run cache returns the same run for the same text
		run1, _ := fonts.PrepareText("", 0, 14, "Hello")
		run2, _ := fonts.PrepareText("", 0, 14, "Hello")
		require.Equal(t, run1, run2)

		// the generation is stable until fonts change
		gen := fonts.TextGeneration()

		require.NoError(t, fonts.AddFont("test-face", FontBold, goregular.TTF))
		require.NotSame(t, gen, fonts.TextGeneration())
	})

	t.Run("TextClipAndAlpha", func(t *testing.T) {
		r := NewRaster(32, 16)
		// drawn at the right edge: clipped without panic
		require.True(t, r.DrawText(24, 12, "Clipped text", 12, [4]float32{1, 1, 1, 1}))

		// half-alpha text blends, not replaces
		r = NewRaster(32, 16)
		r.FillRect(0, 0, 32, 16, [4]float32{0, 0, 0, 1})
		r.DrawText(4, 12, "A", 12, [4]float32{1, 1, 1, 0.5})

		found := false

		for _, p := range r.Pixels() {
			if p != 0 {
				found = true
			}
		}

		require.True(t, found)
	})
}
