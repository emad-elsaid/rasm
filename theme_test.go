// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"fmt"
	"slices"
	"sync"
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/stretchr/testify/require"
)

func TestContext_SetTheme(t *testing.T) {
	t.Setenv("RASM_THEME", "dark")

	a := NewContext(newTestStack())
	b := NewContext(newTestStack())

	defer a.Free()
	defer b.Free()

	require.Equal(t, theme.DarkTheme(), *a.ThemeSnapshot())
	require.Equal(t, theme.DarkTheme(), *b.ThemeSnapshot())

	require.True(t, a.SetTheme("light"))
	require.NotSame(t, a.ThemeSnapshot(), b.ThemeSnapshot())
	require.Nil(t, b.Theme)
	require.Equal(t, theme.LightTheme(), *a.Theme)
	require.False(t, RendererOf(a.Root).TextShadow())
	require.True(t, RendererOf(b.Root).TextShadow())
	require.InDelta(t, 0.2, a.Theme.Num.Roundness, 1e-6)

	require.False(t, a.SetTheme(""))
	require.False(t, a.SetTheme("missing"))
	require.Equal(t, "light", a.ThemeName())

	// rendering leaves the pinned theme on the context
	_, drawErr := a.Render(gpu.NewRaster(40, 20), 40, 20, true)
	require.NoError(t, drawErr)
	require.Equal(t, theme.LightTheme(), *a.Theme)
	require.True(t, a.SetTheme("dark"))
	require.True(t, b.SetTheme("Blender Light"))
	require.True(t, RendererOf(a.Root).TextShadow())
	require.False(t, RendererOf(b.Root).TextShadow())

	b.SetTextShadow(true)
	require.True(t, b.TextShadow())
	require.True(t, b.SetTheme("light"))
	require.False(t, b.TextShadow())

	t.Setenv("RASM_THEME", "blender_light")

	c := NewContext(nil)

	defer c.Free()

	require.True(t, c.ThemeIsLight())
	require.False(t, a.ThemeIsLight())

	t.Run("ThemeRegistryConcurrent", func(t *testing.T) {
		reg := NewThemeRegistry()

		var wg sync.WaitGroup

		for w := range 4 {
			wg.Add(1)

			go func(w int) {
				defer wg.Done()

				ctx := NewContext(nil)

				defer ctx.Free()

				for range 50 {
					name := fmt.Sprintf("Race%d", w)

					_ = reg.LoadJSON(
						[]byte(
							`{"themes":[{"name":"` + name + `","colors":{"button.background":"#102030","bogus.key":1}}]}`,
						),
					)
					_ = reg.Apply(ctx, name)
					_ = reg.Apply(ctx, "dark")

					reg.Count()
					reg.At(0)

					reg.NameAt(0)
					reg.Ignored()
					reg.Added()
					ctx.ThemeColor("button.background")
					ctx.ThemeNum("button.roundness")
					ctx.ThemeSetNum("slider.roundness", 0.5)
				}
			}(w)
		}

		wg.Wait()
	})
}

func TestContext_TextShadow(t *testing.T) {
	ctx := NewContext(nil)
	t.Cleanup(ctx.Free)

	reg := NewThemeRegistry()

	require.NoError(
		t,
		reg.LoadJSON(
			[]byte(`{"themes":[{"name":"TextReplacement","font.family":"Example","font.size":19,"shadow":false}]}`),
		),
	)
	require.True(t, reg.Apply(ctx, "TextReplacement"))
	require.Equal(t, "Example", ctx.FontFamily())
	require.InDelta(t, float32(19), ctx.FontSizePoints(), 0)
	require.False(t, ctx.TextShadow())
	ctx.SetTextShadow(true)
	require.True(t, ctx.TextShadow())

	require.NoError(t, reg.LoadJSON([]byte(`{"themes":[{"name":"textreplacement","font.size":14}]}`)))
	require.True(t, reg.Apply(ctx, "TextReplacement"))
	require.Empty(t, ctx.FontFamily())
	require.InDelta(t, float32(14), ctx.FontSizePoints(), 0)
	require.True(t, ctx.TextShadow())

	require.NoError(t, reg.LoadJSON([]byte(`{"themes":[{"name":"TextReplacement"}]}`)))
	require.True(t, reg.Apply(ctx, "TextReplacement"))
	require.Empty(t, ctx.FontFamily())
	require.InDelta(t, float32(11), ctx.FontSizePoints(), 0)
	require.True(t, ctx.TextShadow())
}

