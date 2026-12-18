// Ordered theme JSON parsing and loading.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package kit

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/emad-elsaid/bui-go/internal/orderedjson"
	"github.com/emad-elsaid/bui-go/kit/internal/themeregistry"
	"github.com/emad-elsaid/bui-go/kit/theme"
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
	default:
		return nil
	}

	for i := range d.custom { // the later one wins
		if strings.EqualFold(d.custom[i].name, key) {
			e.name = d.custom[i].name
			d.custom[i] = e

			return nil
		}
	}
	if len(d.custom) >= maxEntries {
		return fmt.Errorf("theme \"%s\" has too many keys", d.name)
	}
	e.name = key
	d.custom = append(d.custom, e)

	return nil
}

func addThemeEntry(d *themeDef, key string, v *orderedjson.Value, ignored *int) error {
	if v.Kind == orderedjson.Null {
		return nil
	}
	k := findThemeKey(key)
	var alias []string
	if k == nil {
		alias = theme.FindAlias(key)
	}
	if k == nil && alias == nil {
		*ignored++

		return addThemeCustom(d, key, v)
	}
	e := themeEntry{key: k, aliasTargets: alias, name: key}

	switch v.Kind {
	case orderedjson.String:
		c, ok := theme.ParseColor(v.Str)
		if !ok || (k != nil && k.kind != tkColor) {
			*ignored++

			return nil
		}
		e.isColor = true
		e.color = c
	case orderedjson.Number, orderedjson.Bool:
		if alias != nil || (k != nil && k.kind == tkColor) {
			*ignored++

			return nil
		}
		if v.Kind == orderedjson.Number {
			e.num = v.Num
		} else {
			e.num = themeBoolNum(v.B)
		}
	default:
		*ignored++

		return nil
	}
	if len(d.entries) >= maxEntries {
		return fmt.Errorf("theme \"%s\" has too many keys", d.name)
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
		d.fontSet = true
	}
	if size := v.Get("font.size"); size != nil && size.Kind == orderedjson.Number && size.Num > 0 {
		d.fontSize = float32(size.Num)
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

// ThemeLoadJSON registers themes from JSON without adding any on error.
func ThemeLoadJSON(data []byte) error {
	return defaultThemes.LoadJSON(data)
}

// LoadJSON registers themes in file order, leaving existing definitions intact on error.
func (r *ThemeRegistry) LoadJSON(data []byte) error {
	var ignored int
	parsed, err := parseThemes(data, &ignored)
	r.mu.Lock()
	r.ignored = ignored
	r.added = 0

	for _, d := range parsed {
		if !r.defs.Register(d) {
			continue
		}
		parsed[r.added] = d
		r.added++
	}
	registered := parsed[:r.added]
	r.mu.Unlock()

	if r.onRegister != nil {
		for _, d := range registered {
			r.onRegister(d)
		}
	}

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

	parsed := make([]*themeDef, 0, min(len(themes.Arr), themeregistry.Limit))
	for i := range themes.Arr {
		if len(parsed) >= themeregistry.Limit {
			return nil, fmt.Errorf("%w: too many themes", ErrBadTheme)
		}
		d, err := themeDefFromJSON(&themes.Arr[i], i, ignored)
		if err != nil {
			return nil, fmt.Errorf("theme file: %w", err)
		}
		d.theme = materializeTheme(d)
		parsed = append(parsed, d)
	}

	return parsed, nil
}

// ThemeLoadFile checks the file size before reading and bounds the read itself.
func ThemeLoadFile(path string) error {
	return defaultThemes.LoadFile(path)
}

// LoadFile reads a bounded JSON theme file into this registry.
func (r *ThemeRegistry) LoadFile(path string) error {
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
