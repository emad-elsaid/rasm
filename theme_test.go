// Per-context themes: two windows may differ, and a pinned one ignores
// the process-wide default.
//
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
	defer func() { _ = SetTheme("dark") }()

	_ = SetTheme("dark")

	a := NewContext(newTestStack())
	b := NewContext(newTestStack())

	require.Equal(t, theme.DarkTheme, *a.ThemeSnapshot())
	require.Equal(t, theme.DarkTheme, *b.ThemeSnapshot())

	require.True(t, a.SetTheme("light"))
	require.NotSame(t, a.ThemeSnapshot(), b.ThemeSnapshot())
	require.Nil(t, b.Theme)
	require.Equal(t, theme.LightTheme, *a.Theme)
	require.False(t, RendererOf(a.Root).TextShadow())
	require.True(t, RendererOf(b.Root).TextShadow())
	require.InDelta(t, 0.2, a.Theme.Num.Roundness, 1e-6)

	// a later process-wide change reaches b but not the pinned a
	_ = SetTheme("dark")

	require.Equal(t, theme.DarkTheme, *b.ThemeSnapshot())
	require.Equal(t, theme.LightTheme, *a.Theme, "a pinned context keeps its theme")

	// rendering leaves the pinned theme on the context
	_, drawErr := a.Render(gpu.NewRaster(40, 20), 40, 20, true)
	require.NoError(t, drawErr)
	require.Equal(t, theme.LightTheme, *a.Theme)
	require.True(t, a.SetTheme("dark"))
	require.NoError(t, SetTheme("light"))
	require.False(t, TextShadow())
	require.True(t, RendererOf(a.Root).TextShadow())
	require.False(t, RendererOf(b.Root).TextShadow())
	SetTextShadow(true)

	require.True(t, RendererOf(b.Root).TextShadow())
	require.NoError(t, SetTheme("light"))
	require.False(t, TextShadow())
}

func TestSetTheme(t *testing.T) {
	t.Run("SetThemeEmptyIsUnknown", func(t *testing.T) {
		require.ErrorIs(t, SetTheme(""), ErrUnknownTheme)
	})

	t.Run("ThemeRegistryReplacementFollowingAndPinnedContexts", func(t *testing.T) {
		saveThemeState(t)

		require.NoError(
			t,
			ThemeLoadJSON([]byte(`{"themes":[{"name":"ContextReplacement","colors":{"text":"#010203"}}]}`)),
		)
		require.NoError(t, SetTheme("ContextReplacement"))

		following := NewContext(newTestStack())
		t.Cleanup(following.Free)

		pinned := NewContext(newTestStack())
		t.Cleanup(pinned.Free)
		require.True(t, pinned.SetTheme("light"))

		pinnedTheme := pinned.Theme

		require.NoError(
			t,
			ThemeLoadJSON([]byte(`{"themes":[{"name":"contextreplacement","colors":{"text":"#040506"}}]}`)),
		)
		require.Nil(t, following.Theme)

		following.LayoutDirty, following.FullDirty = false, false
		following.adoptTheme()
		pinned.adoptTheme()

		require.Same(t, ActiveTheme(), following.ThemeSnapshot())
		require.Equal(t, [4]uint8{4, 5, 6, 255}, following.ThemeSnapshot().Text)
		require.True(t, following.LayoutDirty)
		require.True(t, following.FullDirty)
		require.Same(t, pinnedTheme, pinned.Theme)
	})

	// Race test: run with -race.
	t.Run("ThemeRegistryConcurrent", func(t *testing.T) {
		saveThemeState(t)
		contextsMu.Lock() // contexts leaked by other tests have unsynchronized hosts

		saved := contexts

		contexts = nil
		contextsMu.Unlock()
		t.Cleanup(func() {
			contextsMu.Lock()

			contexts = saved
			contextsMu.Unlock()
		})

		var wg sync.WaitGroup

		for w := range 4 {
			wg.Add(1)

			go func(w int) {
				defer wg.Done()

				for range 50 {
					name := fmt.Sprintf("Race%d", w)

					_ = ThemeLoadJSON(
						[]byte(
							`{"themes":[{"name":"` + name + `","colors":{"button.background":"#102030","bogus.key":1}}]}`,
						),
					)
					_ = SetTheme(name)
					_ = SetTheme("dark")

					ThemeCount()
					ThemeAt(0)

					ThemeNameAt(0)
					ThemeIgnored()
					ThemeAdded()
					ThemeColor("button.background")
					ThemeNum("button.roundness")
					ThemeSetNum("slider.roundness", 0.5)
				}
			}(w)
		}

		wg.Wait()
	})
}

