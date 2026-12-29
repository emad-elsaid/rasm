// SPDX-License-Identifier: GPL-3.0-or-later

package theme

import (
	"image/color"

	"github.com/emad-elsaid/rasm/internal/scalar"
)

type themeEntry struct {
	key          int
	aliasTargets []string
	isColor      bool
	color        color.NRGBA
	num          float64
}

// Definition holds a resolved theme and its custom values, read-only after registration.
type Definition struct {
	Name       string
	Light      bool
	FontFamily string
	FontSize   float32
	shadow     int // -1: not set
	radius     float32
	entries    []themeEntry
	custom     map[string]*themeEntry
	Palette    Theme
}

func applyThemeEntry(t *Theme, e *themeEntry) {
	if e.key >= 0 {
		if e.isColor {
			themeKeySetColor(t, themeKeyAt(e.key), e.color)
		} else {
			themeKeySetNum(t, themeKeyAt(e.key), e.num)
		}

		return
	}

	if !e.isColor {
		return
	}

	for _, target := range e.aliasTargets {
		if i := findThemeKey(target); i >= 0 {
			themeKeySetColor(t, themeKeyAt(i), e.color)
		}
	}
}

// applyThemeValues applies the radius first, then short names, then exact keys.
func applyThemeValues(t *Theme, d *Definition) {
	if d.shadow >= 0 {
		t.NoTextShadow = d.shadow == 0
	}

	if d.radius >= 0 {
		for set := setRegular; set <= setCurve; set++ {
			themeWCol(t, set).Roundness = scalar.Clamp(d.radius, 0, 1)
		}
	}

	for i := range d.entries {
		if d.entries[i].key < 0 {
			applyThemeEntry(t, &d.entries[i])
		}
	}

	for i := range d.entries {
		if d.entries[i].key >= 0 {
			applyThemeEntry(t, &d.entries[i])
		}
	}
}

func materializeTheme(d *Definition) Theme {
	var t Theme

	if d.Light {
		t = LightTheme()
	} else {
		t = DarkTheme()
	}

	applyThemeValues(&t, d)

	return t
}

func themeCustomFind(d *Definition, key string) *themeEntry {
	if d == nil || key == "" {
		return nil
	}

	return d.custom[fold(key)]
}
