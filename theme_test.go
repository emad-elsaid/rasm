// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/text"
	"github.com/emad-elsaid/rasm/theme"
	"github.com/stretchr/testify/require"
)

const aliasThemeJSON = `{
  "name": "Test set",
  "themes": [
    {"name": "AliasTheme", "mode": "dark", "radius": 1,
     "colors": {
       "background": "#fafafa",
       "foreground": "#112233",
       "button.text": "#445566",
       "primary.background": "#101010",
       "user_interface.wcol_num.inner": "#0a0b0c",
       "button.border.width": 3,
       "button.corners.top_left": false,
       "button.emboss.enabled": false,
       "button.gradient.top": 7,
       "muted.foreground": "#8696A0",
       "bubble.radius": 14,
       "unknown.color": "#ffffff"
     }}
  ]
}`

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
	require.False(t, RendererOf(a.Root()).TextShadow())
	require.True(t, RendererOf(b.Root()).TextShadow())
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
	require.True(t, RendererOf(a.Root()).TextShadow())
	require.False(t, RendererOf(b.Root()).TextShadow())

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
		reg := theme.NewRegistry()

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
					_ = ctx.ApplyTheme(reg, name)
					_ = ctx.ApplyTheme(reg, "dark")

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

	reg := theme.NewRegistry()

	require.NoError(
		t,
		reg.LoadJSON(
			[]byte(`{"themes":[{"name":"TextReplacement","font.family":"Example","font.size":19,"shadow":false}]}`),
		),
	)
	require.True(t, ctx.ApplyTheme(reg, "TextReplacement"))
	require.Equal(t, "Example", ctx.FontFamily())
	require.InDelta(t, float32(19), ctx.FontSizePoints(), 0)
	require.False(t, ctx.TextShadow())
	ctx.SetTextShadow(true)
	require.True(t, ctx.TextShadow())

	require.NoError(t, reg.LoadJSON([]byte(`{"themes":[{"name":"textreplacement","font.size":14}]}`)))
	require.True(t, ctx.ApplyTheme(reg, "TextReplacement"))
	require.Empty(t, ctx.FontFamily())
	require.InDelta(t, float32(14), ctx.FontSizePoints(), 0)
	require.True(t, ctx.TextShadow())

	require.NoError(t, reg.LoadJSON([]byte(`{"themes":[{"name":"TextReplacement"}]}`)))
	require.True(t, ctx.ApplyTheme(reg, "TextReplacement"))
	require.Empty(t, ctx.FontFamily())
	require.InDelta(t, float32(16), ctx.FontSizePoints(), 0)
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
	col := color.NRGBA{255, 255, 255, 255}

	// the window is opaque: the shadow blends over its background
	white := [4]float32{1, 1, 1, 1}

	ctx.SetTextShadow(false)

	r0 := draw()

	rd.FillF(0, 0, 80, 24, white)
	DrawTextAt(rd, 10, 18, "o", col, false)

	ctx.SetTextShadow(true)

	rd.Shadow = 1

	r1 := draw()

	rd.FillF(0, 0, 80, 24, white)
	DrawTextAt(rd, 10, 18, "o", col, false)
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
	DrawTextAt(rd, 10, 18, "o", col, false)
	require.NotEqual(t, r0.Pixels(), r3.Pixels(), "style 3 draws a shadow")
	require.Equal(t, r1.Pixels(), r3.Pixels(), "Blender filters styles 1 and 3 identically")
}

