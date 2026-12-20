// SPDX-License-Identifier: GPL-3.0-or-later

package pathfield

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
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
	text := rasm.As[*text.Text](field.Child(0))
	button := rasm.As[*button.Button](field.Child(1))
	require.Equal(t, "text", text.Type())
	require.Equal(t, "Path", text.Label)
	require.InDelta(t, 8, text.Weight, 1e-6)
	require.Equal(t, "button", button.Type())
	require.Zero(t, button.Weight)
	require.Equal(t, icons.FileFolder, button.Icon)
	require.True(t, PathFieldDirectory(field))
	require.Equal(t, "/tmp/start", PathFieldValue(field))

	root := column.New(column.Opt{}, field)
	coretest.Bind(root)
	rasm.Click(button)
	require.Equal(t, []string{"/tmp/chosen"}, changed)
	require.Equal(t, "/tmp/chosen", PathFieldValue(field))

	// a cancelled host picker changes nothing
	picked = ""
	rasm.Click(button)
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

	// An unbound field has no window factory.
	plain := New("", "/tmp/keep", Opt{Directory: true})
	PathFieldBrowse(plain)
	require.Equal(t, "/tmp/keep", PathFieldValue(plain))
}

func TestPathFieldValue(t *testing.T) {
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
			PathFieldBrowse(field)
			require.Equal(t, title, got)
			require.Equal(t, "/old", PathFieldValue(field))
		})
	}

	t.Run("PathFieldWithoutWindowFactory", func(t *testing.T) {
		field := New("Path", "/old", Opt{})
		ctx := rasm.NewContext(column.New(column.Opt{}, field))
		defer ctx.Free()
		PathFieldBrowse(field)
		require.Equal(t, "/old", PathFieldValue(field))
	})
}
