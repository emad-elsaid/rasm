// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/screen"
	"github.com/stretchr/testify/require"
)

func TestNewEditor(t *testing.T) {
	for name, axis := range map[string]int{"vertical": screen.AxisV, "horizontal": screen.AxisH} {
		t.Run(name, func(t *testing.T) {
			e := newEditor()
			defer e.app.Close()

			first := e.active
			e.app.Ctx.Key("α", "a", 0)

			second := screen.SplitArea(first.area, axis, .5)
			require.NotNil(t, second)

			_, drawErr := e.app.Render(0, 0, true)
			require.NoError(t, drawErr)
			require.Len(t, e.panes, 2)

			d := e.active.doc
			require.Greater(t, d.input.H, 250)
			require.Greater(t, d.input.W, 450)
			e.app.Ctx.Key("β", "b", 0)

			x, y := first.doc.input.X+30, first.doc.input.Y+25
			e.app.Ctx.Press(x, y, 0)
			e.app.Ctx.Release(x, y, 0)
			require.Same(t, first, e.active)
			require.True(t, screen.CloseArea(second))
			require.Len(t, e.panes, 1)
			require.Equal(t, "α", first.doc.input.TextValue())

			e.show(first, d)
			e.app.Ctx.Key("!", "exclam", 0)
			require.Equal(t, "β!", d.input.TextValue())

			e.app.Ctx.Key("", "z", input.Ctrl)
			e.app.Ctx.Key("", "z", input.Ctrl)
			require.Empty(t, d.input.TextValue())
			e.app.Ctx.Key("", "z", input.Ctrl|input.Shift)
			require.Equal(t, "β", d.input.TextValue())
		})
	}
}

func TestMain(t *testing.T) {
	e := newEditor()
	defer e.app.App().Close()

	t.Setenv("RASM_BOOKMARKS", filepath.Join(t.TempDir(), "bookmarks"))

	path := filepath.Join(t.TempDir(), "hello.go")
	require.NoError(t, os.WriteFile(path, []byte("package main\r\n"), 0o600))

	_, err := e.app.Render(0, 0, true)
	require.NoError(t, err)
	e.app.Ctx.Key("", "o", input.Ctrl)

	browser := rasm.As[*filebrowser.Filebrowser](e.app.Ctx.Layers.Modal())
	require.NotNil(t, browser)

	original := e.active.doc
	e.app.Ctx.Key("", "n", input.Ctrl)
	require.Same(t, original, e.active.doc)
	browser.SetFile(path)

	_, err = e.app.Render(0, 0, true)
	require.NoError(t, err)
	e.app.Ctx.Key("", "Return", 0)
	require.Nil(t, e.app.Ctx.Layers.Modal())

	d := e.active.doc
	require.Equal(t, "package main\n", d.input.TextValue())
	e.app.Ctx.Key("x\r\n", "x", 0)
	require.True(t, d.dirty())
	e.app.Ctx.Key("", "s", input.Ctrl)
	require.False(t, d.dirty())

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "x\r\npackage main\r\n", string(data))
}

func TestEditor_Save(t *testing.T) {
	t.Setenv("RASM_BOOKMARKS", filepath.Join(t.TempDir(), "bookmarks"))

	t.Run("save as", func(t *testing.T) {
		e := newEditor()
		defer e.app.App().Close()

		d := e.active.doc
		path := filepath.Join(t.TempDir(), "saved.txt")
		e.write(d, filepath.Join(filepath.Dir(path), "original.txt"))

		_, err := e.app.Render(0, 0, true)
		require.NoError(t, err)
		e.app.Ctx.Key("x", "x", 0)
		e.app.Ctx.Key("", "s", input.Ctrl|input.Shift)

		browser := rasm.As[*filebrowser.Filebrowser](e.app.Ctx.Layers.Modal())
		require.NotNil(t, browser)
		browser.SetFile(path)

		_, err = e.app.Render(0, 0, true)
		require.NoError(t, err)
		e.app.Ctx.Key("", "Return", 0)
		require.Nil(t, e.app.Ctx.Layers.Modal())
		require.FileExists(t, path)
		e.app.Ctx.Key("y", "y", 0)
		e.write(d, filepath.Dir(path))
		require.True(t, d.dirty())
		require.Equal(t, path, d.path)

		require.True(t, e.notice.Visible())
	})

	for _, name := range []string{"untitled", "existing"} {
		t.Run(name, func(t *testing.T) {
			e := newEditor()
			defer e.app.App().Close()

			d := e.active.doc
			path := filepath.Join(t.TempDir(), "saved.txt")

			if name == "existing" {
				e.write(d, path)
			}

			_, err := e.app.Render(0, 0, true)
			require.NoError(t, err)
			e.app.Ctx.Key("a", "a", 0)

			save := e.active.title.Parent().Child(3).BaseWidget()
			x, y := save.X+save.W/2, save.Y+save.H/2
			e.app.Ctx.Press(x, y, 0)
			e.app.Ctx.Release(x, y, 0)

			if name == "untitled" {
				browser := rasm.As[*filebrowser.Filebrowser](e.app.Ctx.Layers.Modal())
				require.NotNil(t, browser)
				browser.SetFile(path)

				_, err = e.app.Render(0, 0, true)
				require.NoError(t, err)
				e.app.Ctx.Key("", "Return", 0)
				require.Nil(t, e.app.Ctx.Layers.Modal())
			}

			require.Equal(t, path, d.path)
			require.False(t, d.dirty())
			e.app.Ctx.Key("x", "x", 0)
			require.Equal(t, "ax", d.input.TextValue())
		})
	}
}

