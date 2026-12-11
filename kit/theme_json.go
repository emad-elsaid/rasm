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

type JSONKind uint8

const (
	JSONNull JSONKind = iota
	JSONBool
	JSONNumber
	JSONString
	JSONArray
	JSONObject
)

type jsonMember struct {
	key string
	val JSONValue
}

type JSONValue struct {
	Kind JSONKind
	Str  string
	Num  float64
	B    bool
	Arr  []JSONValue
	obj  []jsonMember
}

func (v *JSONValue) Get(key string) *JSONValue {
	if v == nil || v.Kind != JSONObject {
		return nil
	}
	for i := range v.obj {
		if v.obj[i].key == key {
			return &v.obj[i].val
		}
	}
	return nil
}

func ParseThemeJSON(data []byte) (*JSONValue, error) {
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

func parseJSONValue(dec *json.Decoder, depth int) (*JSONValue, error) {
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
			v := &JSONValue{Kind: JSONObject}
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
			v := &JSONValue{Kind: JSONArray}
			for dec.More() {
				val, err := parseJSONValue(dec, depth+1)
				if err != nil {
					return nil, err
				}
				v.Arr = append(v.Arr, *val)
			}
			if _, err := dec.Token(); err != nil {
				return nil, err
			}
			return v, nil
		}
		return nil, errors.New("unexpected delimiter")
	case string:
		return &JSONValue{Kind: JSONString, Str: t}, nil
	case json.Number:
		f, err := strconv.ParseFloat(string(t), 64)
		if err != nil {
			f = math.Inf(1) // a number can overflow to infinity, as in the C
		}
		return &JSONValue{Kind: JSONNumber, Num: f}, nil
	case bool:
		return &JSONValue{Kind: JSONBool, B: t}, nil
	case nil:
		return &JSONValue{Kind: JSONNull}, nil
	}
	return nil, errors.New("unexpected JSON value")
}

// -- theme definitions from JSON --------------------------------------

func addThemeCustom(d *themeDef, key string, v *JSONValue) error {
	var e themeEntry
	switch v.Kind {
	case JSONString:
		c, ok := parseThemeColor(v.Str)
		if !ok {
			return nil
		}
		e.isColor = true
		e.color = c
	case JSONNumber:
		e.num = v.Num
	case JSONBool:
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

func addThemeEntry(d *themeDef, key string, v *JSONValue) error {
	if v.Kind == JSONNull {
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
	switch v.Kind {
	case JSONString:
		c, ok := parseThemeColor(v.Str)
		if !ok || (k != nil && k.kind != tkColor) {
			themeIgnored++
			return nil
		}
		e.isColor = true
		e.color = c
	case JSONNumber, JSONBool:
		if alias != nil || (k != nil && k.kind == tkColor) {
			themeIgnored++
			return nil
		}
		if v.Kind == JSONNumber {
			e.num = v.Num
		} else {
			e.num = themeBoolNum(v.B)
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

func themeDefFromJSON(v *JSONValue, index int) (*themeDef, error) {
	var name string
	if v.Kind == JSONObject {
		if n := v.Get("name"); n != nil && n.Kind == JSONString {
			name = n.Str
		}
	}
	if name == "" {
		return nil, fmt.Errorf("themes[%d]: a theme needs a \"name\"", index)
	}
	d := &themeDef{name: name, shadow: -1, radius: -1}
	if mode := v.Get("mode"); mode != nil && mode.Kind == JSONString {
		if strings.EqualFold(mode.Str, "light") {
			d.light = true
		} else if !strings.EqualFold(mode.Str, "dark") {
			return nil, fmt.Errorf("theme \"%s\": mode must be \"light\" or \"dark\"", name)
		}
	}
	if fam := v.Get("font.family"); fam != nil && fam.Kind == JSONString {
		d.fontFamily = fam.Str
		d.fontSet = true
	}
	if size := v.Get("font.size"); size != nil && size.Kind == JSONNumber && size.Num > 0 {
		d.fontSize = float32(size.Num)
	}
	if shadow := v.Get("shadow"); shadow != nil && shadow.Kind == JSONBool {
		d.shadow = int(themeBoolNum(shadow.B))
	}
	if radius := v.Get("radius"); radius != nil && radius.Kind == JSONNumber {
		d.radius = float32(ClampD(radius.Num, 0, 1))
	}
	if colors := v.Get("colors"); colors != nil && colors.Kind == JSONObject {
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
	if root.Kind != JSONObject {
		return fmt.Errorf("%w: expected an object with a \"themes\" array", ErrBadTheme)
	}
	themes := root.Get("themes")
	if themes == nil || themes.Kind != JSONArray {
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
