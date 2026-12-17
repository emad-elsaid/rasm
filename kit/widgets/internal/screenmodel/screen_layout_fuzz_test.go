// Fuzz the screen-layout JSON reader: arbitrary bytes must not panic.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodel

import (
	"testing"

	"github.com/emad-elsaid/bui-go/internal/orderedjson"
)

func FuzzParseThemeJSON(f *testing.F) {
	for _, s := range []string{
		`{}`, `[]`, `null`, `{"a":1}`, `{"verts":[0,0,1,0,0,1,1,1],"areas":[0,1,2],"bui_screen":1}`,
		`{"verts":[]}`, `{"verts":"x"}`, `{"areas":[[]]}`, `{"bui_screen":1,"areas":[0,0,0,0,0]}`,
		`{"a":`, `{"a":1,}`, `{"a":[1,2,3]}`, `"\u00e9"`, `{"k":1e999}`,
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		root, err := orderedjson.Parse([]byte(s))
		if err != nil {
			return
		}
		// a parsed value must be walkable without panicking
		_ = layoutValid(root.Get("verts"), root.Get("areas"))
		_ = root.Get("bui_screen")
		_ = jsonLen(root)
	})
}
