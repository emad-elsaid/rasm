// SPDX-License-Identifier: GPL-3.0-or-later

package menu

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/stretchr/testify/require"
)

func TestMenuSpecPick(t *testing.T) {
	root := column.New(column.Opt{})
	ctx := kit.NewContext(root)
	Bind(ctx)
	ctx.Configure(200, 200)
	// menuSpecPick assigns Fn only to plain items without their own callback
	spec := menuSpecPick([]MenuItem{
		{Text: "Pick me"},
		{Text: "Quit", OnClick: func() {}},
		MenuSeparator(),
	}, func(text string) { require.Equal(t, "Pick me", text) })
	require.NotNil(t, spec[0].Fn)
	require.NotNil(t, spec[1].Fn)
	require.Nil(t, spec[2].Fn)
}

func TestMenuShow(t *testing.T) {
	root := column.New(column.Opt{})
	ctx := kit.NewContext(root)
	Bind(ctx)
	ctx.Configure(320, 240)
	var picked string
	menu := MenuShow(ctx, root, []MenuItem{
		{Text: "New"},
		MenuSeparator(),
		{Text: "Quit", OnClick: func() { picked = "quit" }},
	}, MenuOpts{At: &[2]int{10, 10}, OnPick: func(text string) { picked = text }})
	require.NotNil(t, menu)
	require.Equal(t, 1, ctx.PopupCount())
	require.Equal(t, "menu", menu.Type())
	require.Equal(t, "New", MenuRowText(menu, 0))
	require.Equal(t, "-", MenuRowText(menu, 1))

	// lay the popup out before clicking its first row
	r := ctx.Render(gpu.NewRaster(320, 240), 320, 240, true)
	_ = r
	row := MenuRowRect(menu, 0)
	ctx.Press(row.Xmin+4, row.Ymin+row.H()/2, 0)
	ctx.Release(row.Xmin+4, row.Ymin+row.H()/2, 0)
	require.Equal(t, "New", picked)
	require.Equal(t, 0, ctx.PopupCount())
}