func TestContext_SetScale(t *testing.T) {
	ctx := NewContext(nil)
	defer ctx.Free()

	rd := ctx.RD
	// scale 1: dpi 72, px 1, unit 28, pad 11, font 16, line height 23
	require.Equal(t, 28, ctx.Unit())
	require.Equal(t, ctx.Unit(), Unit())
	require.InDelta(t, 1.0, ctx.Px(), 0)
	require.Equal(t, 11, ctx.Pad())
	require.InDelta(t, 16.0, rd.FontSize(), 0)
	require.InDelta(t, 23.0, rd.LineHeight(), 0)
	require.InDelta(t, 6.0, rd.SpaceY(), 0)

	// scale 0.75: dpi 54, px 1, unit round(19.5+2) = 22
	ctx.SetScale(0.75)
	require.Equal(t, 22, ctx.Unit())
	require.InDelta(t, 1.0, ctx.Px(), 0)
	require.InDelta(t, 4.5, rd.SpaceY(), 0)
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

	render := func(mode text.Mode) []uint32 {
		ctx.SetTextMode(mode)

		r := gpu.NewRaster(200, 40)
		rd := ctx.RD
		rd.BeginFrame(r, 200, 40)
		DrawTextAt(rd, 4, 25, "library", color.NRGBA{255, 255, 255, 255}, false)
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

func TestContext_ThemeColor(t *testing.T) {
	t.Run("ThemeKeyTableAgainstDarkPreset", func(t *testing.T) {
		ctx := NewContext(nil)
		t.Cleanup(ctx.Free)

		require.True(t, ctx.SetTheme("dark"))

		palette := []struct {
			key  string
			want color.NRGBA
		}{
			{"region.background", color.NRGBA{48, 48, 48, 255}},
			{"button.background", color.NRGBA{84, 84, 84, 255}},
			{"checkbox.background", color.NRGBA{84, 84, 84, 255}},
			{"slider.background", color.NRGBA{84, 84, 84, 255}},
			{"panel.background", color.NRGBA{61, 61, 61, 255}},
			{"panel.sub_background", color.NRGBA{0, 0, 0, 31}},
			{"panel.border", color.NRGBA{255, 255, 255, 17}},
			{"text", color.NRGBA{230, 230, 230, 255}},
			{"text.highlight", color.NRGBA{255, 255, 255, 255}},
			{"widget.emboss", color.NRGBA{0, 0, 0, 38}},
			{"caret", color.NRGBA{113, 168, 255, 255}},
			{"selection.background", color.NRGBA{71, 114, 179, 128}},
			{"menu.background", color.NRGBA{40, 40, 40, 255}},
			{"text_field.fill", color.NRGBA{255, 255, 255, 51}},
			{"tooltip.text", color.NRGBA{217, 217, 217, 255}},
			{"popup.background", color.NRGBA{24, 24, 24, 255}},
			{"curve.fill", color.NRGBA{0, 0, 0, 89}},
			{"pie_menu.fill", color.NRGBA{84, 84, 84, 255}},
			{"file_browser.space.background", color.NRGBA{40, 40, 40, 255}},
			{"file_browser.row_alternate", color.NRGBA{255, 255, 255, 4}},
			{"node_editor.grid", color.NRGBA{48, 48, 48, 255}},
			{"node_editor.node.selected", color.NRGBA{237, 87, 0, 255}},
			{"area_header.background", color.NRGBA{48, 48, 48, 255}},
			{"editor.outline.active", color.NRGBA{255, 255, 255, 42}},
		}
		for _, tc := range palette {
			t.Run(tc.key, func(t *testing.T) {
				got, ok := ctx.ThemeColor(tc.key)
				require.True(t, ok)
				require.Equal(t, tc.want, got)
			})
		}

		nums := []struct {
			key  string
			want float64
		}{
			{"button.roundness", 0.2},
			{"scrollbar.roundness", 0.5},
			{"popup.roundness", 0.2},
			{"menu.shadow.strength", 0.2},
			{"menu.shadow.size", 6},
			{"panel.roundness", 0.4},
			{"button.border.width", 1},
			{"button.emboss.enabled", 1},
			{"button.gradient.enabled", 0},
			{"button.gradient.top", 0},
			{"number_field.gradient.bottom", 0},
			{"button.corners.top_left", 1},
		}
		for _, tc := range nums {
			t.Run(tc.key, func(t *testing.T) {
				got, ok := ctx.ThemeNum(tc.key)
				require.True(t, ok)
				require.InDelta(t, tc.want, got, 1e-6)
			})
		}

		// Short color keys.
		shorts := []struct {
			key  string
			want color.NRGBA
		}{
			{"regular.inner", color.NRGBA{84, 84, 84, 255}},
			{"pulldown.text", color.NRGBA{217, 217, 217, 255}},
			{"scroll.item", color.NRGBA{84, 84, 84, 255}},
			{"panel_back", color.NRGBA{61, 61, 61, 255}},
			{"region_bg", color.NRGBA{48, 48, 48, 255}},
		}
		for _, tc := range shorts {
			got, ok := ctx.ThemeColor(tc.key)
			require.True(t, ok, tc.key)
			require.Equal(t, tc.want, got, tc.key)
		}

		_, ok := ctx.ThemeColor("nope")
		require.False(t, ok)

		_, ok = ctx.ThemeColor("regular.nope")
		require.False(t, ok)

		_, ok = ctx.ThemeNum("nope")
		require.False(t, ok)

		_, ok = ctx.ThemeNum("text")
		require.False(t, ok) // a color, not a number

		_, ok = ctx.ThemeColor("button.roundness")

		require.False(t, ok) // a number, not a color
	})

	t.Run("ThemeAliasExactKeyPrecedence", func(t *testing.T) {
		ctx := NewContext(nil)
		t.Cleanup(ctx.Free)

		reg := theme.NewRegistry()

		for _, palette := range []string{
			`"foreground":"#010203","button.text":"#040506"`,
			`"button.text":"#040506","foreground":"#010203"`,
		} {
			require.NoError(t, reg.LoadJSON([]byte(`{"themes":[{"name":"AliasOrder","colors":{`+palette+`}}]}`)))
			require.True(t, ctx.ApplyTheme(reg, "AliasOrder"))

			got, ok := ctx.ThemeColor("button.text")
			require.True(t, ok)
			require.Equal(t, color.NRGBA{4, 5, 6, 255}, got)
		}
	})

	t.Run("ThemeReloadRequiresExplicitApply", func(t *testing.T) {
		ctx := NewContext(nil)
		t.Cleanup(ctx.Free)

		reg := theme.NewRegistry()
		require.NoError(t, reg.LoadJSON([]byte(`{"themes":[{"name":"Reload","colors":{"text":"#010203"}}]}`)))
		require.True(t, ctx.ApplyTheme(reg, "Reload"))

		gen := ctx.measureEpoch

		require.NoError(
			t,
			reg.LoadJSON(
				[]byte(
					`{"themes":[{"name":"reload","colors":{"text":"#040506"}},{"name":"Reload","colors":{"text":"#070809"}}]}`,
				),
			),
		)
		require.Equal(t, 2, reg.Added())
		require.Same(t, gen, ctx.measureEpoch)
		require.True(t, ctx.ApplyTheme(reg, "Reload"))
		require.Equal(t, "Reload", ctx.ThemeName())

		ink, ok := ctx.ThemeColor("text")

		require.True(t, ok)
		require.Equal(t, color.NRGBA{7, 8, 9, 255}, ink)
	})
}

func TestContext_ThemeNum(t *testing.T) {
	ctx := NewContext(nil)
	t.Cleanup(ctx.Free)

	reg := theme.NewRegistry()
	require.True(t, ctx.ApplyTheme(reg, "dark"))

	require.NoError(t, reg.LoadJSON([]byte(aliasThemeJSON)))
	require.Equal(t, 1, reg.Added())
	require.Equal(t, 3, reg.Ignored()) // muted.foreground, bubble.radius, unknown.color
	require.NoError(t, reg.LoadJSON([]byte(aliasThemeJSON)))

	require.True(t, ctx.ApplyTheme(reg, "aliastheme")) // any case
	require.Equal(t, "AliasTheme", ctx.ThemeName())
	require.Equal(t, "dark", ctx.ThemeMode())

	cases := []struct {
		key  string
		want color.NRGBA
	}{
		{"region.background", color.NRGBA{250, 250, 250, 255}},
		{"region_bg", color.NRGBA{250, 250, 250, 255}},
		{"tool_button.text", color.NRGBA{0x11, 0x22, 0x33, 255}},
		{"button.text", color.NRGBA{0x44, 0x55, 0x66, 255}}, // exact wins over the alias
		{"button.background.selected", color.NRGBA{0x10, 0x10, 0x10, 255}},
		{"number_field.background", color.NRGBA{0x0a, 0x0b, 0x0c, 255}},
		{"user_interface.wcol_num.inner", color.NRGBA{0x0a, 0x0b, 0x0c, 255}},
	}
	for _, tc := range cases {
		got, ok := ctx.ThemeColor(tc.key)
		require.True(t, ok, tc.key)
		require.Equal(t, tc.want, got, tc.key)
	}

	num, ok := ctx.ThemeNum("button.border.width")
	require.True(t, ok)
	require.InDelta(t, 3.0, num, 0)

	num, ok = ctx.ThemeNum("button.corners.top_left")
	require.True(t, ok)
	require.InDelta(t, 0.0, num, 0)

	num, ok = ctx.ThemeNum("button.gradient.top")
	require.True(t, ok)
	require.InDelta(t, 7.0, num, 0)

	num, ok = ctx.ThemeNum("button.emboss.enabled")
	require.True(t, ok)
	require.InDelta(t, 0.0, num, 0)

	num, ok = ctx.ThemeNum("slider.roundness")
	require.True(t, ok)
	require.InDelta(t, 1.0, num, 1e-6) // "radius"

	num, ok = ctx.ThemeNum("panel.roundness")
	require.True(t, ok)
	require.InDelta(t, 0.4, num, 1e-6) // radius is for widgets only

	t.Run("CustomThemeKeys", func(t *testing.T) {
		c, ok := ctx.ThemeColor("muted.foreground")
		require.True(t, ok)
		require.Equal(t, color.NRGBA{0x86, 0x96, 0xa0, 255}, c)

		c, ok = ctx.ThemeColor("Muted.Foreground")
		require.True(t, ok)
		require.Equal(t, color.NRGBA{0x86, 0x96, 0xa0, 255}, c)

		num, ok := ctx.ThemeNum("bubble.radius")
		require.True(t, ok)
		require.InDelta(t, 14.0, num, 0)

		_, ok = ctx.ThemeColor("bubble.radius")
		require.False(t, ok)

		_, ok = ctx.ThemeNum("muted.foreground")
		require.False(t, ok)
		require.False(t, ctx.ThemeSetColor("muted.foreground", color.NRGBA{255, 255, 255, 255}))

		// gone with the theme
		require.True(t, ctx.ApplyTheme(reg, "dark"))

		_, ok = ctx.ThemeColor("muted.foreground")
		require.False(t, ok)

		_, ok = ctx.ThemeColor("region.background")
		require.True(t, ok)
	})
}

func TestContext_ThemeSetColor(t *testing.T) {
	ctx := NewContext(nil)
	t.Cleanup(ctx.Free)

	reg := theme.NewRegistry()
	require.True(t, ctx.ApplyTheme(reg, "dark"))

	gen := ctx.measureEpoch

	red := color.NRGBA{255, 0, 0, 255}
	require.True(t, ctx.ThemeSetColor("button.background", red))

	c, ok := ctx.ThemeColor("button.background")
	require.True(t, ok)
	require.Equal(t, color.NRGBA{255, 0, 0, 255}, c)
	require.True(t, ctx.ThemeSetColor("user_interface.wcol_regular.inner", red))

	c, _ = ctx.ThemeColor("regular.inner")

	require.Equal(t, color.NRGBA{255, 0, 0, 255}, c)
	require.False(t, ctx.ThemeSetColor("button.border.width", red))
	require.False(t, ctx.ThemeSetColor("button.nonsense", red))

	require.True(t, ctx.ThemeSetNum("button.roundness", 0.25))

	num, ok := ctx.ThemeNum("button.roundness")
	require.True(t, ok)
	require.InDelta(t, 0.25, num, 1e-6)
	require.True(t, ctx.ThemeSetNum("button.roundness", 7))

	num, _ = ctx.ThemeNum("button.roundness")
	require.InDelta(t, 1.0, num, 1e-6)
	require.True(t, ctx.ThemeSetNum("button.roundness", -2))

	num, _ = ctx.ThemeNum("button.roundness")

	require.InDelta(t, 0.0, num, 1e-6)

	require.True(t, ctx.ThemeSetNum("button.border.width", 4))

	num, _ = ctx.ThemeNum("button.border.width")
	require.InDelta(t, 4.0, num, 0)
	require.InDelta(t, 3.0, ctx.ThemeSnapshot().Regular.BorderExtra, 1e-6)
	require.True(t, ctx.ThemeSetNum("button.border.width", 0))

	num, _ = ctx.ThemeNum("button.border.width")
	require.InDelta(t, 0.0, num, 0)
	require.InDelta(t, -1.0, ctx.ThemeSnapshot().Regular.BorderExtra, 1e-6)

	t.Run("ThemeButtonFlags", func(t *testing.T) {
		require.True(t, ctx.ThemeSetNum("button.corners.top_left", 0))
		require.NotZero(t, ctx.ThemeSnapshot().Regular.SquareCorners&CnrTL)

		num, _ := ctx.ThemeNum("button.corners.top_left")
		require.InDelta(t, 0.0, num, 0)
		require.True(t, ctx.ThemeSetNum("button.corners.top_left", 1))
		require.Zero(t, ctx.ThemeSnapshot().Regular.SquareCorners&CnrTL)

		num, _ = ctx.ThemeNum("button.corners.top_left")
		require.InDelta(t, 1.0, num, 0)

		require.True(t, ctx.ThemeSetNum("button.emboss.enabled", 0))
		require.NotZero(t, ctx.ThemeSnapshot().Regular.NoEmboss)

		num, _ = ctx.ThemeNum("button.emboss.enabled")
		require.InDelta(t, 0.0, num, 0)
		require.True(t, ctx.ThemeSetNum("button.emboss.enabled", 1))
		require.Zero(t, ctx.ThemeSnapshot().Regular.NoEmboss)

		num, _ = ctx.ThemeNum("button.emboss.enabled")
		require.InDelta(t, 1.0, num, 0)
	})

	t.Run("ThemeShadow", func(t *testing.T) {
		require.True(t, ctx.ThemeSetNum("menu.shadow.strength", 9))

		num, _ := ctx.ThemeNum("menu.shadow.strength")
		require.InDelta(t, 1.0, num, 1e-6)
		require.True(t, ctx.ThemeSetNum("menu.shadow.size", -5))

		num, _ = ctx.ThemeNum("menu.shadow.size")
		require.InDelta(t, 0.0, num, 0)
		require.True(t, ctx.ThemeSetNum("menu.shadow.size", 1e300))

		num, _ = ctx.ThemeNum("menu.shadow.size")

		require.InDelta(t, 200.0, num, 0)
		require.False(t, ctx.ThemeSetNum("menu.shadow.size", math.Inf(1)))

		num, _ = ctx.ThemeNum("menu.shadow.size")
		require.InDelta(t, 200.0, num, 0)
	})

	require.False(t, ctx.ThemeSetNum("button.background", 1))

	require.NotSame(t, gen, ctx.measureEpoch)
}

func TestContext_ApplyTheme(t *testing.T) {
	t.Run("Apply", func(t *testing.T) {
		a, b := NewContext(newTestStack()), NewContext(newTestStack())

		defer a.Free()
		defer b.Free()

		left, right := theme.NewRegistry(), theme.NewRegistry()
		require.NoError(t, left.LoadJSON([]byte(`{"themes":[
		{"name":"shared","font.family":"Local","font.size":42,"shadow":false,"colors":{"text":"#123456","custom":2}},
		{"name":"Left only"}
	]}`)))
		require.NoError(t, right.LoadJSON([]byte(`{"themes":[{"name":"Shared","colors":{"text":"#abcdef"}}]}`)))
		require.True(t, a.ApplyTheme(left, "SHARED"))
		a.SetScale(1)

		require.Equal(t, "Local", RendererOf(a.Root()).FontFamily())
		require.InDelta(t, float32(42), RendererOf(a.Root()).FontSize(), 0)
		require.False(t, RendererOf(a.Root()).TextShadow())
		require.Empty(t, RendererOf(b.Root()).FontFamily())
		require.Equal(t, DefaultTheme(), b.ThemeSnapshot())
		require.True(t, b.ApplyTheme(right, "shared"))

		require.False(t, b.ApplyTheme(right, "Left only"))
		require.False(t, b.SetTheme("Left only"))
		require.Equal(t, color.NRGBA{18, 52, 86, 255}, a.ThemeSnapshot().Text)
		require.Equal(t, color.NRGBA{171, 205, 239, 255}, b.ThemeSnapshot().Text)
		require.Equal(t, 2, left.Added())
		require.Equal(t, 1, left.Ignored())

		require.NoError(t, left.LoadJSON([]byte(`{"themes":[{"name":"SHARED","colors":{"text":"#010203"}}]}`)))
		require.Equal(t, 2, left.Count())
		require.Equal(t, "SHARED", left.NameAt(0))
		require.Equal(t, "Left only", left.NameAt(1))
		require.Equal(t, color.NRGBA{18, 52, 86, 255}, a.ThemeSnapshot().Text)

		left.At(0).Text = color.NRGBA{}

		require.True(t, a.ApplyTheme(left, "shared"))
		require.Empty(t, RendererOf(a.Root()).FontFamily())
		require.Equal(t, color.NRGBA{1, 2, 3, 255}, a.ThemeSnapshot().Text)
		require.Equal(t, color.NRGBA{171, 205, 239, 255}, b.ThemeSnapshot().Text)
	})
	t.Run("Count", func(t *testing.T) {
		ctx := NewContext(nil)
		t.Cleanup(ctx.Free)

		reg := theme.NewRegistry()
		require.True(t, ctx.ApplyTheme(reg, "dark"))

		before := reg.Count()

		require.ErrorContains(t, reg.LoadJSON(nil), "no theme text")
		require.Equal(t, before, reg.Count())

		err := reg.LoadJSON([]byte(`{"name":"x","themes":[{"name":"Ok"},{ }]}`))
		require.ErrorContains(t, err, "themes[1]")
		require.Equal(t, before, reg.Count())

		require.ErrorContains(t, reg.LoadJSON([]byte(`{"themes": [`)), "theme file:")
		require.ErrorContains(t, reg.LoadJSON([]byte(`[1, 2]`)), `"themes"`)
		require.ErrorContains(t, reg.LoadJSON([]byte(`{"themes":[{"name":"X","mode":"purple"}]}`)), "mode must be")

		err = reg.LoadFile("no/such/file.json")
		require.ErrorIs(t, err, os.ErrNotExist)
		require.ErrorContains(t, err, "no/such/file.json")

		var many strings.Builder

		many.WriteString(`{"themes":[`)

		for i := range 65 {
			if i > 0 {
				many.WriteString(",")
			}

			many.WriteString(`{"name":"T`)
			many.WriteString(strings.Repeat("x", i+1))
			many.WriteString(`"}`)
		}

		many.WriteString(`]}`)

		registry := theme.NewRegistry()
		require.NoError(t, registry.LoadJSON([]byte(many.String())))
		require.Equal(t, 65, registry.Count())
		require.Equal(t, before, reg.Count())

		dir := t.TempDir()
		path := filepath.Join(dir, "theme.json")
		require.NoError(
			t,
			os.WriteFile(path, []byte(`{"themes":[{"name":"FromFile","colors":{"text":"#010203"}}]}`), 0o600),
		)
		require.NoError(t, reg.LoadFile(path))
		require.Equal(t, before+1, reg.Count())
		require.True(t, ctx.ApplyTheme(reg, "FromFile"))

		c, ok := ctx.ThemeColor("text")
		require.True(t, ok)
		require.Equal(t, color.NRGBA{1, 2, 3, 255}, c)
	})
	t.Run("At", func(t *testing.T) {
		ctx := NewContext(nil)
		t.Cleanup(ctx.Free)

		reg := theme.NewRegistry()
		require.True(t, ctx.ApplyTheme(reg, "dark"))

		before := reg.Count()

		src := `{"themes":[
	  {"name":"RegA","mode":"dark","radius":0.9,"colors":{"text":"#010203"}},
	  {"name":"RegB","mode":"light","colors":{"background":"#fafafa"}}
	]}`
		require.NoError(t, reg.LoadJSON([]byte(src)))
		require.Equal(t, 2, reg.Added())
		require.Equal(t, before+2, reg.Count())
		require.Equal(t, "RegA", reg.NameAt(before))
		require.Equal(t, "RegB", reg.NameAt(before+1))
		require.Empty(t, reg.NameAt(before+2))
		require.Nil(t, reg.At(-1))
		require.Nil(t, reg.At(before+2))

		require.NotNil(t, reg.At(before))
		require.Equal(t, color.NRGBA{1, 2, 3, 255}, reg.At(before).Text)
		require.InDelta(t, 0.9, reg.At(before).Regular.Roundness, 1e-6)
		require.InDelta(t, 0.4, reg.At(before).PanelRoundness, 1e-6)

		require.True(t, ctx.ApplyTheme(reg, "rega"))
		require.Equal(t, "RegA", ctx.ThemeName())
		require.Equal(t, "dark", ctx.ThemeMode())
		require.False(t, ctx.ThemeIsLight())

		require.True(t, ctx.ApplyTheme(reg, "regb"))
		require.Equal(t, "light", ctx.ThemeMode())
		require.True(t, ctx.ThemeIsLight())

		c, ok := ctx.ThemeColor("region.background")
		require.True(t, ok)
		require.Equal(t, color.NRGBA{250, 250, 250, 255}, c)

		// the same name replaces the older theme
		require.NoError(t, reg.LoadJSON([]byte(`{"themes":[{"name":"REGA","colors":{"text":"#040506"}}]}`)))
		require.Equal(t, 1, reg.Added())
		require.Equal(t, before+2, reg.Count())
		require.Equal(t, color.NRGBA{4, 5, 6, 255}, reg.At(before).Text)

		require.True(t, ctx.ApplyTheme(reg, "dark"))

		c, ok = ctx.ThemeColor("text")
		require.True(t, ok)
		require.Equal(t, color.NRGBA{230, 230, 230, 255}, c)
	})
	t.Run("LoadJSON", func(t *testing.T) {
		ctx := NewContext(nil)
		t.Cleanup(ctx.Free)

		reg := theme.NewRegistry()

		require.NoError(
			t,
			reg.LoadJSON([]byte(`{"themes":[{"name":"RegistryFailure","colors":{"text":"#010203","custom.old":1}}]}`)),
		)
		require.True(t, ctx.ApplyTheme(reg, "RegistryFailure"))

		count, active, generation := reg.Count(), ctx.ThemeSnapshot(), ctx.measureEpoch

		require.Equal(t, 1, reg.Added())
		require.Equal(t, 1, reg.Ignored())

		err := reg.LoadJSON(
			[]byte(
				`{"themes":[{"name":"registryfailure","colors":{"text":"#040506","custom.new":2}},{"name":"Invalid","mode":"purple"}]}`,
			),
		)
		require.Error(t, err)
		require.Zero(t, reg.Added())
		require.Equal(t, 1, reg.Ignored())
		require.Equal(t, count, reg.Count())
		require.Same(t, active, ctx.ThemeSnapshot())
		require.Same(t, generation, ctx.measureEpoch)
		require.Equal(t, color.NRGBA{1, 2, 3, 255}, reg.At(count-1).Text)

		value, ok := ctx.ThemeNum("custom.old")

		require.True(t, ok)
		require.InDelta(t, float64(1), value, 0)

		_, ok = ctx.ThemeNum("custom.new")
		require.False(t, ok)

		require.Error(t, reg.LoadJSON(nil))
		require.Zero(t, reg.Added())
		require.Zero(t, reg.Ignored())
		require.Equal(t, count, reg.Count())
	})
}
