// SPDX-License-Identifier: GPL-3.0-or-later

package menubutton

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/widgets/internal/menutest"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/stretchr/testify/require"
)

// shared: frame setup and drawing assertions use the same renderer in serial tests.
var testRD = rasm.NewRenderer()

func TestMenubutton_Draw(t *testing.T) {
	ctx, root := menutest.PickerRig(t)
	mb := New("", nil, Opt{})

	mb.Text = "File"
	root.Add(mb)
	ctx.Layout()

	src := []menu.Item{{Text: "Open"}, {Text: "Save"}}
	mb.SetMenuItems(src)

	src[0].Text = "Changed"
	require.Equal(t, "Open", mb.items[0].Text, "items are copied")

	require.Equal(t, 1, mb.Press(&rasm.InputEvent{}))
	require.Equal(t, 1, ctx.PopupCount())

	popup := ctx.Popup(0)
	require.Same(t, mb.BaseWidget(), ctx.PopupOwner(0))
	require.Equal(t, 2, menu.RowCount(popup))
	require.Equal(t, "Open", menu.RowText(popup, 0))
	ctx.ClosePopups() // the draw checks the plain, unopened look

	w, h := rasm.Natural(mb, testRD)
	require.Equal(t, rasm.Unit(), h)
	require.Greater(t, w, 2*rasm.Pad())

	// the plain draw shows the centered label
	r := menutest.DrawRig(testRD, 120, 40)

	mb.X, mb.Y, mb.W, mb.H = 10, 5, 80, rasm.Unit()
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

func TestMenubutton_Key(t *testing.T) {
	ctx, root := menutest.PickerRig(t)
	mb := New("", nil, Opt{})

	mb.Text = "File"
	root.Add(mb)
	ctx.Layout()
	mb.SetMenuItems([]menu.Item{{Text: "Open"}, {Text: "Quit"}})

	require.Equal(t, 1, mb.Key(&rasm.InputEvent{Keysym: "Return"}))
	require.Equal(t, 1, ctx.PopupCount())
	require.Same(t, mb.BaseWidget(), ctx.PopupOwner(0))
	require.Equal(t, 2, menu.RowCount(ctx.Popup(0)))
}

func TestMenubutton_SetMenuItems(t *testing.T) {
	ctx, root := menutest.MenuRig(t)
	t.Cleanup(ctx.Free)
	menu.Bind(ctx)

	button := New("File", []menu.Item{{Text: "New", Description: "Create a file"}}, Opt{})
	root.Add(button)
	ctx.Layout()
	button.Press(&rasm.InputEvent{})

	popup := rasm.As[*menu.Menu](ctx.Popup(0))
	require.NotNil(t, popup)

	var row rasm.A11yNode

	require.True(t, popup.A11yItem(0, &row))
	require.Equal(t, "Create a file", row.Description)
	ctx.ClosePopups()

	items := []menu.Item{{Text: "Open", Shortcut: "Ctrl+O", Description: "Open a file"}}
	button.SetMenuItems(items)

	items[0].Description = "changed"

	button.Press(&rasm.InputEvent{})

	popup = rasm.As[*menu.Menu](ctx.Popup(0))
	require.NotNil(t, popup)
	require.True(t, popup.A11yItem(0, &row))
	require.Equal(t, "Open a file", row.Description)
	require.Equal(t, "Ctrl+O", button.items[0].Shortcut)
}
