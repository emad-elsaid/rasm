// SPDX-License-Identifier: GPL-3.0-or-later

package pathfield

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func TestBrowse(t *testing.T) {
	var changed []string

	picked := "/tmp/chosen"
	field := rasm.Init(&PathField{
		Label:     "Path",
		Initial:   "/tmp/start",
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
	require.True(t, Directory(field))
	require.Equal(t, "/tmp/start", Value(field))

	root := rasm.Init(&column.Column{Content: []rasm.Widget{field}})
	coretest.Bind(root)
	rasm.Click(browse)
	require.Equal(t, []string{"/tmp/chosen"}, changed)
	require.Equal(t, "/tmp/chosen", Value(field))

	// a cancelled host picker changes nothing
	picked = ""

	rasm.Click(browse)
	require.Equal(t, []string{"/tmp/chosen"}, changed)

	// typing reports through the text field's change
	text.SetValueString("/tmp/typed")
	require.Equal(t, []string{"/tmp/chosen", "/tmp/typed"}, changed)

	// the setters: notifying and silent
	SetPathFieldValue(field, "/tmp/set")
	require.Equal(t, "/tmp/set", changed[len(changed)-1])
	SetPathFieldValueSilent(field, "/tmp/silent")
	require.Equal(t, "/tmp/set", changed[len(changed)-1])
	require.Equal(t, "/tmp/silent", Value(field))
	require.False(t, Directory(rasm.Init(&PathField{})))

	// An unbound field has no window factory.
	plain := rasm.Init(&PathField{Initial: "/tmp/keep", Directory: true})
	Browse(plain)
	require.Equal(t, "/tmp/keep", Value(plain))
}

func TestPathField_Arrange(t *testing.T) {
	field := rasm.Init(&PathField{Label: "Path", Initial: "/tmp"})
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
	field := rasm.Init(&PathField{Label: "Path", Initial: "/tmp"})
	editor, browse := field.ChildBase(0), field.ChildBase(1)
	rd := rasm.NewRenderer()
	width := rasm.NaturalW(field, rd)

	field.Remove(editor)

	require.Less(t, rasm.NaturalW(field, rd), width)
	require.InDelta(t, rasm.NaturalW(browse, rd), rasm.NaturalW(field, rd), 0)
}

func TestValue(t *testing.T) {
	for title, directory := range map[string]bool{"Open": false, "Select Folder": true} {
		t.Run(title, func(t *testing.T) {
			field := rasm.Init(&PathField{Label: "Path", Initial: "/old", Directory: directory})
			ctx := rasm.NewContext(rasm.Init(&column.Column{Content: []rasm.Widget{field}}))

			defer ctx.Free()

			var got string

			ctx.NewWindow = func(name string, _ *rasm.Context, _, _ int) (rasm.HostWindow, error) {
				got = name

				return nil, rasm.ErrNoHost
			}

			Browse(field)
			require.Equal(t, title, got)
			require.Equal(t, "/old", Value(field))
		})
	}

	t.Run("PathFieldWithoutWindowFactory", func(t *testing.T) {
		field := rasm.Init(&PathField{Label: "Path", Initial: "/old"})
		ctx := rasm.NewContext(rasm.Init(&column.Column{Content: []rasm.Widget{field}}))

		defer ctx.Free()

		Browse(field)
		require.Equal(t, "/old", Value(field))
	})
}
