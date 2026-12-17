// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
	"github.com/emad-elsaid/bui-go/kit/widgets/textarea"
	"github.com/stretchr/testify/require"
)

func TestSplitEditJoin(t *testing.T) {
	for name, axis := range map[string]int{"vertical": screen.AxisV, "horizontal": screen.AxisH} {
		t.Run(name, func(t *testing.T) {
			e := newEditor()
			defer e.app.Close()
			first := e.active
			e.app.Key("α", "a", 0, 0)

			second := screen.SplitArea(first.area, axis, .5)
			require.NotNil(t, second)
			e.app.Render(0, 0, true)
			require.Len(t, e.panes, 2)
			d := e.active.doc
			require.Greater(t, d.input.H, 250)
			require.Greater(t, d.input.W, 450)
			e.app.Key("β", "b", 0, 0)

			x, y := first.doc.input.X+30, first.doc.input.Y+25
			e.app.Press(x, y, 0)
			e.app.Release(x, y, 0)
			require.Same(t, first, e.active)
			require.True(t, screen.CloseArea(second))
			require.Len(t, e.panes, 1)
			require.Equal(t, "α", textarea.TextareaText(first.doc.input))

			e.show(first, d)
			e.app.Key("!", "exclam", 0, 0)
			require.Equal(t, "β!", textarea.TextareaText(d.input))

			e.app.Key("", "z", 0, kit.Ctrl)
			e.app.Key("", "z", 0, kit.Ctrl)
			require.Empty(t, textarea.TextareaText(d.input))
			e.app.Key("", "z", 0, kit.Ctrl|kit.Shift)
			require.Equal(t, "β", textarea.TextareaText(d.input))
		})
	}
}

func TestHighlightUTF8(t *testing.T) {
	src := `var π = "hello // 世界" // note`
	_, spans := highlight(".go", src)

	var tokens []string
	for _, s := range spans {
		tokens = append(tokens, src[s.Start:s.End])
	}
	require.Equal(t, []string{"var", `"hello // 世界"`, "// note"}, tokens)
	require.NotEqual(t, spans[0].Fg, spans[1].Fg)
	require.NotEqual(t, spans[1].Fg, spans[2].Fg)
}

func TestFileShortcuts(t *testing.T) {
	e := newEditor()
	defer e.app.Close()
	path := filepath.Join(t.TempDir(), "hello.go")
	require.NoError(t, os.WriteFile(path, []byte("package main\r\n"), 0o640))
	e.app.Ctx.Picker = kit.FilePickerFunc(
		func(_ string, mode kit.FBMode, _, _ string, _ []string, _ bool) ([]string, int, error) {
			if mode == kit.FBModeSave {
				return []string{path + ".txt"}, 1, nil
			}

			return []string{path}, 1, nil
		},
	)

	e.app.Render(0, 0, true)
	e.app.Key("", "o", 0, kit.Ctrl)
	d := e.active.doc
	require.Equal(t, "package main\n", textarea.TextareaText(d.input))

	e.app.Key("x\r\n", "x", 0, 0)
	require.True(t, d.dirty())
	e.app.Key("", "s", 0, kit.Ctrl)
	require.False(t, d.dirty())
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "x\r\npackage main\r\n", string(data))

	e.app.Key("", "s", 0, kit.Ctrl|kit.Shift)
	require.FileExists(t, path+".txt")
	e.app.Key("y", "y", 0, 0)
	e.write(d, filepath.Dir(path))
	require.True(t, d.dirty())
	require.Equal(t, path+".txt", d.path)
	require.True(t, e.notice.Visible())
}
