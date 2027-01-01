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

type dialogHost struct {
	rasm.HostWindow

	open bool
	run  func()
}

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

func (h *dialogHost) Show() {
	h.open = true
}

func (h *dialogHost) IsOpen() bool {
	return h.open
}

func (h *dialogHost) Running() bool {
	return false
}

func (h *dialogHost) Free() {
	h.open = false
}

func (h *dialogHost) Quit() {}

func (h *dialogHost) Run() error {
	if h.run != nil {
		h.run()
	}

	return nil
}

func TestMain(t *testing.T) {
	e := newEditor()
	defer e.app.App().Close()

	t.Setenv("RASM_BOOKMARKS", filepath.Join(t.TempDir(), "bookmarks"))

	path := filepath.Join(t.TempDir(), "hello.go")
	require.NoError(t, os.WriteFile(path, []byte("package main\r\n"), 0o600))

	target := path

	onDialog(e, func(browser *filebrowser.Filebrowser) {
		browser.SetFile(target)
		browser.Execute()
	})

	_, err := e.app.Render(0, 0, true)
	require.NoError(t, err)
	e.app.Ctx.Key("", "o", input.Ctrl)
	require.NoError(t, e.app.App().Run())

	d := e.active.doc
	require.Equal(t, "package main\n", d.input.TextValue())
	e.app.Ctx.Key("x\r\n", "x", 0)
	require.True(t, d.dirty())
	e.app.Ctx.Key("", "s", input.Ctrl)
	require.False(t, d.dirty())

	data, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "x\r\npackage main\r\n", string(data))

	target = path + ".txt"

	e.app.Ctx.Key("", "s", input.Ctrl|input.Shift)
	require.NoError(t, e.app.App().Run())
	require.FileExists(t, target)
	e.app.Ctx.Key("y", "y", 0)
	e.write(d, filepath.Dir(path))
	require.True(t, d.dirty())
	require.Equal(t, target, d.path)
	require.True(t, e.notice.Visible())
}

func TestEditor_Save(t *testing.T) {
	t.Setenv("RASM_BOOKMARKS", filepath.Join(t.TempDir(), "bookmarks"))

	for _, name := range []string{"untitled", "existing"} {
		t.Run(name, func(t *testing.T) {
			e := newEditor()
			defer e.app.App().Close()

			d := e.active.doc
			path := filepath.Join(t.TempDir(), "saved.txt")

			if name == "existing" {
				e.write(d, path)
			}

			onDialog(e, func(browser *filebrowser.Filebrowser) {
				browser.SetFile(path)
				browser.Execute()
			})

			_, err := e.app.Render(0, 0, true)
			require.NoError(t, err)
			e.app.Ctx.Key("a", "a", 0)

			save := e.active.title.Parent().Child(3).BaseWidget()
			x, y := save.X+save.W/2, save.Y+save.H/2
			e.app.Ctx.Press(x, y, 0)
			e.app.Ctx.Release(x, y, 0)
			require.NoError(t, e.app.App().Run())
			require.Equal(t, path, d.path)
			require.False(t, d.dirty())
			e.app.Ctx.Key("x", "x", 0)
			require.Equal(t, "ax", d.input.TextValue())
		})
	}
}

func TestEditor_Pick(t *testing.T) {
	t.Setenv("RASM_BOOKMARKS", filepath.Join(t.TempDir(), "bookmarks"))

	t.Run("parent closed during dispatch", func(t *testing.T) {
		e := newEditor()
		defer e.app.App().Close()

		path := filepath.Join(t.TempDir(), "choice.txt")
		require.NoError(t, os.WriteFile(path, []byte("contents"), 0o600))

		onDialog(e, func(browser *filebrowser.Filebrowser) {
			browser.SetFile(path)
			browser.Execute()
			e.app.Close()
		})

		require.NotNil(t, e.pick(e.active, filebrowser.FBModeOpen))
		require.NoError(t, e.app.App().Run())
		require.Nil(t, e.find(path))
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

			win := e.pick(p, mode)
			require.NotNil(t, win)

			browser := rasm.As[*filebrowser.Filebrowser](win.Ctx.Root())
			require.NotNil(t, browser)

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
				e.app.Ctx.Key("!", "exclam", 0)
				require.Equal(t, "!", current.input.TextValue())
			case "outdated destination":
				require.NoFileExists(t, path)
				require.Equal(t, filepath.Join(filepath.Dir(path), "current.txt"), d.path)
			}
		})
	}
}

func onDialog(e *editor, choose func(*filebrowser.Filebrowser)) {
	host := &dialogHost{}

	e.app.App().WindowFactory = func(_ string, ctx *rasm.Context, _, _ int) (rasm.HostWindow, error) {
		if fb := rasm.As[*filebrowser.Filebrowser](ctx.Root()); fb != nil {
			host.run = func() {
				host.run = nil

				choose(fb)
			}

			return &dialogHost{}, nil
		}

		return host, nil
	}
}
