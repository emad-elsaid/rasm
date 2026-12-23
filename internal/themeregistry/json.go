// SPDX-License-Identifier: GPL-3.0-or-later

package themeregistry

import (
	"fmt"
	"strings"

	"github.com/emad-elsaid/rasm/internal/orderedjson"
	"github.com/emad-elsaid/rasm/theme"
)

// MaxJSON bounds the bytes accepted by both file and memory loaders.
const MaxJSON = 16 * 1024 * 1024

func addThemeCustom(d *Definition, key string, v *orderedjson.Value) {
	var e themeEntry

	switch v.Kind {
	case orderedjson.String:
		c, ok := theme.ParseColor(v.Str)
		if !ok {
			return
		}

		e.isColor = true
		e.color = c
	case orderedjson.Number:
		e.num = v.Num
	case orderedjson.Bool:
		e.num = themeBoolNum(v.B)
	case orderedjson.Null, orderedjson.Array, orderedjson.Object:
		return
	}

	if d.custom == nil {
		d.custom = make(map[string]*themeEntry)
	}

	d.custom[fold(key)] = &e
}

func addThemeEntry(d *Definition, key string, v *orderedjson.Value, ignored *int) {
	if v.Kind == orderedjson.Null {
		return
	}

	k := findThemeKey(key)

	var alias []string

	if k < 0 {
		alias = theme.FindAlias(key)
	}

	if k < 0 && alias == nil {
		*ignored++

		addThemeCustom(d, key, v)

		return
	}

	e := themeEntry{key: k, aliasTargets: alias}

	switch v.Kind {
	case orderedjson.String:
		c, ok := theme.ParseColor(v.Str)
		if !ok || (k >= 0 && themeKeyAt(k).kind != tkColor) {
			*ignored++

			return
		}

		e.isColor = true
		e.color = c
	case orderedjson.Number, orderedjson.Bool:
		if alias != nil || (k >= 0 && themeKeyAt(k).kind == tkColor) {
			*ignored++

			return
		}

		if v.Kind == orderedjson.Number {
			e.num = v.Num
		} else {
			e.num = themeBoolNum(v.B)
		}
	case orderedjson.Null, orderedjson.Array, orderedjson.Object:
		*ignored++

		return
	}

	d.entries = append(d.entries, e)
}

func definitionFromJSON(v *orderedjson.Value, index int, ignored *int) (*Definition, error) {
	var name string

	if v.Kind == orderedjson.Object {
		if n := v.Get("name"); n != nil && n.Kind == orderedjson.String {
			name = n.Str
		}
	}

	if name == "" {
		return nil, fmt.Errorf("themes[%d]: a theme needs a \"name\"", index)
	}

	d := &Definition{Name: name, shadow: -1, radius: -1}

	if mode := v.Get("mode"); mode != nil && mode.Kind == orderedjson.String {
		if strings.EqualFold(mode.Str, "light") {
			d.Light = true
		} else if !strings.EqualFold(mode.Str, "dark") {
			return nil, fmt.Errorf("theme \"%s\": mode must be \"light\" or \"dark\"", name)
		}
	}

	if fam := v.Get("font.family"); fam != nil && fam.Kind == orderedjson.String {
		d.FontFamily = fam.Str
	}

	if size := v.Get("font.size"); size != nil && size.Kind == orderedjson.Number && size.Num > 0 {
		d.FontSize = clamp(float32(size.Num), 6, 48)
	}

	if shadow := v.Get("shadow"); shadow != nil && shadow.Kind == orderedjson.Bool {
		d.shadow = int(themeBoolNum(shadow.B))
	}

	if radius := v.Get("radius"); radius != nil && radius.Kind == orderedjson.Number {
		d.radius = float32(clamp(radius.Num, 0, 1))
	}

	if colors := v.Get("colors"); colors != nil && colors.Kind == orderedjson.Object {
		for i := range colors.Obj {
			m := &colors.Obj[i]
			addThemeEntry(d, m.Key, &m.Val, ignored)
		}
	}

	return d, nil
}

// Parse decodes all definitions in order or returns none if any definition fails.
func Parse(data []byte, ignored *int, badTheme error) ([]*Definition, error) {
	if data == nil {
		return nil, fmt.Errorf("%w: no theme text", badTheme)
	}

	if len(data) > MaxJSON {
		return nil, fmt.Errorf("%w: input larger than %d bytes", badTheme, MaxJSON)
	}

	text := data
	if len(text) >= 3 && text[0] == 0xEF && text[1] == 0xBB && text[2] == 0xBF {
		text = text[3:]
	}

	root, err := orderedjson.Parse(text)
	if err != nil {
		return nil, fmt.Errorf("theme file: %w", err)
	}

	if root.Kind != orderedjson.Object {
		return nil, fmt.Errorf("%w: expected an object with a \"themes\" array", badTheme)
	}

	themes := root.Get("themes")
	if themes == nil || themes.Kind != orderedjson.Array {
		return nil, fmt.Errorf("%w: expected an object with a \"themes\" array", badTheme)
	}

	parsed := make([]*Definition, 0, len(themes.Arr))
	for i := range themes.Arr {
		d, err := definitionFromJSON(&themes.Arr[i], i, ignored)
		if err != nil {
			return nil, fmt.Errorf("theme file: %w", err)
		}

		d.Palette = materializeTheme(d)
		parsed = append(parsed, d)
	}

	return parsed, nil
}
