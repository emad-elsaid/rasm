// SPDX-License-Identifier: GPL-3.0-or-later

package pathfield

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/button"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestPathFieldBrowse(t *testing.T) {
	var changed []string
	picked := "/tmp/chosen"
	field := New("Path", "/tmp/start", Opt{
		Directory: true,
		OnBrowse:  func() string { return picked },
		OnChange:  func(path string) { changed = append(changed, path) },
	})
	require.Equal(t, "row", field.Type())
	require.Len(t, field.Kids, 2)
	require.True(t, field.Align)
	text := kit.As[*text.Text](field.Child(0))
	button := kit.As[*button.Button](field.Child(1))
	require.Equal(t, "text", text.Type())
	require.Equal(t, "Path", text.Label)
	require.InDelta(t, 8, text.Weight, 1e-6)
	require.Equal(t, "button", button.Type())
	require.Zero(t, button.Weight)
	require.Equal(t, kit.IconsLookup("FILE_FOLDER"), button.Icon)
	require.True(t, PathFieldDirectory(field))
	require.Equal(t, "/tmp/start", PathFieldValue(field))

	root := column.New(column.Opt{}, field)
	coretest.Bind(root)
	kit.Click(button)
	require.Equal(t, []string{"/tmp/chosen"}, changed)
	require.Equal(t, "/tmp/chosen", PathFieldValue(field))

	// a cancelled host picker changes nothing
	picked = ""
	kit.Click(button)
	require.Equal(t, []string{"/tmp/chosen"}, changed)

	// typing reports through the text field's change
	text.SetValueString("/tmp/typed")
	require.Equal(t, []string{"/tmp/chosen", "/tmp/typed"}, changed)

	// the setters: notifying and silent
	SetPathFieldValue(field, "/tmp/set")
	require.Equal(t, "/tmp/set", changed[len(changed)-1])
	SetPathFieldValueSilent(field, "/tmp/silent")
	require.Equal(t, "/tmp/set", changed[len(changed)-1])
	require.Equal(t, "/tmp/silent", PathFieldValue(field))
	require.False(t, PathFieldDirectory(New("", "", Opt{})))

	// without a host callback the kit dialog runs; headless it is a no-op
	t.Setenv("DISPLAY", "")
	t.Setenv("WAYLAND_DISPLAY", "")
	plain := New("", "/tmp/keep", Opt{Directory: true})
	PathFieldBrowse(plain)
	require.Equal(t, "/tmp/keep", PathFieldValue(plain))
}

func TestPathFieldValue(t *testing.T) {
	t.Run("PathFieldUsesContextPicker", func(t *testing.T) {
		field := New("Path", "/old", Opt{})
		ctx := kit.NewContext(column.New(column.Opt{}, field))
		defer ctx.Free()
		ctx.Picker = kit.FilePickerFunc(
			func(title string, mode kit.FBMode, dir, file string, filters []string, multiple bool) ([]string, int, error) {
				return []string{"/tmp/picked"}, 1, nil
			},
		)
		PathFieldBrowse(field)
		require.Equal(t, "/tmp/picked", PathFieldValue(field))
	})

	t.Run("PathFieldWithoutContextPicker", func(t *testing.T) {
		field := New("Path", "/old", Opt{})
		ctx := kit.NewContext(column.New(column.Opt{}, field))
		defer ctx.Free()
		PathFieldBrowse(field)
		require.Equal(t, "/old", PathFieldValue(field))
	})
}
