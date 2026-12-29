// SPDX-License-Identifier: GPL-3.0-or-later

package pathfield

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func TestPathField_Init(t *testing.T) {
	t.Run("Disabled editor rejects paste", func(t *testing.T) {
		w := rasm.Init(&PathField{Editor: textfield.TextField{Text: "/old"}})
		s := coretest.New(w, 320, 40)

		defer s.Close()

		s.Frame()
		w.SetEnabled(false)
		s.SetClipboard("/new")
		s.Motion(w.Editor.Box().X+2, w.Editor.Box().Y+2, 0)
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "/old", w.Value())
		require.False(t, s.Ctx.History.Undo())

		w.SetEnabled(true)
		s.Key("", "v", input.Ctrl)
		require.Equal(t, "/new", w.Value())
	})
}

func TestPathField_Browse(t *testing.T) {
	var changed []string

	picked := "/tmp/chosen"
	field := rasm.Init(&PathField{
		Editor:    textfield.TextField{Label: "Path", Text: "/tmp/start"},
		Directory: true,
	})
	require.Equal(t, "pathfield", field.Type())

	text, browse := &field.Editor, &field.browse

	require.Equal(t, "textfield", text.Type())
	require.Equal(t, "Path", text.Label)
	require.Equal(t, "button", browse.Type())
	require.Equal(t, icons.FileFolder(), browse.Icon)
	require.True(t, field.IsDirectory())
	require.Equal(t, "/tmp/start", field.Value())

	s := coretest.New(field, 320, 40)

	defer s.Close()

	field.OnBrowse = func() string { return picked }
	field.Editor.OnChange = func(path string) { changed = append(changed, path) }

	s.Click(browse.Box().X+browse.Box().W/2, browse.Box().Y+browse.Box().H/2, 0)
	require.Equal(t, []string{"/tmp/chosen"}, changed)
	require.Equal(t, "/tmp/chosen", field.Value())

	// a cancelled host picker changes nothing
	picked = ""

	rasm.Click(browse)
	require.Equal(t, []string{"/tmp/chosen"}, changed)

	// typing reports through the text field's change
	text.SetValueString("/tmp/typed")
	require.Equal(t, []string{"/tmp/chosen", "/tmp/typed"}, changed)

	// the setters: notifying and silent
	field.SetValue("/tmp/set")
	require.Equal(t, "/tmp/set", changed[len(changed)-1])
	field.SetValueSilent("/tmp/silent")
	require.Equal(t, "/tmp/set", changed[len(changed)-1])
	require.Equal(t, "/tmp/silent", field.Value())
	require.False(t, rasm.Init(&PathField{}).IsDirectory())

	// An unbound field has no window factory.
	plain := rasm.Init(&PathField{Editor: textfield.TextField{Text: "/tmp/keep"}, Directory: true})
	plain.Browse()
	require.Equal(t, "/tmp/keep", plain.Value())
}

func TestPathField_SetValueSilent(t *testing.T) {
	field := rasm.Init(&PathField{Editor: textfield.TextField{Text: "/old"}})
	s := coretest.New(field, 320, 40)

	defer s.Close()

	var paths []string

	field.Editor.OnChange = func(path string) { paths = append(paths, path) }

	s.Click(100, 10, 0)
	s.Key("x", "x", 0)
	require.Contains(t, field.Editor.Edit.Text, "x")

	field.SetValueSilent("/synced")
	require.Equal(t, "/synced", field.Editor.Edit.Text)
	s.Key("", "Return", 0)
	require.Empty(t, paths)
	require.False(t, s.Ctx.History.Undo())
}

func TestPathField_Layout(t *testing.T) {
	field := rasm.Init(&PathField{Editor: textfield.TextField{Label: "Path", Text: "/tmp"}})
	editor, browse := &field.Editor, &field.browse
	rd := rasm.NewRenderer()

	field.Corners = rasm.CnrTL | rasm.CnrTR
	rasm.Layout(field, rd, rasm.Tight(400, 20)).At(rd, 0, 0)

	require.InDelta(t, rasm.Layout(browse, rd, rasm.Loose(0)).PreferredWidth, browse.Box().LayoutRect.W(), 0.001)
	require.Equal(t, editor.Box().W, browse.Box().X)
	require.Equal(t, 400, browse.Box().X+browse.Box().W)
	require.Equal(t, rasm.CnrTL, editor.Box().Corners)
	require.Equal(t, rasm.CnrTR, browse.Box().Corners)

	browse.SetVisible(false)
	rasm.Layout(field, rd, rasm.Tight(400, 20)).At(rd, 0, 0)

	require.Equal(t, 400, editor.Box().W)
	require.Equal(t, field.Box().Corners, editor.Box().Corners)
}

