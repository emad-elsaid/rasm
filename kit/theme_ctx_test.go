// Per-context themes: two windows may differ, and a pinned one ignores
// the process-wide default.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit/theme"

	"github.com/emad-elsaid/bui-go/gpu"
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
