// SPDX-License-Identifier: GPL-3.0-or-later

package pie

import (
	"strconv"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/stretchr/testify/require"
)

func TestOpenPie(t *testing.T) {
	ctx, _ := coretest.MenuRig(t, rasm.Init(&column.Column{}))

	ctx.PointerX, ctx.PointerY = 200, 150

	var picked []string

	items := []rasm.MenuItem{
		{Text: "West", Enabled: 1, Fn: func(any) { picked = append(picked, "West") }},
		{Text: "East", Enabled: 1, Fn: func(any) { picked = append(picked, "East") }},
		{Text: "South", Enabled: 1, Fn: func(any) { picked = append(picked, "South") }},
		{Text: "North", Enabled: 1, Fn: func(any) { picked = append(picked, "North") }},
	}
	OpenPie(ctx, items, "", rasm.PlaceNone, rasm.PlaceNone)

	pie := rasm.As[*Pie](ctx.Popups.At(ctx.Popups.Len() - 1))
	require.Equal(t, -1, pie.HoveredIndex())

	pie.Anim = 1 // no animation: the items are on the radius

	ctx.Layout()

	require.InDelta(t, pieRadius(rasm.RendererOf(pie))+6*rasm.RendererOf(pie).LayoutUnit(), pie.cx, 0.01)
	require.InDelta(t, pieRadius(rasm.RendererOf(pie))+2.5*rasm.RendererOf(pie).LayoutUnit(), pie.cy, 0.01)

	rW, rE, rS, rN := menu.RowRect(
		pie,
		0,
	), menu.RowRect(
		pie,
		1,
	), menu.RowRect(
		pie,
		2,
	), menu.RowRect(
		pie,
		3,
	)
	require.Less(t, rW.Min.X+rW.Dx()/2, int(pie.cx))
	require.Greater(t, rE.Min.X+rE.Dx()/2, int(pie.cx))
	require.Greater(t, rS.Min.Y+rS.Dy()/2, int(pie.cy))
	require.Less(t, rN.Min.Y+rN.Dy()/2, int(pie.cy))

	// moving east selects the East item by direction
	ctx.Motion(int(pie.cx)+60, int(pie.cy), 0)
	require.Equal(t, 1, pie.Hot)
	require.Equal(t, 4, menu.RowCount(pie))

	ctx.Press(int(pie.cx)+60, int(pie.cy), 0)
	require.Equal(t, []string{"East"}, picked)
	require.Zero(t, ctx.Popups.Len())
}

