// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"os"
	"path/filepath"
	"strings"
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
	require.InDelta(t, float32(42), RendererOf(a.Root).FontSize(), 0)
	require.False(t, RendererOf(a.Root).TextShadow())
	require.Empty(t, RendererOf(b.Root).FontFamily())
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
	require.Empty(t, RendererOf(a.Root).FontFamily())
	require.Equal(t, [4]uint8{1, 2, 3, 255}, a.ThemeSnapshot().Text)
	require.Equal(t, [4]uint8{171, 205, 239, 255}, b.ThemeSnapshot().Text)
}

func TestThemeRegistry_Count(t *testing.T) {
	ctx := NewContext(nil)
	t.Cleanup(ctx.Free)

	reg := NewThemeRegistry()
	require.True(t, reg.Apply(ctx, "dark"))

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

	registry := NewThemeRegistry()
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
	require.True(t, reg.Apply(ctx, "FromFile"))

	c, ok := ctx.ThemeColor("text")
	require.True(t, ok)
	require.Equal(t, RGBA([4]uint8{1, 2, 3, 255}), c)
}

func TestThemeRegistry_At(t *testing.T) {
	ctx := NewContext(nil)
	t.Cleanup(ctx.Free)

	reg := NewThemeRegistry()
	require.True(t, reg.Apply(ctx, "dark"))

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
	require.Equal(t, [4]uint8{1, 2, 3, 255}, reg.At(before).Text)
	require.InDelta(t, 0.9, reg.At(before).Regular.Roundness, 1e-6)
	require.InDelta(t, 0.4, reg.At(before).PanelRoundness, 1e-6)

	require.True(t, reg.Apply(ctx, "rega"))
	require.Equal(t, "RegA", ctx.ThemeName())
	require.Equal(t, "dark", ctx.ThemeMode())
	require.False(t, ctx.ThemeIsLight())

	require.True(t, reg.Apply(ctx, "regb"))
	require.Equal(t, "light", ctx.ThemeMode())
	require.True(t, ctx.ThemeIsLight())

	c, ok := ctx.ThemeColor("region.background")
	require.True(t, ok)
	require.Equal(t, RGBA([4]uint8{250, 250, 250, 255}), c)

	// the same name replaces the older theme
	require.NoError(t, reg.LoadJSON([]byte(`{"themes":[{"name":"REGA","colors":{"text":"#040506"}}]}`)))
	require.Equal(t, 1, reg.Added())
	require.Equal(t, before+2, reg.Count())
	require.Equal(t, [4]uint8{4, 5, 6, 255}, reg.At(before).Text)

	require.True(t, reg.Apply(ctx, "dark"))

	c, ok = ctx.ThemeColor("text")
	require.True(t, ok)
	require.Equal(t, RGBA([4]uint8{230, 230, 230, 255}), c)
}

func TestThemeRegistry_LoadJSON(t *testing.T) {
	ctx := NewContext(nil)
	t.Cleanup(ctx.Free)

	reg := NewThemeRegistry()

	require.NoError(
		t,
		reg.LoadJSON([]byte(`{"themes":[{"name":"RegistryFailure","colors":{"text":"#010203","custom.old":1}}]}`)),
	)
	require.True(t, reg.Apply(ctx, "RegistryFailure"))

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
	require.Equal(t, [4]uint8{1, 2, 3, 255}, reg.At(count-1).Text)

	value, ok := ctx.ThemeNum("custom.old")

	require.True(t, ok)
	require.InDelta(t, float64(1), value, 0)

	_, ok = ctx.ThemeNum("custom.new")
	require.False(t, ok)

	require.Error(t, reg.LoadJSON(nil))
	require.Zero(t, reg.Added())
	require.Zero(t, reg.Ignored())
	require.Equal(t, count, reg.Count())
}
