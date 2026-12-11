// Ordered theme JSON parsing and loading.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"
)

// -- ordered JSON preserves the C's apply-order of names and keys --

type jsonKind uint8

const (
	jsonNull jsonKind = iota
	jsonBool
	jsonNumber
	jsonString
	jsonArray
	jsonObject
)

type jsonMember struct {
	key string
	val jsonValue
}

type jsonValue struct {
	kind jsonKind
	str  string
	num  float64
	b    bool
	arr  []jsonValue
	obj  []jsonMember
}

func (v *jsonValue) get(key string) *jsonValue {
	if v == nil || v.kind != jsonObject {
		return nil
	}
	for i := range v.obj {
		if v.obj[i].key == key {
			return &v.obj[i].val
		}
	}
	return nil
}

func ParseThemeJSON(data []byte) (*jsonValue, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	v, err := parseJSONValue(dec, 0)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		if err == nil {
			err = errors.New("unexpected text after the value")
		}
		return nil, err
	}
	return v, nil
}

func parseJSONValue(dec *json.Decoder, depth int) (*jsonValue, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			if depth >= 32 {
				return nil, errors.New("nested too deeply")
			}
			v := &jsonValue{kind: jsonObject}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				key, _ := kt.(string)
				val, err := parseJSONValue(dec, depth+1)
				if err != nil {
					return nil, err
				}
				v.obj = append(v.obj, jsonMember{key: key, val: *val})
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return v, nil
		case '[':
			if depth >= 32 {
				return nil, errors.New("nested too deeply")
			}
			v := &jsonValue{kind: jsonArray}
			for dec.More() {
				val, err := parseJSONValue(dec, depth+1)
				if err != nil {
					return nil, err
				}
				v.arr = append(v.arr, *val)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return v, nil
		}
		return nil, errors.New("unexpected delimiter")
	case string:
		return &jsonValue{kind: jsonString, str: t}, nil
	case json.Number:
		f, err := strconv.ParseFloat(string(t), 64)
		if err != nil {
			f = math.Inf(1) // a number can overflow to infinity, as in the C
		}
		return &jsonValue{kind: jsonNumber, num: f}, nil
	case bool:
		return &jsonValue{kind: jsonBool, b: t}, nil
	case nil:
		return &jsonValue{kind: jsonNull}, nil
	}
	return nil, errors.New("unexpected JSON value")
}

// -- theme definitions from JSON --------------------------------------

func addThemeCustom(d *themeDef, key string, v *jsonValue) error {
	var e themeEntry
	switch v.kind {
	case jsonString:
		c, ok := parseThemeColor(v.str)
		if !ok {
			return nil
		}
		e.isColor = true
		e.color = c
	case jsonNumber:
		e.num = v.num
	case jsonBool:
		e.num = themeBoolNum(v.b)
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

func addThemeEntry(d *themeDef, key string, v *jsonValue) error {
	if v.kind == jsonNull {
		return nil
	}
	k := findThemeKey(key)
	var alias []string
	if k == nil {
		alias = findThemeAlias(key)
	}
	if k == nil && alias == nil {
		themeIgnored++
		return addThemeCustom(d, key, v)
	}
	e := themeEntry{key: k, aliasTargets: alias, name: key}
	switch v.kind {
	case jsonString:
		c, ok := parseThemeColor(v.str)
		if !ok || (k != nil && k.kind != tkColor) {
			themeIgnored++
			return nil
		}
		e.isColor = true
		e.color = c
	case jsonNumber, jsonBool:
		if alias != nil || (k != nil && k.kind == tkColor) {
			themeIgnored++
			return nil
		}
		if v.kind == jsonNumber {
			e.num = v.num
		} else {
			e.num = themeBoolNum(v.b)
		}
	default:
		themeIgnored++
		return nil
	}
	if len(d.entries) >= maxEntries {
		return fmt.Errorf("theme \"%s\" has too many keys", d.name)
	}
	d.entries = append(d.entries, e)
	return nil
}

func themeDefFromJSON(v *jsonValue, index int) (*themeDef, error) {
	var name string
	if v.kind == jsonObject {
		if n := v.get("name"); n != nil && n.kind == jsonString {
			name = n.str
		}
	}
	if name == "" {
		return nil, fmt.Errorf("themes[%d]: a theme needs a \"name\"", index)
	}
	d := &themeDef{name: name, shadow: -1, radius: -1}
	if mode := v.get("mode"); mode != nil && mode.kind == jsonString {
		if strings.EqualFold(mode.str, "light") {
			d.light = true
		} else if !strings.EqualFold(mode.str, "dark") {
			return nil, fmt.Errorf("theme \"%s\": mode must be \"light\" or \"dark\"", name)
		}
	}
	if fam := v.get("font.family"); fam != nil && fam.kind == jsonString {
		d.fontFamily = fam.str
		d.fontSet = true
	}
	if size := v.get("font.size"); size != nil && size.kind == jsonNumber && size.num > 0 {
		d.fontSize = float32(size.num)
	}
	if shadow := v.get("shadow"); shadow != nil && shadow.kind == jsonBool {
		d.shadow = int(themeBoolNum(shadow.b))
	}
	if radius := v.get("radius"); radius != nil && radius.kind == jsonNumber {
		d.radius = float32(ClampD(radius.num, 0, 1))
	}
	if colors := v.get("colors"); colors != nil && colors.kind == jsonObject {
		for i := range colors.obj {
			m := &colors.obj[i]
			if err := addThemeEntry(d, m.key, &m.val); err != nil {
				return nil, err
			}
		}
	}
	return d, nil
}

// ThemeLoadJSON is BK_theme_load_json; nothing is added on error.
func ThemeLoadJSON(data []byte) error {
	themeIgnored = 0
	themeAdded = 0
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
	root, err := ParseThemeJSON(text)
	if err != nil {
		return fmt.Errorf("theme file: %w", err)
	}
	if root.kind != jsonObject {
		return fmt.Errorf("%w: expected an object with a \"themes\" array", ErrBadTheme)
	}
	themes := root.get("themes")
	if themes == nil || themes.kind != jsonArray {
		return fmt.Errorf("%w: expected an object with a \"themes\" array", ErrBadTheme)
	}
	parsed := make([]*themeDef, 0, len(themes.arr))
	for i := range themes.arr {
		if len(parsed) >= maxThemes {
			return fmt.Errorf("%w: too many themes", ErrBadTheme)
		}
		d, err := themeDefFromJSON(&themes.arr[i], i)
		if err != nil {
			return fmt.Errorf("theme file: %w", err)
		}
		parsed = append(parsed, d)
	}
	for _, d := range parsed {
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
			continue
		}
		registeredThemes[slot] = d
		d.theme = materializeTheme(d)
		themeAdded++
		if activeDef != nil && strings.EqualFold(activeDef.name, d.name) {
			applyThemeDef(d)
		}
	}
	return nil
}

// ThemeLoadFile is BK_theme_load_file.
func ThemeLoadFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("theme file %q: %w", path, err)
	}
	if len(data) > maxJSON {
		return fmt.Errorf("%w: %q is too large", ErrBadTheme, path)
	}
	return ThemeLoadJSON(data)
}
