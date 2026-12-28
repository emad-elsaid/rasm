// SPDX-License-Identifier: GPL-3.0-or-later

package pathfield

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func TestPathField_Browse(t *testing.T) {
	var changed []string

	picked := "/tmp/chosen"
	field := New("Path", "/tmp/start", Opt{
		Directory: true,
		OnBrowse:  func() string { return picked },
		OnChange:  func(path string) { changed = append(changed, path) },
	})
	require.Equal(t, "pathfield", field.Type())
	require.Equal(t, 2, field.ChildCount())

	text := rasm.As[*textfield.TextField](field.Child(0))
	browse := rasm.As[*button.Button](field.Child(1))

	require.Equal(t, "textfield", text.Type())
	require.Equal(t, "Path", text.Label)
	require.Equal(t, "button", browse.Type())
	require.Equal(t, icons.FileFolder(), browse.Icon)
	require.True(t, field.Directory())
	require.Equal(t, "/tmp/start", field.Value())

	root := column.New(column.Opt{}, field)
	coretest.Bind(root)
	rasm.Click(browse)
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
	require.False(t, New("", "", Opt{}).Directory())

	// An unbound field has no window factory.
	plain := New("", "/tmp/keep", Opt{Directory: true})
	plain.Browse()
	require.Equal(t, "/tmp/keep", plain.Value())
}

func TestPathField_Arrange(t *testing.T) {
	field := New("Path", "/tmp", Opt{})
	editor, browse := field.ChildBase(0), field.ChildBase(1)
	rd := rasm.NewRenderer()

	field.Corners = rasm.CnrTL | rasm.CnrTR
	rasm.Arrange(field, 0, 0, 400, 20, rd)

	require.InDelta(t, rasm.NaturalW(browse, rd), browse.LayoutRect.W(), 0.001)
	require.Equal(t, editor.W, browse.X)
	require.Equal(t, 400, browse.X+browse.W)
	require.Equal(t, rasm.CnrTL, editor.Corners)
	require.Equal(t, rasm.CnrTR, browse.Corners)

	browse.SetVisible(false)
	rasm.Arrange(field, 0, 0, 400, 20, rd)

	require.Equal(t, 400, editor.W)
	require.Equal(t, field.Corners, editor.Corners)
}

func TestPathField_Detached(t *testing.T) {
	field := New("Path", "/tmp", Opt{})
	editor, browse := field.ChildBase(0), field.ChildBase(1)
	rd := rasm.NewRenderer()
	width := rasm.NaturalW(field, rd)

	field.layout.Remove(editor)

	require.Less(t, rasm.NaturalW(field, rd), width)
	require.InDelta(t, rasm.NaturalW(browse, rd), rasm.NaturalW(field, rd), 0)
}

func TestPathField_Value(t *testing.T) {
	t.Run("undo normalized commit", func(t *testing.T) {
		var (
			changes []string
			field   *PathField
		)

		field = New("", "/start", Opt{OnChange: func(path string) {
			changes = append(changes, path)
			if path == "b" {
				field.SetValue("/b")
			}
		}})

		s := coretest.New(field, 320, 40)

		defer s.Close()

		s.Click(field.field.X+10, field.field.Y+field.field.H/2, 0)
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
			field := New("Path", "/old", Opt{Directory: directory})
			ctx := rasm.NewContext(column.New(column.Opt{}, field))

			defer ctx.Free()

			var got string

			ctx.NewWindow = func(name string, _ *rasm.Context, _, _ int) (rasm.HostWindow, error) {
				got = name

				return nil, rasm.ErrNoHost
			}

			field.Browse()
			require.Equal(t, title, got)
			require.Equal(t, "/old", field.Value())
		})
	}

	t.Run("PathFieldWithoutWindowFactory", func(t *testing.T) {
		field := New("Path", "/old", Opt{})
		ctx := rasm.NewContext(column.New(column.Opt{}, field))

		defer ctx.Free()

		field.Browse()
		require.Equal(t, "/old", field.Value())
	})
}
