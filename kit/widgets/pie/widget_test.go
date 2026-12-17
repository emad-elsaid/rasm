// SPDX-License-Identifier: GPL-3.0-or-later

package pie

import (
	"strconv"
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/internal/menutest"
	"github.com/emad-elsaid/bui-go/kit/widgets/menu"
	"github.com/stretchr/testify/require"
)

func TestPieGeometryAndDirectionPick(t *testing.T) {
	ctx, _ := menutest.MenuRig(t)
	ctx.PointerX, ctx.PointerY = 200, 150
	var picked []string
	items := []kit.MenuItem{
		{Text: "West", Enabled: 1, Fn: func(any) { picked = append(picked, "West") }},
		{Text: "East", Enabled: 1, Fn: func(any) { picked = append(picked, "East") }},
		{Text: "South", Enabled: 1, Fn: func(any) { picked = append(picked, "South") }},
		{Text: "North", Enabled: 1, Fn: func(any) { picked = append(picked, "North") }},
	}
	pie := OpenPie(ctx, items, "", kit.PlaceNone, kit.PlaceNone)
	pie.Anim = 1 // no animation: the items are on the radius
	ctx.Layout()
	require.InDelta(t, float32(220), pie.cx, 0.01) // 100 * scale + 6 units
	require.InDelta(t, float32(150), pie.cy, 0.01)

	rW, rE, rS, rN := menu.MenuRowRect(
		pie,
		0,
	), menu.MenuRowRect(
		pie,
		1,
	), menu.MenuRowRect(
		pie,
		2,
	), menu.MenuRowRect(
		pie,
		3,
	)
	require.Less(t, rW.Xmin+rW.W()/2, int(pie.cx))
	require.Greater(t, rE.Xmin+rE.W()/2, int(pie.cx))
	require.Greater(t, rS.Ymin+rS.H()/2, int(pie.cy))
	require.Less(t, rN.Ymin+rN.H()/2, int(pie.cy))

	// moving east selects the East item by direction
	ctx.Motion(int(pie.cx)+60, int(pie.cy), 0)
	require.Equal(t, 1, pie.Hot)
	require.Equal(t, 4, menu.MenuRowCount(pie))

	ctx.Press(int(pie.cx)+60, int(pie.cy), 0)
	require.Equal(t, []string{"East"}, picked)
	require.Zero(t, ctx.PopupCount())
}

func TestPieKeyboardAccelsAndMore(t *testing.T) {
	ctx, _ := menutest.MenuRig(t)
	ctx.PointerX, ctx.PointerY = 200, 150
	var items []kit.MenuItem

	for i := 1; i <= 10; i++ {
		name := "I" + strconv.Itoa(i)
		items = append(items, kit.MenuItem{
			Text: name, Enabled: 1,
			Fn: func(any) {},
		})
	}
	pie := OpenPie(ctx, items, "", kit.PlaceNone, kit.PlaceNone)
	pie.Anim = 1
	ctx.Layout()
	require.Equal(t, pieMaxItems, menu.MenuRowCount(pie))
	require.Equal(t, "More", menu.MenuRowText(pie, pieMaxItems-1))
	require.Len(t, pie.items[pieMaxItems-1].Sub, 3)

	// numpad 8 is north: the fourth item (W, E, S, N order)
	ctx.Key("8", "8", 0)
	require.Zero(t, ctx.PopupCount())

	// the first item's accelerator is its first letter
	pie = OpenPie(ctx, items, "", kit.PlaceNone, kit.PlaceNone)
	pie.Anim = 1
	ctx.Layout()
	require.Equal(t, rune('i'), pie.accel[0])
	ctx.Key("i", "i", 0)
	require.Zero(t, ctx.PopupCount())

	// opened with a held key: a quick release turns it into a click pie
	ctx.KeyHeld = "q"
	pie = OpenPie(ctx, items, "Title", kit.PlaceNone, kit.PlaceNone)
	pie.Anim = 1
	ctx.Layout()
	require.False(t, pie.clickStyle)
	require.Equal(t, "q", pie.key)
	ctx.KeyRelease("q", 0)
	require.True(t, pie.clickStyle)
	require.Equal(t, 1, ctx.PopupCount())
	ctx.ClosePopups()
}

func TestPieUnicodeAcceleratorRange(t *testing.T) {
	start, end := pieAccelRange("界面", '界')
	require.Equal(t, 0, start)
	require.Equal(t, len("界"), end)
	start, end = pieAccelRange("éclair", 'É')
	require.Equal(t, 0, start)
	require.Equal(t, len("é"), end)
}

func TestPieMenuShow(t *testing.T) {
	root := column.New(column.Opt{})
	ctx := kit.NewContext(root)
	menu.Bind(ctx)
	ctx.Configure(320, 240)
	pie := PieMenuShow(ctx, []menu.MenuItem{{Text: "North"}, {Text: "South"}}, "Mode", 50, 40)
	require.NotNil(t, pie)
	require.Equal(t, 1, ctx.PopupCount())
	ctx.ClosePopups()
}
