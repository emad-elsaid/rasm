// SPDX-License-Identifier: GPL-3.0-or-later

package menubutton

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/menutest"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/stretchr/testify/require"
)

var testRD = kit.NewRenderer()

func TestMenubuttonItemsOpenAndDraw(t *testing.T) {
	ctx, root := menutest.PickerRig(t)
	mb := New("", nil, Opt{})
	mb.Text = "File"
	root.Add(mb)
	ctx.Layout()
	src := []menu.MenuItem{{Text: "Open"}, {Text: "Save"}}
	mb.SetMenuItems(src)
	src[0].Text = "Changed"
	require.Equal(t, "Open", mb.items[0].Text, "items are copied")

	require.Equal(t, 1, mb.Press(&kit.InputEvent{}))
	require.Equal(t, 1, ctx.PopupCount())
	popup := ctx.Popup(0)
	require.Same(t, mb.BaseWidget(), ctx.PopupOwner(0))
	require.Equal(t, 2, menu.MenuRowCount(popup))
	require.Equal(t, "Open", menu.MenuRowText(popup, 0))
	ctx.ClosePopups() // the draw checks the plain, unopened look

	w, h := kit.Natural(mb, testRD)
	require.Equal(t, kit.Unit(), h)
	require.Greater(t, w, 2*kit.Pad())

	// the plain draw shows the centered label
	r := menutest.DrawRig(testRD, 120, 40)
	mb.X, mb.Y, mb.W, mb.H = 10, 5, 80, kit.Unit()
	mb.Draw(testRD)
	ink := 0

	for y := mb.Y; y < mb.Y+mb.H; y++ {
		for x := mb.X; x < mb.X+mb.W; x++ {
			if menutest.Pixel(r, x, y) != 0 {
				ink++
			}
		}
	}
	require.Greater(t, ink, 0)
	plain := menutest.Pixel(r, mb.X+4, mb.Y+mb.H/2)
	require.Zero(t, plain, "no pulldown backdrop without hover")

	// hover paints the pulldown's selected inner color
	ctx.Hover = &mb.Base
	r = menutest.DrawRig(testRD, 120, 40)
	mb.Draw(testRD)
	hover := menutest.Pixel(r, mb.X+4, mb.Y+mb.H/2)
	require.NotZero(t, hover, "hover draws the pulldown backdrop")
}

func TestMenubuttonKeyOpens(t *testing.T) {
	ctx, root := menutest.PickerRig(t)
	mb := New("", nil, Opt{})
	mb.Text = "File"
	root.Add(mb)
	ctx.Layout()
	mb.SetMenuItems([]menu.MenuItem{{Text: "Open"}, {Text: "Quit"}})
	require.Equal(t, 1, mb.Key(&kit.InputEvent{Keysym: "Return"}))
	require.Equal(t, 1, ctx.PopupCount())
	require.Same(t, mb.BaseWidget(), ctx.PopupOwner(0))
	require.Equal(t, 2, menu.MenuRowCount(ctx.Popup(0)))
}

func TestMenuButtonDescriptions(t *testing.T) {
	ctx, root := menutest.MenuRig(t)
	t.Cleanup(ctx.Free)
	menu.Bind(ctx)
	button := New("File", []menu.MenuItem{{Text: "New", Description: "Create a file"}}, Opt{})
	root.Add(button)
	ctx.Layout()
	button.Press(&kit.InputEvent{})
	popup := kit.As[*menu.Menu](ctx.Popup(0))
	require.NotNil(t, popup)
	var row kit.A11yNode
	require.True(t, popup.A11yItem(0, &row))
	require.Equal(t, "Create a file", row.Description)
	ctx.ClosePopups()

	items := []menu.MenuItem{{Text: "Open", Shortcut: "Ctrl+O", Description: "Open a file"}}
	button.SetMenuItems(items)
	items[0].Description = "changed"
	button.Press(&kit.InputEvent{})
	popup = kit.As[*menu.Menu](ctx.Popup(0))
	require.NotNil(t, popup)
	require.True(t, popup.A11yItem(0, &row))
	require.Equal(t, "Open a file", row.Description)
	require.Equal(t, "Ctrl+O", button.items[0].Shortcut)
}
