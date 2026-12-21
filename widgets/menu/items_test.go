// SPDX-License-Identifier: GPL-3.0-or-later

package menu

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/textarea"
	"github.com/stretchr/testify/require"
)

func TestMenuSpecPick(t *testing.T) {
	root := column.New(column.Opt{})
	ctx := rasm.NewContext(root)
	Bind(ctx)
	ctx.Configure(200, 200)

	// menuSpecPick assigns Fn only to plain items without their own callback
	spec := menuSpecPick([]Item{
		{Text: "Pick me"},
		{Text: "Quit", OnClick: func() {}},
		Separator(),
	}, func(text string) { require.Equal(t, "Pick me", text) })
	require.NotNil(t, spec[0].Fn)
	require.NotNil(t, spec[1].Fn)
	require.Nil(t, spec[2].Fn)
}

func TestOpenPalette(t *testing.T) {
	field := textarea.New("draft", textarea.Opt{})
	ctx := rasm.NewContext(column.New(column.Opt{}, field))

	defer ctx.Free()

	Bind(ctx)
	ctx.Configure(640, 480)
	ctx.FocusNode(field)

	picked := false

	var history RecentSearches

	OpenPalette(ctx, []Item{
		{Text: "Disabled", Disabled: true},
		Separator(),
		{Text: "File", Sub: []Item{
			{Text: "Save"},
			{Text: "Open", OnClick: func() { picked = true }},
		}},
	}, &history)

	m := rasm.As[*Menu](ctx.Popup(0))
	require.NotNil(t, m)

	_, drawErr := ctx.Render(gpu.NewRaster(640, 480), 640, 480, true)

	require.NoError(t, drawErr)
	require.Equal(t, 3, m.RowCount())
	require.Equal(t, 1, m.Hot)
	ctx.Key("open", "", 0)
	require.Equal(t, 1, m.RowCount())
	require.Contains(t, m.RowText(0), "Open")
	ctx.Key("", "Return", 0)

	require.True(t, picked)
	require.Zero(t, ctx.PopupCount())
	require.Same(t, &field.Base, ctx.Focus)
	require.Equal(t, "draft", field.TextValue())

	choices := []Item{{Text: "cube a"}, {Text: "cube b"}}
	OpenPalette(ctx, choices, &history)
	ctx.Key("cube b", "", 0)
	ctx.Key("", "Return", 0)
	require.Zero(t, ctx.PopupCount())

	for _, tc := range []struct {
		history *RecentSearches
		first   string
	}{{&history, "cube b"}, {nil, "cube a"}, {&RecentSearches{}, "cube a"}} {
		OpenPalette(ctx, choices, tc.history)
		ctx.Key("c", "", 0)
		require.Equal(t, tc.first, RowText(ctx.Popup(0), 0))
		ctx.ClosePopups()
	}
}

func TestShow(t *testing.T) {
	root := column.New(column.Opt{})
	ctx := rasm.NewContext(root)
	Bind(ctx)
	ctx.Configure(320, 240)

	var picked string

	Show(ctx, root, []Item{
		{Text: "New"},
		Separator(),
		{Text: "Quit", OnClick: func() { picked = "quit" }},
	}, Opts{At: &[2]int{10, 10}, OnPick: func(text string) { picked = text }})

	menu := rasm.As[*Menu](ctx.Popup(ctx.PopupCount() - 1))

	require.NotNil(t, menu)
	require.Equal(t, 1, ctx.PopupCount())
	require.Equal(t, "menu", menu.Type())
	require.Equal(t, "New", RowText(menu, 0))
	require.Equal(t, "-", RowText(menu, 1))

	// lay the popup out before clicking its first row
	_, err := ctx.Render(gpu.NewRaster(320, 240), 320, 240, true)
	require.NoError(t, err)

	row := RowRect(menu, 0)
	ctx.Press(row.Xmin+4, row.Ymin+row.H()/2, 0)
	ctx.Release(row.Xmin+4, row.Ymin+row.H()/2, 0)
	require.Equal(t, "New", picked)
	require.Equal(t, 0, ctx.PopupCount())
}
