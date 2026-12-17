// Theme registry regressions. SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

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
