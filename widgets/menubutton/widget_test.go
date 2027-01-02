// SPDX-License-Identifier: GPL-3.0-or-later

package menubutton

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/stretchr/testify/require"
)

func TestMenubutton_Layout(t *testing.T) {
	rd := rasm.NewRenderer()
	w := rasm.Init(&Menubutton{Icon: icons.File()})
	width, height := rasm.Natural(w, rd)

	rd.TextScale = 2

	cw, ch := rasm.Natural(w, rd)
	require.InDelta(t, width, cw, 0)
	require.InDelta(t, height, ch, 0)
	w.SetText("Menu")

	_, ch = rasm.Natural(w, rd)
	require.Greater(t, ch, height)
	w.Text.SetVisible(false)

	_, ch = rasm.Natural(w, rd)
	require.InDelta(t, height, ch, 0)
}

func TestMenubutton_Draw(t *testing.T) {
	rd := rasm.NewRenderer()
	ctx, root := coretest.PickerRig(t, rasm.Init(&column.Column{}))
	mb := rasm.Init(&Menubutton{})

	mb.SetText("File")
	root.Add(mb)
	ctx.Layout()

	src := []menu.Item{{Text: "Open"}, {Text: "Save"}}
	mb.SetMenuItems(src)

	src[0].Text = "Changed"
	require.Equal(t, "Open", mb.Items[0].Text, "items are copied")

	require.Equal(t, 1, mb.Press(&input.Event{}))
	require.Equal(t, 1, ctx.Popups.Len())

	popup := ctx.Popups.At(0)
	require.Same(t, mb.BaseWidget(), ctx.Popups.Owner(0))
	require.Equal(t, 2, menu.RowCount(popup))
	require.Equal(t, "Open", menu.RowText(popup, 0))
	ctx.Popups.CloseAll() // the draw checks the plain, unopened look

	w, h := rasm.Natural(mb, rd)
	require.InDelta(t, rasm.Unit(), h, 0)
	require.Greater(t, w, 2*rd.LayoutPad())

	// the plain draw shows the centered label
	r := coretest.Frame(rd, 120, 40)

	rasm.Arrange(mb, 10, 5, 80, rd.LayoutUnit(), rd)
	rasm.DrawTree(mb, rd)

	ink := 0

	for y := mb.Y; y < mb.Y+mb.H; y++ {
		for x := mb.X; x < mb.X+mb.W; x++ {
			if coretest.Pixel(r, x, y) != 0 {
				ink++
			}
		}
	}

	require.Positive(t, ink)

	plain := coretest.Pixel(r, mb.X+4, mb.Y+mb.H/2)
	require.Zero(t, plain, "no pulldown backdrop without hover")

	// hover paints the pulldown's selected inner color
	ctx.Hover = &mb.Base
	r = coretest.Frame(rd, 120, 40)
	rasm.DrawTree(mb, rd)

	hover := coretest.Pixel(r, mb.X+4, mb.Y+mb.H/2)
	require.NotZero(t, hover, "hover draws the pulldown backdrop")
}

func TestMenubutton_Key(t *testing.T) {
	ctx, root := coretest.PickerRig(t, rasm.Init(&column.Column{}))
	mb := rasm.Init(&Menubutton{})

	mb.SetText("File")
	root.Add(mb)
	ctx.Layout()
	mb.SetMenuItems([]menu.Item{{Text: "Open"}, {Text: "Quit"}})

	require.Equal(t, 1, mb.Key(&input.Event{Keysym: "Return"}))
	require.Equal(t, 1, ctx.Popups.Len())
	require.Same(t, mb.BaseWidget(), ctx.Popups.Owner(0))
	require.Equal(t, 2, menu.RowCount(ctx.Popups.At(0)))
}

func TestMenubutton_SetMenuItems(t *testing.T) {
	ctx, root := coretest.MenuRig(t, rasm.Init(&column.Column{}))
	t.Cleanup(ctx.Free)
	menu.Bind(ctx)

	button := rasm.Init(
		&Menubutton{String: "File", Items: []menu.Item{{Text: "New", Description: "Create a file"}}},
	)
	root.Add(button)
	ctx.Layout()
	button.Press(&input.Event{})

	popup := rasm.As[*menu.Menu](ctx.Popups.At(0))
	require.NotNil(t, popup)

	var row a11y.Node

	require.True(t, popup.A11yItem(0, &row))
	require.Equal(t, "Create a file", row.Description)
	ctx.Popups.CloseAll()

	items := []menu.Item{{Text: "Open", Shortcut: "Ctrl+O", Description: "Open a file"}}
	button.SetMenuItems(items)

	items[0].Description = "changed"

	button.Press(&input.Event{})

	popup = rasm.As[*menu.Menu](ctx.Popups.At(0))
	require.NotNil(t, popup)
	require.True(t, popup.A11yItem(0, &row))
	require.Equal(t, "Open a file", row.Description)
	require.Equal(t, "Ctrl+O", button.Items[0].Shortcut)
}
