// SPDX-License-Identifier: GPL-3.0-or-later

package filedialog

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/app"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/filebrowser"
	"github.com/emad-elsaid/rasm/widgets/pathfield"
	"github.com/stretchr/testify/require"
)

func TestPicker_Open(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("RASM_BOOKMARKS", filepath.Join(dir, "bookmarks"))

	parent := app.New().NewWindow("parent", &column.Column{})
	defer parent.App().Close()

	picker := New(parent)
	save := &filebrowser.Filebrowser{InitialMode: filebrowser.FBModeSave, Directory: dir, Filename: "new.txt"}

	var next *app.Window

	save.OnSubmit = func(paths []string) {
		require.Equal(t, []string{filepath.Join(dir, "new.txt")}, paths)

		next = picker.Open("second", &filebrowser.Filebrowser{Directory: dir})
	}

	win := picker.Open("", save)
	require.NotNil(t, win)
	require.Equal(t, "Save As", win.Title)

	width, height := save.DialogSize()
	require.Equal(t, [2]int{width, height}, win.Size)
	require.NotNil(t, win.RenderRaster(0, 0, true))
	require.Nil(t, picker.Open("busy", &filebrowser.Filebrowser{}))
	save.Execute()
	require.Nil(t, win.Ctx)
	require.NotNil(t, next)
	require.Equal(t, "second", next.Title)

	parent.Close()
	require.Nil(t, next.Ctx)
	require.Nil(t, picker.Open("", save))
}

func TestPicker_Browse(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "chosen.txt")
	require.NoError(t, os.WriteFile(path, nil, 0o600))
	t.Setenv("RASM_BOOKMARKS", filepath.Join(dir, "bookmarks"))

	for _, action := range []string{"file", "directory", "cancel", "detach", "focus", "edit", "replace"} {
		t.Run(action, func(t *testing.T) {
			field := &pathfield.PathField{Directory: action == "directory"}
			root := &column.Column{Content: []rasm.Widget{field}}
			parent := app.New().NewWindow("parent", root)

			defer parent.App().Close()

			picker := New(parent)

			field.OnBrowse = picker.Browse
			field.SetValueSilent("old")
			parent.RenderRaster(320, 80, true)

			button := field.Child(1).BaseWidget()
			x, y := button.X+button.W/2, button.Y+button.H/2
			parent.Ctx.Press(x, y, 0)
			parent.Ctx.Release(x, y, 0)
			require.NotNil(t, picker.active)

			browser := rasm.As[*filebrowser.Filebrowser](picker.active.Ctx.Root())
			browser.SetDir(dir)

			want := "old"

			switch action {
			case "file":
				want = path

				require.Equal(t, "Open", picker.active.Title)
			case "directory":
				want = dir

				require.Equal(t, "Select Folder", picker.active.Title)
			case "detach":
				root.Remove(field)
			case "focus":
				want = path

				field.Editor.Activate()
			case "edit":
				field.Editor.Activate()
				parent.Ctx.Key("x", "x", 0)
				require.NotNil(t, field.Editor.ActiveEdit())
				require.Equal(t, "x", field.Editor.Edit.Text)
			case "replace":
				want = "new"
				field.SetValueSilent(want)
			}

			if action == "cancel" {
				browser.CancelDialog()
			} else {
				browser.SetFile("chosen.txt")
				browser.Execute()
			}

			require.Nil(t, picker.active)
			require.Equal(t, want, field.Value())

			switch action {
			case "focus":
				require.Equal(t, path, field.Editor.Edit.Text)
			case "edit":
				require.Equal(t, "x", field.Editor.Edit.Text)
			}
		})
	}
}
