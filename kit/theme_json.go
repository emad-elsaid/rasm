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

func addThemeEntry(d *themeDef, key string, v *orderedjson.Value) error {
	if v.Kind == orderedjson.Null {
		return nil
	}
	k := findThemeKey(key)
	var alias []string
	if k == nil {
		alias = theme.FindAlias(key)
	}
	if k == nil && alias == nil {
		themeIgnoredBump()

		return addThemeCustom(d, key, v)
	}
	e := themeEntry{key: k, aliasTargets: alias, name: key}

	switch v.Kind {
	case orderedjson.String:
		c, ok := theme.ParseColor(v.Str)
		if !ok || (k != nil && k.kind != tkColor) {
			themeIgnoredBump()

			return nil
		}
		e.isColor = true
		e.color = c
	case orderedjson.Number, orderedjson.Bool:
		if alias != nil || (k != nil && k.kind == tkColor) {
			themeIgnoredBump()

			return nil
		}
		if v.Kind == orderedjson.Number {
			e.num = v.Num
		} else {
			e.num = themeBoolNum(v.B)
		}
	default:
		themeIgnoredBump()

		return nil
	}
	if len(d.entries) >= maxEntries {
		return fmt.Errorf("theme \"%s\" has too many keys", d.name)
	}
	d.entries = append(d.entries, e)

	return nil
}

func themeDefFromJSON(v *orderedjson.Value, index int) (*themeDef, error) {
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
			if err := addThemeEntry(d, m.Key, &m.Val); err != nil {
				return nil, err
			}
		}
	}

	return d, nil
}

// ThemeLoadJSON is BK_theme_load_json; nothing is added on error.
func ThemeLoadJSON(data []byte) error {
	themeMu.Lock()
	themeIgnored, themeAdded = 0, 0
	themeMu.Unlock()
	if data == nil {
		return fmt.Errorf("%w: no theme text", ErrBadTheme)
	}
	if len(data) > maxJSON {
		return fmt.Errorf("%w: input larger than %d bytes", ErrBadTheme, maxJSON)
	}
	text := data
	if len(text) >= 3 && text[0] == 0xEF && text[1] == 0xBB && text[2] == 0xBF {
		text = text[3:]
	}
	root, err := orderedjson.Parse(text)
	if err != nil {
		return fmt.Errorf("theme file: %w", err)
	}
	if root.Kind != orderedjson.Object {
		return fmt.Errorf("%w: expected an object with a \"themes\" array", ErrBadTheme)
	}
	themes := root.Get("themes")
	if themes == nil || themes.Kind != orderedjson.Array {
		return fmt.Errorf("%w: expected an object with a \"themes\" array", ErrBadTheme)
	}

	parsed := make([]*themeDef, 0, len(themes.Arr))
	for i := range themes.Arr {
		if len(parsed) >= maxThemes {
			return fmt.Errorf("%w: too many themes", ErrBadTheme)
		}
		d, err := themeDefFromJSON(&themes.Arr[i], i)
		if err != nil {
			return fmt.Errorf("theme file: %w", err)
		}
		parsed = append(parsed, d)
	}

	for _, d := range parsed {
		registerThemeDef(d)
	}

	return nil
}

func registerThemeDef(d *themeDef) {
	themeMu.Lock()
	slot := -1

	for j := range registeredThemes {
		if strings.EqualFold(registeredThemes[j].name, d.name) {
			slot = j
			break
		}
	}
	if slot < 0 && len(registeredThemes) < maxThemes {
		registeredThemes = append(registeredThemes, d)
		slot = len(registeredThemes) - 1
	}
	if slot < 0 {
		themeMu.Unlock()

		return
	}
	registeredThemes[slot] = d
	d.theme = materializeTheme(d)
	themeAdded++
	reapply := activeDef != nil && strings.EqualFold(activeDef.name, d.name)
	themeMu.Unlock()
	if reapply {
		applyThemeDef(d)
	}
}

// ThemeLoadFile is BK_theme_load_file. The size is checked before the
// read, and the read itself is bounded, so a huge file is never loaded.
func ThemeLoadFile(path string) error {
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

	return ThemeLoadJSON(data)
}
