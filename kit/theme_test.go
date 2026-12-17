// Per-context themes: two windows may differ, and a pinned one ignores
// the process-wide default.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"fmt"
	"sync"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit/theme"
	"github.com/stretchr/testify/require"
)

func TestContextTheme(t *testing.T) {
	defer func() { _ = SetTheme("dark") }()
	_ = SetTheme("dark")
	a := NewContext(newTestStack())
	b := NewContext(newTestStack())
	require.Equal(t, theme.DarkTheme, *a.Theme)
	require.Equal(t, theme.DarkTheme, *b.Theme)

	require.True(t, a.SetTheme("light"))
	require.NotSame(t, a.Theme, b.Theme)
	require.True(t, a.ThemePinned)
	require.Equal(t, theme.LightTheme, *a.Theme)

	// a later process-wide change reaches b but not the pinned a
	_ = SetTheme("dark")
	require.Equal(t, theme.DarkTheme, *b.Theme)
	require.Equal(t, theme.LightTheme, *a.Theme, "a pinned context keeps its theme")

	// rendering leaves the pinned theme on the context
	a.Render(gpu.NewRaster(40, 20), 40, 20, true)
	require.Equal(t, theme.LightTheme, *a.Theme)
}

func TestSetThemeEmptyIsUnknown(t *testing.T) {
	require.ErrorIs(t, SetTheme(""), ErrUnknownTheme)
}

func TestThemeRegistryFailedLoadCounters(t *testing.T) {
	saveThemeState(t)

	require.NoError(
		t,
		ThemeLoadJSON([]byte(`{"themes":[{"name":"RegistryFailure","colors":{"text":"#010203","custom.old":1}}]}`)),
	)
	require.NoError(t, SetTheme("RegistryFailure"))
	count, active, generation := ThemeCount(), ActiveTheme(), ThemeGen()
	require.Equal(t, 1, ThemeAdded())
	require.Equal(t, 1, ThemeIgnored())

	err := ThemeLoadJSON(
		[]byte(
			`{"themes":[{"name":"registryfailure","colors":{"text":"#040506","custom.new":2}},{"name":"Invalid","mode":"purple"}]}`,
		),
	)
	require.Error(t, err)
	require.Zero(t, ThemeAdded())
	require.Equal(t, 1, ThemeIgnored())
	require.Equal(t, count, ThemeCount())
	require.Same(t, active, ActiveTheme())
	require.Equal(t, generation, ThemeGen())
	require.Equal(t, [4]uint8{1, 2, 3, 255}, ThemeAt(count-1).Text)
	value, ok := ThemeNum("custom.old")
	require.True(t, ok)
	require.Equal(t, float64(1), value)
	_, ok = ThemeNum("custom.new")
	require.False(t, ok)

	require.Error(t, ThemeLoadJSON(nil))
	require.Zero(t, ThemeAdded())
	require.Zero(t, ThemeIgnored())
	require.Equal(t, count, ThemeCount())
}

func TestThemeRegistryReplacementResetsTextOverrides(t *testing.T) {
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

	require.NoError(t, ThemeLoadJSON([]byte(`{"themes":[{"name":"textreplacement","font.size":14}]}`)))
	require.Equal(t, "", FontFamily())
	require.Equal(t, float32(14), FontSizePoints())
	require.True(t, TextShadow())

	require.NoError(t, ThemeLoadJSON([]byte(`{"themes":[{"name":"TextReplacement"}]}`)))
	require.Equal(t, "", FontFamily())
	require.Equal(t, float32(11), FontSizePoints())
	require.True(t, TextShadow())
}

func TestThemeRegistryReplacementFollowingAndPinnedContexts(t *testing.T) {
	saveThemeState(t)

	require.NoError(t, ThemeLoadJSON([]byte(`{"themes":[{"name":"ContextReplacement","colors":{"text":"#010203"}}]}`)))
	require.NoError(t, SetTheme("ContextReplacement"))
	following := NewContext(newTestStack())
	t.Cleanup(following.Free)
	pinned := NewContext(newTestStack())
	t.Cleanup(pinned.Free)
	require.True(t, pinned.SetTheme("light"))
	pinnedTheme := pinned.Theme
	oldTheme := following.Theme

	require.NoError(t, ThemeLoadJSON([]byte(`{"themes":[{"name":"contextreplacement","colors":{"text":"#040506"}}]}`)))
	require.Same(t, oldTheme, following.Theme)
	following.LayoutDirty, following.FullDirty = false, false
	following.adoptTheme()
	pinned.adoptTheme()
	require.Same(t, ActiveTheme(), following.Theme)
	require.Equal(t, [4]uint8{4, 5, 6, 255}, following.Theme.Text)
	require.True(t, following.LayoutDirty)
	require.True(t, following.FullDirty)
	require.Same(t, pinnedTheme, pinned.Theme)
	require.True(t, pinned.ThemePinned)
}

func TestUpdateSettingsKeepsNestedUpdate(t *testing.T) {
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

func TestUpdateActiveThemeKeepsNestedUpdate(t *testing.T) {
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

// Race test: run with -race.
func TestThemeRegistryConcurrent(t *testing.T) {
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
}