func TestContext_SetTextShadow(t *testing.T) {
	ctx := NewContext(nil)
	defer ctx.Free()

	rd := ctx.RD
	draw := func() *gpu.Raster {
		r := gpu.NewRaster(80, 24)
		rd.BeginFrame(r, 80, 24)

		return r
	}
	col := [4]uint8{255, 255, 255, 255}

	// the window is opaque: the shadow blends over its background
	white := [4]float32{1, 1, 1, 1}

	ctx.SetTextShadow(false)

	r0 := draw()

	rd.FillF(0, 0, 80, 24, white)
	rd.TextOut(10, 18, "o", col, false)

	ctx.SetTextShadow(true)

	rd.Shadow = 1

	r1 := draw()

	rd.FillF(0, 0, 80, 24, white)
	rd.TextOut(10, 18, "o", col, false)
	require.NotEqual(t, r0.Pixels(), r1.Pixels(), "style 1 darkens the shadowed pixels")

	// the drop shadow sits 1 px down: some pixels are darker than without it
	darker := 0

	for i := range r0.Pixels() {
		if r1.Pixels()[i]&0xFF < r0.Pixels()[i]&0xFF {
			darker++
		}
	}

	require.Positive(t, darker, "the drop shadow darkens the row under the glyph")

	rd.Shadow = 3

	r3 := draw()

	rd.FillF(0, 0, 80, 24, white)
	rd.TextOut(10, 18, "o", col, false)
	require.NotEqual(t, r0.Pixels(), r3.Pixels(), "style 3 draws a shadow")
	require.Equal(t, r1.Pixels(), r3.Pixels(), "Blender filters styles 1 and 3 identically")
}

func TestContext_SetScale(t *testing.T) {
	ctx := NewContext(nil)
	defer ctx.Free()

	rd := ctx.RD
	// scale 1: dpi 72, px 1, unit 20, pad 8, font 11, line height 16
	require.Equal(t, 20, ctx.Unit())
	require.InDelta(t, 1.0, ctx.Px(), 0)
	require.Equal(t, 8, ctx.Pad())
	require.InDelta(t, 11.0, rd.FontSize(), 0)
	require.InDelta(t, 16.0, rd.LineHeight(), 0)

	// scale 0.75: dpi 54, px max(1, 54/64) = 1, unit round(13.5)+2 = 16
	ctx.SetScale(0.75)
	require.Equal(t, 16, ctx.Unit())
	require.InDelta(t, 1.0, ctx.Px(), 0)
	// the clamp floor
	ctx.SetScale(0.1)
	require.InDelta(t, 0.5, ctx.Scale(), 0)
	ctx.SetScale(1)
}

func TestContext_TextMode(t *testing.T) {
	ctx := NewContext(nil)
	defer ctx.Free()

	original := ctx.TextMode()
	require.Equal(t, gpu.TextSnap, original)

	render := func(mode gpu.TextMode) []uint32 {
		ctx.SetTextMode(mode)

		r := gpu.NewRaster(200, 40)
		rd := ctx.RD
		rd.BeginFrame(r, 200, 40)
		rd.TextOut(4, 25, "library", [4]uint8{255, 255, 255, 255}, false)
		rd.EndFrame()

		return r.Pixels()
	}
	colored := func(px uint32) bool {
		return px&255 != (px>>8)&255 || px&255 != (px>>16)&255
	}
	lcd := render(original | gpu.TextLCD)
	gray := render(original)

	require.True(t, slices.ContainsFunc(lcd, colored))
	require.False(t, slices.ContainsFunc(gray, colored))
	require.False(t, slices.Equal(gray, render(0)))
	require.True(t, slices.Equal(gray, render(original)))
}

func TestContext_SetTextShadowStyle(t *testing.T) {
	ctx := NewContext(nil)
	defer ctx.Free()

	ctx.SetTextShadowStyle(3)
	require.Equal(t, 3, ctx.RD.Shadow)
}
