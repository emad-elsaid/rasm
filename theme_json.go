// SPDX-License-Identifier: GPL-3.0-or-later

// Ordered theme JSON parsing and loading.

package rasm

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/emad-elsaid/rasm/internal/orderedjson"
	"github.com/emad-elsaid/rasm/internal/themeregistry"
	"github.com/emad-elsaid/rasm/theme"
)

// -- theme definitions from JSON --------------------------------------

func addThemeCustom(d *themeDef, key string, v *orderedjson.Value) error {
	var e themeEntry

	switch v.Kind {
	case orderedjson.String:
		c, ok := theme.ParseColor(v.Str)
		if !ok {
			return nil
		}

		e.isColor = true
		e.color = c
	case orderedjson.Number:
		e.num = v.Num
	case orderedjson.Bool:
		e.num = themeBoolNum(v.B)
	case orderedjson.Null, orderedjson.Array, orderedjson.Object:
		return nil
	}

	if d.custom == nil {
		d.custom = make(map[string]*themeEntry)
	}

	e.name = key
	d.custom[themeregistry.Fold(key)] = &e

	return nil
}

func addThemeEntry(d *themeDef, key string, v *orderedjson.Value, ignored *int) error {
	if v.Kind == orderedjson.Null {
		return nil
	}

	k := findThemeKey(key)

	var alias []string

	if k < 0 {
		alias = theme.FindAlias(key)
	}

	if k < 0 && alias == nil {
		*ignored++

		return addThemeCustom(d, key, v)
	}

	e := themeEntry{key: k, aliasTargets: alias, name: key}

	switch v.Kind {
	case orderedjson.String:
		c, ok := theme.ParseColor(v.Str)
		if !ok || (k >= 0 && themeKeys[k].kind != tkColor) {
			*ignored++

			return nil
		}

		e.isColor = true
		e.color = c
	case orderedjson.Number, orderedjson.Bool:
		if alias != nil || (k >= 0 && themeKeys[k].kind == tkColor) {
			*ignored++

			return nil
		}

		if v.Kind == orderedjson.Number {
			e.num = v.Num
		} else {
			e.num = themeBoolNum(v.B)
		}
	case orderedjson.Null, orderedjson.Array, orderedjson.Object:
		*ignored++

		return nil
	}

	d.entries = append(d.entries, e)

	return nil
}

func themeDefFromJSON(v *orderedjson.Value, index int, ignored *int) (*themeDef, error) {
	var name string

	if v.Kind == orderedjson.Object {
		if n := v.Get("name"); n != nil && n.Kind == orderedjson.String {
			name = n.Str
		}
	}

	if name == "" {
		return nil, fmt.Errorf("themes[%d]: a theme needs a \"name\"", index)
	}

	d := &themeDef{name: name, shadow: -1, radius: -1}

	if mode := v.Get("mode"); mode != nil && mode.Kind == orderedjson.String {
		if strings.EqualFold(mode.Str, "light") {
			d.light = true
		} else if !strings.EqualFold(mode.Str, "dark") {
			return nil, fmt.Errorf("theme \"%s\": mode must be \"light\" or \"dark\"", name)
		}
	}

	if fam := v.Get("font.family"); fam != nil && fam.Kind == orderedjson.String {
		d.fontFamily = fam.Str
	}

	if size := v.Get("font.size"); size != nil && size.Kind == orderedjson.Number && size.Num > 0 {
		d.fontSize = ClampF(float32(size.Num), 6, 48)
	}

	if shadow := v.Get("shadow"); shadow != nil && shadow.Kind == orderedjson.Bool {
		d.shadow = int(themeBoolNum(shadow.B))
	}

	if radius := v.Get("radius"); radius != nil && radius.Kind == orderedjson.Number {
		d.radius = float32(ClampD(radius.Num, 0, 1))
	}

	if colors := v.Get("colors"); colors != nil && colors.Kind == orderedjson.Object {
		for i := range colors.Obj {
			m := &colors.Obj[i]
			if err := addThemeEntry(d, m.Key, &m.Val, ignored); err != nil {
				return nil, err
			}
		}
	}

	return d, nil
}

// LoadJSON registers themes in file order, leaving existing definitions intact on error.
func (r *ThemeRegistry) LoadJSON(data []byte) error {
	var ignored int

	parsed, err := parseThemes(data, &ignored)

	r.mu.Lock()

	r.ignored = ignored
	r.added = len(parsed)

	for _, d := range parsed {
		r.defs.Register(d)
	}

	r.mu.Unlock()

	return err
}

func parseThemes(data []byte, ignored *int) ([]*themeDef, error) {
	if data == nil {
		return nil, fmt.Errorf("%w: no theme text", ErrBadTheme)
	}

	if len(data) > maxJSON {
		return nil, fmt.Errorf("%w: input larger than %d bytes", ErrBadTheme, maxJSON)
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
		return nil, fmt.Errorf("%w: expected an object with a \"themes\" array", ErrBadTheme)
	}

	themes := root.Get("themes")
	if themes == nil || themes.Kind != orderedjson.Array {
		return nil, fmt.Errorf("%w: expected an object with a \"themes\" array", ErrBadTheme)
	}

	parsed := make([]*themeDef, 0, len(themes.Arr))
	for i := range themes.Arr {
		d, err := themeDefFromJSON(&themes.Arr[i], i, ignored)
		if err != nil {
			return nil, fmt.Errorf("theme file: %w", err)
		}

		d.theme = materializeTheme(d)
		parsed = append(parsed, d)
	}

	return parsed, nil
}

// LoadFile reads a bounded JSON theme file into this registry.
func (r *ThemeRegistry) LoadFile(path string) error {
	if path == "" {
		return fmt.Errorf("theme file %q: %w", path, os.ErrNotExist)
	}

	f, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("theme file %q: %w", path, err)
	}

	defer func() { _ = f.Close() }()

	if st, err := f.Stat(); err == nil && st.Mode().IsRegular() && st.Size() > maxJSON {
		return fmt.Errorf("%w: %q is too large", ErrBadTheme, path)
	}

	data, err := io.ReadAll(io.LimitReader(f, maxJSON+1))
	if err != nil {
		return fmt.Errorf("theme file %q: %w", path, err)
	}

	if len(data) > maxJSON {
		return fmt.Errorf("%w: %q is too large", ErrBadTheme, path)
	}

	return r.LoadJSON(data)
}
