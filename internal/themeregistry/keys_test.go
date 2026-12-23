// SPDX-License-Identifier: GPL-3.0-or-later

package themeregistry

import (
	"testing"

	"github.com/emad-elsaid/rasm/theme"
	"github.com/stretchr/testify/require"
)

func TestFindThemeKey(t *testing.T) {
	t.Run("schema", func(t *testing.T) {
		palette := theme.DarkTheme()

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
					_, ok := Color(&palette, nil, name)
					require.True(t, ok, name)
				} else {
					_, ok := Num(&palette, nil, name)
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