func TestPie_Key(t *testing.T) {
	t.Run("redraw updates shortcuts after editing items", func(t *testing.T) {
		s := coretest.New(rasm.Init(&column.Column{}), 640, 480)
		defer s.Close()

		OpenPie(s.Ctx, []rasm.MenuItem{{Text: "West", Enabled: 1}}, "", 320, 240)

		n := rasm.As[*Pie](s.Ctx.Popups.At(0))

		n.Items[0].Text = "North"
		n.Items = append(n.Items, rasm.MenuItem{Text: "East", Enabled: 1})
		n.Redraw()
		s.Frame()
		require.Equal(t, 'n', n.accel[0])
		require.Equal(t, 'e', n.accel[1])
	})

	t.Run("release selects after a palette command opens the pie", func(t *testing.T) {
		s := coretest.New(rasm.Init(&column.Column{}), 640, 480)

		defer s.Close()

		picked := false

		s.Motion(320, 240, 0)
		menu.OpenPalette(s.Ctx, []menu.Item{{Text: "Pie", OnClick: func() {
			Show(s.Ctx, []menu.Item{{Text: "West"}, {Text: "East", OnClick: func() { picked = true }}}, "", 320, 240)
		}}}, nil)
		s.Key("", "Return", 0)
		s.Frame()
		require.NotNil(t, rasm.As[*Pie](s.Ctx.Popups.At(0)))

		s.Motion(400, 240, 0)
		s.KeyRelease("Return", 0)
		require.True(t, picked)
		require.Zero(t, s.Ctx.Popups.Len())
	})

	ctx, _ := coretest.MenuRig(t, rasm.Init(&column.Column{}))

	ctx.PointerX, ctx.PointerY = 200, 150

	var items []rasm.MenuItem

	for i := 1; i <= 10; i++ {
		name := "I" + strconv.Itoa(i)

		items = append(items, rasm.MenuItem{
			Text: name, Enabled: 1,
			Fn: func(any) {},
		})
	}

	OpenPie(ctx, items, "", rasm.PlaceNone, rasm.PlaceNone)

	pie := rasm.As[*Pie](ctx.Popups.At(ctx.Popups.Len() - 1))

	pie.Anim = 1

	ctx.Layout()
	require.Equal(t, pieMaxItems, menu.RowCount(pie))
	require.Equal(t, "More", menu.RowText(pie, pieMaxItems-1))
	require.Len(t, pie.Items[pieMaxItems-1].Sub, 3)

	// numpad 8 is north: the fourth item (W, E, S, N order)
	ctx.Key("8", "8", 0)
	require.Zero(t, ctx.Popups.Len())

	// the first item's accelerator is its first letter
	OpenPie(ctx, items, "", rasm.PlaceNone, rasm.PlaceNone)

	pie = rasm.As[*Pie](ctx.Popups.At(ctx.Popups.Len() - 1))
	pie.Anim = 1

	ctx.Layout()
	require.Equal(t, rune('i'), pie.accel[0])
	ctx.Key("i", "i", 0)
	require.Zero(t, ctx.Popups.Len())

	// opened with a held key: a quick release turns it into a click pie
	ctx.Key("q", "q", 0)
	OpenPie(ctx, items, "Title", rasm.PlaceNone, rasm.PlaceNone)

	pie = rasm.As[*Pie](ctx.Popups.At(ctx.Popups.Len() - 1))
	pie.Anim = 1

	ctx.Layout()
	require.False(t, pie.clickStyle)
	require.Equal(t, "q", pie.key)
	ctx.KeyRelease("q", 0)

	require.True(t, pie.clickStyle)
	require.Equal(t, 1, ctx.Popups.Len())
	ctx.Popups.CloseAll()
}

func TestPie_InvalidateContent(t *testing.T) {
	s := coretest.New(rasm.Init(&column.Column{}), 640, 480)
	defer s.Close()

	items := make([]rasm.MenuItem, pieMaxItems)

	items[pieMaxItems-1].Text = "Eighth"
	OpenPie(s.Ctx, items, "", 320, 240)

	n := rasm.As[*Pie](s.Ctx.Popups.At(0))

	n.Items = append(n.Items, rasm.MenuItem{Text: "Ninth", Enabled: 1})

	entries := n.Items

	n.Redraw()
	s.Frame()
	require.Len(t, n.Items, pieMaxItems)
	require.Equal(t, "Eighth", entries[pieMaxItems-1].Text)
	require.Equal(t, "Ninth", entries[pieMaxItems].Text)

	more := n.Items[pieMaxItems-1]
	require.Equal(t, "More", more.Text)
	require.Len(t, more.Sub, 2)
	require.Equal(t, "Eighth", more.Sub[0].Text)
	require.Equal(t, "Ninth", more.Sub[1].Text)

	n.Items = append(n.Items, rasm.MenuItem{Text: "Tenth", Enabled: 1})
	n.Redraw()
	s.Frame()
	require.Len(t, n.Items, pieMaxItems)

	sub := n.Items[pieMaxItems-1].Sub
	require.Len(t, sub, 3)
	require.Equal(t, "Eighth", sub[0].Text)
	require.Equal(t, "Ninth", sub[1].Text)
	require.Equal(t, "Tenth", sub[2].Text)
}

func TestPieAccelRange(t *testing.T) {
	start, end := pieAccelRange("界面", '界')
	require.Equal(t, 0, start)
	require.Equal(t, len("界"), end)

	start, end = pieAccelRange("éclair", 'É')
	require.Equal(t, 0, start)
	require.Equal(t, len("é"), end)
}

func TestShow(t *testing.T) {
	root := rasm.Init(&column.Column{})
	ctx := rasm.NewContext(root)
	menu.Bind(ctx)
	ctx.Configure(320, 240)
	Show(ctx, []menu.Item{{Text: "North"}, {Text: "South"}}, "Mode", 50, 40)

	pie := rasm.As[*Pie](ctx.Popups.At(ctx.Popups.Len() - 1))
	require.NotNil(t, pie)
	require.Equal(t, 1, ctx.Popups.Len())
	ctx.Popups.CloseAll()
}
