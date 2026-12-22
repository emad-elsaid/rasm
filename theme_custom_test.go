// SPDX-License-Identifier: GPL-3.0-or-later

package rasm

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/emad-elsaid/rasm/theme"
	"github.com/stretchr/testify/require"
)

func TestFindThemeKey(t *testing.T) {
	t.Run("schema", func(t *testing.T) {
		ctx := NewContext(nil)
		t.Cleanup(ctx.Free)

		require.Equal(t, 370, themeKeyCount)

		seen := make(map[string]bool, themeKeyCount)
		for i := range themeKeyCount {
			k := themeKeyAt(i)
			if k.set >= 0 {
				name, blender := themePrefixes(k.set)

				k.name = name + "." + k.name

				if k.blender != "" && blender != "" {
					k.blender = "user_interface." + blender + "." + k.blender
				} else {
					k.blender = ""
				}
			}

			require.NotEmpty(t, k.name)
			require.False(t, seen[k.name], k.name)

			seen[k.name] = true

			check := func(name string) {
				require.Equal(t, i, findThemeKey(name), name)

				if k.kind == tkColor {
					_, ok := ctx.ThemeColor(name)
					require.True(t, ok, name)
				} else {
					_, ok := ctx.ThemeNum(name)
					require.True(t, ok, name)
				}
			}
			check(k.name)

			if k.blender != "" {
				check(k.blender)
			}
		}
	})

	t.Run("aliases", func(t *testing.T) {
		aliases := []string{
			"background", "foreground", "border",
			"primary.background",
			"primary.foreground",
			"secondary.background",
			"secondary.foreground",
			"accent.background",
			"accent.foreground",
			"popover.background",
			"popover.foreground",
			"input.border",
			"muted.background",
			"tab.background",
			"tab.foreground",
			"tab.active.background",
			"tab.active.foreground",
			"scrollbar.background",
			"scrollbar.thumb.background",
		}
		for _, name := range aliases {
			targets := theme.FindAlias(name)
			require.NotEmpty(t, targets, name)

			for _, target := range targets {
				require.GreaterOrEqual(t, findThemeKey(target), 0, target)
			}
		}
	})
}