func TestEditor_Pick(t *testing.T) {
	t.Setenv("RASM_BOOKMARKS", filepath.Join(t.TempDir(), "bookmarks"))

	t.Run("cancel open from toolbar", func(t *testing.T) {
		e := newEditor()
		defer e.app.App().Close()

		d := e.active.doc
		_, err := e.app.Render(0, 0, true)
		require.NoError(t, err)
		e.app.Ctx.Key("a", "a", 0)
		require.Equal(t, "a", d.input.TextValue())

		open := e.active.title.Parent().Child(2).BaseWidget()
		x, y := open.X+open.W/2, open.Y+open.H/2
		e.app.Ctx.Press(x, y, 0)
		e.app.Ctx.Release(x, y, 0)
		require.NotNil(t, rasm.As[*filebrowser.Filebrowser](e.app.Ctx.Layers.Modal()))

		_, err = e.app.Render(0, 0, true)
		require.NoError(t, err)
		e.app.Ctx.Key("", "Escape", 0)
		require.Nil(t, e.app.Ctx.Layers.Modal())
		e.app.Ctx.Key("b", "b", 0)
		require.Equal(t, "ab", d.input.TextValue())
	})

	t.Run("teardown", func(t *testing.T) {
		e := newEditor()
		owner := e.app.App()

		defer owner.Close()

		e.pick(e.active, filebrowser.FBModeOpen)
		require.NotNil(t, e.app.Ctx.Layers.Modal())

		_, err := e.app.Render(0, 0, true)
		require.NoError(t, err)
		e.app.Close()
		require.Nil(t, e.app.Ctx)
	})

	for _, scenario := range []string{"replaced pane", "closed pane", "detached save", "outdated destination"} {
		t.Run(scenario, func(t *testing.T) {
			e := newEditor()
			defer e.app.App().Close()

			p, d := e.active, e.active.doc
			path := filepath.Join(t.TempDir(), "choice.txt")
			mode := filebrowser.FBModeOpen

			if scenario == "detached save" || scenario == "outdated destination" {
				mode = filebrowser.FBModeSave

				e.app.Ctx.Key("changed", "c", 0)
			} else {
				require.NoError(t, os.WriteFile(path, []byte("contents"), 0o600))
			}

			if scenario == "closed pane" {
				require.NotNil(t, screen.SplitArea(p.area, screen.AxisV, .5))
			}

			e.pick(p, mode)

			browser := rasm.As[*filebrowser.Filebrowser](e.app.Ctx.Layers.Modal())
			require.NotNil(t, browser)

			_, err := e.app.Render(0, 0, true)
			require.NoError(t, err)

			switch scenario {
			case "replaced pane", "detached save":
				e.blank(p)
			case "closed pane":
				require.True(t, screen.CloseArea(p.area))
			case "outdated destination":
				e.write(d, filepath.Join(filepath.Dir(path), "current.txt"))
			}

			current := p.doc

			browser.SetFile(path)
			browser.Execute()

			switch scenario {
			case "replaced pane":
				require.Same(t, current, p.doc)
			case "closed pane":
				require.Nil(t, e.find(path))
			case "detached save":
				data, err := os.ReadFile(path)
				require.NoError(t, err)
				require.Equal(t, "changed", string(data))
				require.Same(t, current, p.doc)
				require.Equal(t, path, d.path)

				_, err = e.app.Render(0, 0, true)
				require.NoError(t, err)

				x, y := current.input.X+30, current.input.Y+25
				e.app.Ctx.Press(x, y, 0)
				e.app.Ctx.Release(x, y, 0)
				e.app.Ctx.Key("!", "exclam", 0)
				require.Equal(t, "!", current.input.TextValue())
			case "outdated destination":
				require.NoFileExists(t, path)
				require.Equal(t, filepath.Join(filepath.Dir(path), "current.txt"), d.path)
			}
		})
	}
}