func TestTextShadow(t *testing.T) {
	saveThemeState(t)

	require.NoError(
		t,
		ThemeLoadJSON(
			[]byte(`{"themes":[{"name":"TextReplacement","font.family":"Example","font.size":19,"shadow":false}]}`),
		),
	)
	require.NoError(t, SetTheme("TextReplacement"))
	require.Equal(t, "Example", FontFamily())
	require.Equal(t, float32(19), FontSizePoints())
	require.False(t, TextShadow())
	SetTextShadow(true)
	require.True(t, TextShadow())

	require.NoError(t, ThemeLoadJSON([]byte(`{"themes":[{"name":"textreplacement","font.size":14}]}`)))
	require.Equal(t, "", FontFamily())
	require.Equal(t, float32(14), FontSizePoints())
	require.True(t, TextShadow())

	require.NoError(t, ThemeLoadJSON([]byte(`{"themes":[{"name":"TextReplacement"}]}`)))
	require.Equal(t, "", FontFamily())
	require.Equal(t, float32(11), FontSizePoints())
	require.True(t, TextShadow())
}

func TestUpdateSettings(t *testing.T) {
	saveThemeState(t)
	SetScale(1)
	SetFontSize(11)

	first := true

	updateSettings(func(s *runtimeSettings) {
		if first {
			first = false

			SetScale(2) // a concurrent writer lands mid-update
		}

		s.fontPoints = 20
	})
	require.Equal(t, float32(2), settingsNow().scale)
	require.Equal(t, float32(20), settingsNow().fontPoints)
}

func TestUpdateActiveTheme(t *testing.T) {
	saveThemeState(t)
	require.NoError(t, SetTheme("dark"))

	first := true

	updateActiveTheme(func(th *Theme) {
		if first {
			first = false

			require.True(t, ThemeSetNum("button.roundness", 0.25))
		}

		themeKeySetNum(th, findThemeKey("slider.roundness"), 0.75)
	})

	b, _ := ThemeNum("button.roundness")
	s, _ := ThemeNum("slider.roundness")

	require.InDelta(t, 0.25, b, 1e-6)
	require.InDelta(t, 0.75, s, 1e-6)
}

func TestSetTextShadow(t *testing.T) {
	defer func() {
		SetTextShadow(true)
		SetTextShadowStyle(1)
	}()

	col := [4]uint8{255, 255, 255, 255}

	// the window is opaque: the shadow blends over its background
	white := [4]float32{1, 1, 1, 1}

	SetTextShadow(false)

	r0 := drawRig(80, 24)

	testRD.FillF(0, 0, 80, 24, white)
	testRD.TextOut(10, 18, "o", col, false)

	SetTextShadow(true)
	t.Cleanup(func() { testRD.Shadow = 1 })

	testRD.Shadow = 1

	r1 := drawRig(80, 24)

	testRD.FillF(0, 0, 80, 24, white)
	testRD.TextOut(10, 18, "o", col, false)
	require.NotEqual(t, r0.Pixels(), r1.Pixels(), "style 1 darkens the shadowed pixels")

	// the drop shadow sits 1 px down: some pixels are darker than without it
	darker := 0

	for i := range r0.Pixels() {
		if r1.Pixels()[i]&0xFF < r0.Pixels()[i]&0xFF {
			darker++
		}
	}

	require.Greater(t, darker, 0, "the drop shadow darkens the row under the glyph")

	testRD.Shadow = 3

	r3 := drawRig(80, 24)

	testRD.FillF(0, 0, 80, 24, white)
	testRD.TextOut(10, 18, "o", col, false)
	require.NotEqual(t, r0.Pixels(), r3.Pixels(), "style 3 draws a shadow")
	require.Equal(t, r1.Pixels(), r3.Pixels(), "Blender filters styles 1 and 3 identically")
}