func TestContext_ThemeColor(t *testing.T) {
	t.Run("ThemeKeyTableAgainstDarkPreset", func(t *testing.T) {
		ctx := NewContext(nil)
		t.Cleanup(ctx.Free)

		require.True(t, ctx.SetTheme("dark"))

		colors := []struct {
			key  string
			want [4]uint8
		}{
			{"region.background", [4]uint8{48, 48, 48, 255}},
			{"button.background", [4]uint8{84, 84, 84, 255}},
			{"checkbox.background", [4]uint8{84, 84, 84, 255}},
			{"slider.background", [4]uint8{84, 84, 84, 255}},
			{"panel.background", [4]uint8{61, 61, 61, 255}},
			{"panel.sub_background", [4]uint8{0, 0, 0, 31}},
			{"panel.border", [4]uint8{255, 255, 255, 17}},
			{"text", [4]uint8{230, 230, 230, 255}},
			{"text.highlight", [4]uint8{255, 255, 255, 255}},
			{"widget.emboss", [4]uint8{0, 0, 0, 38}},
			{"caret", [4]uint8{113, 168, 255, 255}},
			{"selection.background", [4]uint8{71, 114, 179, 128}},
			{"menu.background", [4]uint8{40, 40, 40, 255}},
			{"text_field.fill", [4]uint8{255, 255, 255, 51}},
			{"tooltip.text", [4]uint8{217, 217, 217, 255}},
			{"popup.background", [4]uint8{24, 24, 24, 255}},
			{"curve.fill", [4]uint8{0, 0, 0, 89}},
			{"pie_menu.fill", [4]uint8{84, 84, 84, 255}},
			{"file_browser.space.background", [4]uint8{40, 40, 40, 255}},
			{"file_browser.row_alternate", [4]uint8{255, 255, 255, 4}},
			{"node_editor.grid", [4]uint8{48, 48, 48, 255}},
			{"node_editor.node.selected", [4]uint8{237, 87, 0, 255}},
			{"area_header.background", [4]uint8{48, 48, 48, 255}},
			{"editor.outline.active", [4]uint8{255, 255, 255, 42}},
		}
		for _, tc := range colors {
			t.Run(tc.key, func(t *testing.T) {
				got, ok := ctx.ThemeColor(tc.key)
				require.True(t, ok)
				require.Equal(t, RGBA(tc.want), got)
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
			want [4]uint8
		}{
			{"regular.inner", [4]uint8{84, 84, 84, 255}},
			{"pulldown.text", [4]uint8{217, 217, 217, 255}},
			{"scroll.item", [4]uint8{84, 84, 84, 255}},
			{"panel_back", [4]uint8{61, 61, 61, 255}},
			{"region_bg", [4]uint8{48, 48, 48, 255}},
		}
		for _, tc := range shorts {
			got, ok := ctx.ThemeColor(tc.key)
			require.True(t, ok, tc.key)
			require.Equal(t, RGBA(tc.want), got, tc.key)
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

		reg := NewThemeRegistry()

		for _, colors := range []string{
			`"foreground":"#010203","button.text":"#040506"`,
			`"button.text":"#040506","foreground":"#010203"`,
		} {
			require.NoError(t, reg.LoadJSON([]byte(`{"themes":[{"name":"AliasOrder","colors":{`+colors+`}}]}`)))
			require.True(t, reg.Apply(ctx, "AliasOrder"))

			got, ok := ctx.ThemeColor("button.text")
			require.True(t, ok)
			require.Equal(t, RGBA([4]uint8{4, 5, 6, 255}), got)
		}
	})

	t.Run("ThemeReloadRequiresExplicitApply", func(t *testing.T) {
		ctx := NewContext(nil)
		t.Cleanup(ctx.Free)

		reg := NewThemeRegistry()
		require.NoError(t, reg.LoadJSON([]byte(`{"themes":[{"name":"Reload","colors":{"text":"#010203"}}]}`)))
		require.True(t, reg.Apply(ctx, "Reload"))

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
		require.True(t, reg.Apply(ctx, "Reload"))
		require.Equal(t, "Reload", ctx.ThemeName())

		color, ok := ctx.ThemeColor("text")

		require.True(t, ok)
		require.Equal(t, RGBA([4]uint8{7, 8, 9, 255}), color)
	})
}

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

func TestContext_ThemeNum(t *testing.T) {
	ctx := NewContext(nil)
	t.Cleanup(ctx.Free)

	reg := NewThemeRegistry()
	require.True(t, reg.Apply(ctx, "dark"))

	require.NoError(t, reg.LoadJSON([]byte(aliasThemeJSON)))
	require.Equal(t, 1, reg.Added())
	require.Equal(t, 3, reg.Ignored()) // muted.foreground, bubble.radius, unknown.color
	require.NoError(t, reg.LoadJSON([]byte(aliasThemeJSON)))

	require.True(t, reg.Apply(ctx, "aliastheme")) // any case
	require.Equal(t, "AliasTheme", ctx.ThemeName())
	require.Equal(t, "dark", ctx.ThemeMode())

	cases := []struct {
		key  string
		want [4]uint8
	}{
		{"region.background", [4]uint8{250, 250, 250, 255}},
		{"region_bg", [4]uint8{250, 250, 250, 255}},
		{"tool_button.text", [4]uint8{0x11, 0x22, 0x33, 255}},
		{"button.text", [4]uint8{0x44, 0x55, 0x66, 255}}, // exact wins over the alias
		{"button.background.selected", [4]uint8{0x10, 0x10, 0x10, 255}},
		{"number_field.background", [4]uint8{0x0a, 0x0b, 0x0c, 255}},
		{"user_interface.wcol_num.inner", [4]uint8{0x0a, 0x0b, 0x0c, 255}},
	}
	for _, tc := range cases {
		got, ok := ctx.ThemeColor(tc.key)
		require.True(t, ok, tc.key)
		require.Equal(t, RGBA(tc.want), got, tc.key)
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
		require.Equal(t, RGBA([4]uint8{0x86, 0x96, 0xa0, 255}), c)

		c, ok = ctx.ThemeColor("Muted.Foreground")
		require.True(t, ok)
		require.Equal(t, RGBA([4]uint8{0x86, 0x96, 0xa0, 255}), c)

		num, ok := ctx.ThemeNum("bubble.radius")
		require.True(t, ok)
		require.InDelta(t, 14.0, num, 0)

		_, ok = ctx.ThemeColor("bubble.radius")
		require.False(t, ok)

		_, ok = ctx.ThemeNum("muted.foreground")
		require.False(t, ok)
		require.False(t, ctx.ThemeSetColor("muted.foreground", [4]float32{1, 1, 1, 1}))

		// gone with the theme
		require.True(t, reg.Apply(ctx, "dark"))

		_, ok = ctx.ThemeColor("muted.foreground")
		require.False(t, ok)

		_, ok = ctx.ThemeColor("region.background")
		require.True(t, ok)
	})
}

func TestContext_ThemeSetColor(t *testing.T) {
	ctx := NewContext(nil)
	t.Cleanup(ctx.Free)

	reg := NewThemeRegistry()
	require.True(t, reg.Apply(ctx, "dark"))

	gen := ctx.measureEpoch

	red := [4]float32{1, 0, 0, 1}
	require.True(t, ctx.ThemeSetColor("button.background", red))

	c, ok := ctx.ThemeColor("button.background")
	require.True(t, ok)
	require.Equal(t, [4]float32{1, 0, 0, 1}, c)
	require.True(t, ctx.ThemeSetColor("user_interface.wcol_regular.inner", red))

	c, _ = ctx.ThemeColor("regular.inner")

	require.Equal(t, [4]float32{1, 0, 0, 1}, c)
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
