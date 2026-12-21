// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestThemeRegistry_Apply(t *testing.T) {
	a, b := NewContext(newTestStack()), NewContext(newTestStack())

	defer a.Free()
	defer b.Free()

	left, right := NewThemeRegistry(), NewThemeRegistry()
	require.NoError(t, left.LoadJSON([]byte(`{"themes":[
		{"name":"shared","font.family":"Local","font.size":42,"shadow":false,"colors":{"text":"#123456","custom":2}},
		{"name":"Left only"}
	]}`)))
	require.NoError(t, right.LoadJSON([]byte(`{"themes":[{"name":"Shared","colors":{"text":"#abcdef"}}]}`)))
	require.True(t, left.Apply(a, "SHARED"))
	a.SetScale(1)

	require.Equal(t, "Local", RendererOf(a.Root).FontFamily())
	require.Equal(t, float32(42), RendererOf(a.Root).FontSize())
	require.False(t, RendererOf(a.Root).TextShadow())
	require.Equal(t, "", RendererOf(b.Root).FontFamily())
	require.Equal(t, DefaultTheme(), b.ThemeSnapshot())
	require.True(t, right.Apply(b, "shared"))

	require.False(t, right.Apply(b, "Left only"))
	require.False(t, b.SetTheme("Left only"))
	require.Equal(t, [4]uint8{18, 52, 86, 255}, a.ThemeSnapshot().Text)
	require.Equal(t, [4]uint8{171, 205, 239, 255}, b.ThemeSnapshot().Text)
	require.Equal(t, 2, left.Added())
	require.Equal(t, 1, left.Ignored())

	require.NoError(t, left.LoadJSON([]byte(`{"themes":[{"name":"SHARED","colors":{"text":"#010203"}}]}`)))
	require.Equal(t, 2, left.Count())
	require.Equal(t, "SHARED", left.NameAt(0))
	require.Equal(t, "Left only", left.NameAt(1))
	require.Equal(t, [4]uint8{18, 52, 86, 255}, a.ThemeSnapshot().Text)

	left.At(0).Text = [4]uint8{}

	require.True(t, left.Apply(a, "shared"))
	require.Equal(t, "", RendererOf(a.Root).FontFamily())
	require.Equal(t, [4]uint8{1, 2, 3, 255}, a.ThemeSnapshot().Text)
	require.Equal(t, [4]uint8{171, 205, 239, 255}, b.ThemeSnapshot().Text)
}