func TestThemeName(t *testing.T) {
	require.Equal(t, "dark", ThemeName())

	dark := ActiveTheme().Text

	require.NoError(t, SetTheme("Blender Light"))
	require.Equal(t, "light", ThemeName())
	require.NotEqual(t, dark, ActiveTheme().Text)
	require.True(t, ThemeIsLight())
	require.ErrorIs(t, SetTheme("no-such-theme"), ErrUnknownTheme)
	require.Equal(t, "light", ThemeName()) // stays
	// and back
	require.NoError(t, SetTheme("dark"))
}

func TestThemeEnvInit(t *testing.T) {
	oldTheme, oldName, oldLight := ActiveTheme(), ThemeName(), ThemeIsLight()
	oldMarked, oldDef := themeMarked.Load(), activeDef

	defer func() {
		setActiveTheme(*oldTheme)
		setThemeName(oldName)
		themeLight.Store(oldLight)
		themeMarked.Store(oldMarked)

		activeDef = oldDef
	}()

	reset := func(env string) {
		t.Setenv("RASM_THEME", env)
		themeMarked.Store(false)
		setActiveTheme(theme.DarkTheme)
		setThemeName("dark")
		themeLight.Store(false)

		activeDef = nil

		ctx := NewContext(newTestStack())
		t.Cleanup(ctx.Free)
	}

	reset("light")
	require.True(t, ThemeIsLight())
	require.Equal(t, "light", ThemeName())

	reset("dark")
	require.False(t, ThemeIsLight())

	// Blender's preset names resolve too
	reset("Blender Light")
	require.True(t, ThemeIsLight())

	// unknown names keep the default and the env is not consulted again
	reset("no-such-theme")
	require.False(t, ThemeIsLight())
	t.Setenv("RASM_THEME", "light")
	require.False(t, ThemeIsLight())

	// an explicit SetTheme wins over the environment
	t.Setenv("RASM_THEME", "light")
	themeMarked.Store(false)
	setActiveTheme(theme.DarkTheme)
	setThemeName("dark")
	themeLight.Store(false)

	activeDef = nil

	require.NoError(t, SetTheme("dark"))

	ctx := NewContext(newTestStack())
	t.Cleanup(ctx.Free)

	require.False(t, ThemeIsLight())
}

func TestSetScale(t *testing.T) {
	// scale 1: dpi 72, px 1, unit 20, pad 8, font 11, line height 16
	require.Equal(t, 20, Unit())
	require.InDelta(t, 1.0, Px(), 0)
	require.Equal(t, 8, Pad())
	require.InDelta(t, 11.0, testRD.FontSize(), 0)
	require.InDelta(t, 16.0, testRD.LineHeight(), 0)

	// scale 0.75: dpi 54, px max(1, 54/64) = 1, unit round(13.5)+2 = 16
	SetScale(0.75)
	require.Equal(t, 16, Unit())
	require.InDelta(t, 1.0, Px(), 0)
	// the clamp floor
	SetScale(0.1)
	require.InDelta(t, 0.5, Scale(), 0)
	SetScale(1)
}

func TestTextMode(t *testing.T) {
	original := TextMode()

	t.Cleanup(func() { SetTextMode(original) })
	require.Equal(t, gpu.TextSnap, original)

	render := func(mode gpu.TextMode) []uint32 {
		SetTextMode(mode)

		r := gpu.NewRaster(200, 40)
		rd := NewRenderer()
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

func TestSetTextShadowStyle(t *testing.T) {
	old := TextShadowStyle()
	defer SetTextShadowStyle(old)

	SetTextShadowStyle(3)
	require.Equal(t, 3, NewRenderer().Shadow)
}
