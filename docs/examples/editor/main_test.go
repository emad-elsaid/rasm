// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/emad-elsaid/rasm"
	uiinput "github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/screen"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/stretchr/testify/require"
)

func TestNewEditor(t *testing.T) {
	for name, axis := range map[string]int{"vertical": screen.AxisV, "horizontal": screen.AxisH} {
		t.Run(name, func(t *testing.T) {
			e := newEditor()
			defer e.app.Close()

			first := e.active
			e.app.Key("α", "a", 0, 0)

			second := screen.SplitArea(first.area, axis, .5)
			require.NotNil(t, second)

			_, drawErr := e.app.Render(0, 0, true)
			require.NoError(t, drawErr)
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
			require.Equal(t, "α", textarea.Text(first.doc.input))

			e.show(first, d)
			e.app.Key("!", "exclam", 0, 0)
			require.Equal(t, "β!", textarea.Text(d.input))

			e.app.Key("", "z", 0, uiinput.Ctrl)
			e.app.Key("", "z", 0, uiinput.Ctrl)
			require.Empty(t, textarea.Text(d.input))
			e.app.Key("", "z", 0, uiinput.Ctrl|uiinput.Shift)
			require.Equal(t, "β", textarea.Text(d.input))
		})
	}
}

type closedDialog struct{ rasm.HostWindow }

func (closedDialog) Show() {}

func (closedDialog) IsOpen() bool {
	return false
}

func (closedDialog) Free() {}

func TestMain(t *testing.T) {
	e := newEditor()
	defer e.app.Close()

	path := filepath.Join(t.TempDir(), "hello.go")
	require.NoError(t, os.WriteFile(path, []byte("package main\r\n"), 0o600))
	t.Setenv("RASM_BOOKMARKS", filepath.Join(t.TempDir(), "bookmarks"))

	e.app.Ctx.NewWindow = func(_ string, ctx *rasm.Context, _, _ int) (rasm.HostWindow, error) {
		fb := rasm.As[*filebrowser.Filebrowser](ctx.Root)
		target := path

		if fb.Mode() == filebrowser.FBModeSave {
			target += ".txt"
		}

		fb.SetFile(target)
		fb.Execute()

		return closedDialog{}, nil
	}

	_, drawErr := e.app.Render(0, 0, true)
	require.NoError(t, drawErr)
	e.app.Key("", "o", 0, uiinput.Ctrl)

	d := e.active.doc
	require.Equal(t, "package main\n", textarea.Text(d.input))

	e.app.Key("x\r\n", "x", 0, 0)
	require.True(t, d.dirty())
	e.app.Key("", "s", 0, uiinput.Ctrl)
	require.False(t, d.dirty())

	data, err := os.ReadFile(filepath.Clean(path))
	require.NoError(t, err)
	require.Equal(t, "x\r\npackage main\r\n", string(data))

	e.app.Key("", "s", 0, uiinput.Ctrl|uiinput.Shift)
	require.FileExists(t, path+".txt")
	e.app.Key("y", "y", 0, 0)
	e.write(d, filepath.Dir(path))
	require.True(t, d.dirty())
	require.Equal(t, path+".txt", d.path)
	require.True(t, e.notice.Visible())
}