func TestPathField_Child(t *testing.T) {
	field := rasm.Init(&PathField{Editor: textfield.TextField{Label: "Path", Text: "/tmp"}})
	rd := rasm.NewRenderer()
	width := rasm.Layout(field, rd, rasm.Loose(0)).PreferredWidth

	field.Editor.SetVisible(false)
	field.Init()

	require.Less(t, rasm.Layout(field, rd, rasm.Loose(0)).PreferredWidth, width)
	require.InDelta(
		t,
		rasm.Layout(&field.browse, rd, rasm.Loose(0)).PreferredWidth,
		rasm.Layout(field, rd, rasm.Loose(0)).PreferredWidth,
		0,
	)
	require.Equal(t, 2, field.ChildCount())
	require.Nil(t, field.Child(-1))
	require.Same(t, &field.Editor, field.Child(0))
	require.Same(t, &field.browse, field.Child(1))
	require.Nil(t, field.Child(2))
	require.Same(t, field, field.Editor.ParentWidget())
	require.Same(t, field, field.browse.ParentWidget())
}

func TestPathField_Value(t *testing.T) {
	t.Run("undo live normalization", func(t *testing.T) {
		field := rasm.Init(&PathField{Editor: textfield.TextField{Live: true}})
		s := coretest.New(field, 320, 40)

		defer s.Close()

		field.Editor.OnChange = func(path string) {
			if path == "ab" {
				field.SetValue("AB")
			}
		}

		s.Click(field.Editor.Box().X+5, field.Editor.Box().Y+5, 0)
		s.Key("a", "a", 0)
		s.Key("b", "b", 0)
		require.Equal(t, "AB", field.Editor.Edit.Text)
		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, "a", field.Value())
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, "AB", field.Editor.Edit.Text)
	})

	t.Run("undo normalized commit", func(t *testing.T) {
		var (
			changes []string
			field   *PathField
		)

		field = rasm.Init(&PathField{Editor: textfield.TextField{Text: "/start", OnChange: func(path string) {
			changes = append(changes, path)
			if path == "b" {
				field.SetValue("/b")
			}
		}}})

		s := coretest.New(field, 320, 40)

		defer s.Close()

		s.Click(field.Editor.Box().X+10, field.Editor.Box().Y+field.Editor.Box().H/2, 0)
		s.Key("", "a", input.Ctrl)
		s.Key("b", "b", 0)
		s.Key("", "Return", 0)
		require.Equal(t, "/b", field.Value())

		require.Equal(t, []string{"b", "/b"}, changes)

		require.True(t, s.Ctx.History.Undo())
		require.Equal(t, []string{"b", "/b", "/start"}, changes)
		require.True(t, s.Ctx.History.Redo())
		require.Equal(t, []string{"b", "/b", "/start", "/b"}, changes)
	})

	for title, directory := range map[string]bool{"Open": false, "Select Folder": true} {
		t.Run(title, func(t *testing.T) {
			field := rasm.Init(&PathField{Editor: textfield.TextField{Text: "/old"}})
			ctx := rasm.NewContext(rasm.Init(&column.Column{Content: []rasm.Widget{field}}))

			defer ctx.Free()

			var got string

			ctx.NewWindow = func(name string, _ *rasm.Context, _, _ int) (rasm.HostWindow, error) {
				got = name

				return nil, rasm.ErrNoHost
			}

			field.Directory = directory
			field.Browse()
			require.Equal(t, title, got)
			require.Equal(t, "/old", field.Value())
		})
	}

	t.Run("PathFieldWithoutWindowFactory", func(t *testing.T) {
		field := rasm.Init(&PathField{Editor: textfield.TextField{Text: "/old"}})
		ctx := rasm.NewContext(rasm.Init(&column.Column{Content: []rasm.Widget{field}}))

		defer ctx.Free()

		field.Browse()
		require.Equal(t, "/old", field.Value())
	})
}
