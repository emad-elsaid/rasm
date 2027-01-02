// SPDX-License-Identifier: GPL-3.0-or-later

package pie

import (
	"image"
	"strconv"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/menu"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestPie_DrawTree(t *testing.T) {
	s := coretest.New(rasm.Init(&column.Column{}), 256, 192)
	defer s.Close()

	s.Ctx.SetAnimations(false)
	s.Ctx.SetFontSize(32)
	s.Ctx.SetTextShadow(false)

	items := []rasm.MenuItem{
		{Text: "Go", Enabled: 1},
		{Text: "West", Enabled: 1},
		{Text: "Save", Icon: icons.Plus(), Enabled: 1},
		{Text: "Tools", Enabled: 1},
	}
	OpenPie(s.Ctx, items, "Item", 128, 96)

	n := rasm.As[*Pie](s.Ctx.Popups.At(0))
	r := gpu.NewRaster(256, 192)
	buf := gpu.NewCommandBuffer()
	r.AttachSink(buf)

	_, err := s.Ctx.Render(r, 256, 192, true)
	require.NoError(t, err)
	require.True(t, n.compact)

	var labels []string

	for _, cmd := range buf.Commands() {
		if cmd.Kind == gpu.CommandText && cmd.Text != "_" {
			labels = append(labels, cmd.Text)
		}
	}

	require.Len(t, labels, 5)
	require.Equal(t, []string{"Item", "Go", "West", "Save"}, labels[:4])
	require.NotEmpty(t, labels[4])
	require.NotEqual(t, items[3].Text, labels[4])
}

func TestOpenPie(t *testing.T) {
	t.Run("compact title does not select an action", func(t *testing.T) {
		s := coretest.New(rasm.Init(&column.Column{}), 256, 192)
		defer s.Close()

		s.Ctx.SetAnimations(false)
		s.Ctx.SetFontSize(32)

		picked := false
		items := make([]rasm.MenuItem, 8)

		for i := range items {
			items[i] = rasm.MenuItem{Text: "Item", Enabled: 1, Fn: func(any) { picked = true }}
		}

		OpenPie(s.Ctx, items, "Go", 128, 96)

		n := rasm.As[*Pie](s.Ctx.Popups.At(0))
		s.Frame()
		require.True(t, n.compact)

		for _, anim := range []float32{0, 0.5, 1} {
			n.Anim = anim
			require.Equal(t, -1, pieDirHot(n, 108, 96))
			require.False(t, n.dirValid)
		}

		r := n.RowRect(3)
		s.Motion(r.Min.X+9, (r.Min.Y+r.Max.Y)/2, 0)
		require.Equal(t, 3, n.Hot)
		s.Motion(108, 96, 0)
		require.Equal(t, -1, n.Hot)
		require.False(t, n.dirValid)
		s.Click(108, 96, 0)
		require.False(t, picked)
	})

	t.Run("large font keeps actions selectable", func(t *testing.T) {
		s := coretest.New(rasm.Init(&column.Column{}), 800, 600)
		defer s.Close()

		s.Ctx.SetAnimations(false)
		s.Ctx.SetFontSize(32)

		picked := -1
		items := []rasm.MenuItem{
			{Text: "West", Enabled: 1, Fn: func(any) { picked = 0 }},
			{Text: "East", Enabled: 1, Fn: func(any) { picked = 1 }},
		}
		OpenPie(s.Ctx, items, "Title", 400, 300)

		n := rasm.As[*Pie](s.Ctx.Popups.At(0))
		s.Frame()

		for i := range items {
			r := n.RowRect(i)
			require.GreaterOrEqual(t, float32(r.Dy()), s.Ctx.RD.LineHeight())
			s.Motion((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2, 0)
			require.Equal(t, i, n.Hot)
		}

		r := n.RowRect(1)
		s.Click((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2, 0)
		require.Equal(t, 1, picked)
	})

	eight := []string{"Item", "Item", "Item", "Item", "Item", "Item", "Item", "Item"}

	for _, tc := range []struct {
		name                string
		width, height, x, y int
		labels              []string
		title               string
		scale, font         float32
	}{
		{"small centered", 256, 192, 128, 96, []string{"Open", "Save"}, "", 1, 0},
		{"edge", 400, 300, 0, 0, []string{"Item", "Item", "A very long south label", "A very long north label", "Item", "Item", "Item", "Item"}, "", 1, 0},
		{"short titled", 256, 192, 128, 96, []string{"Tool", "Tool", "Tool", "Tool"}, "Mode", 1, 0},
		{"short eight", 256, 192, 128, 96, eight, "", 1, 0},
		{"short eight 2x", 512, 384, 256, 192, eight, "", 2, 0},
		{"eight 24pt", 256, 192, 128, 96, eight, "", 1, 24},
		{"eight 32pt", 256, 192, 128, 96, eight, "", 1, 32},
		{"eight 32pt titled", 256, 192, 128, 96, eight, "Tools", 1, 32},
		{"eight 32pt smaller", 240, 180, 120, 90, eight, "", 1, 32},
		{"eight 32pt nearby", 300, 200, 150, 100, eight, "", 1, 32},
		{"eight 32pt wide", 1000, 192, 0, 0, eight, "", 1, 32},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := coretest.New(rasm.Init(&column.Column{}), tc.width, tc.height)
			defer s.Close()

			s.Ctx.SetAnimations(false)
			s.Ctx.SetScale(tc.scale)

			if tc.font > 0 {
				s.Ctx.SetFontSize(tc.font)
			}

			picked := -1
			items := make([]rasm.MenuItem, len(tc.labels))

			for i, label := range tc.labels {
				items[i] = rasm.MenuItem{Text: label, Enabled: 1, Fn: func(any) { picked = i }}
			}

			OpenPie(s.Ctx, items, tc.title, tc.x, tc.y)

			n := rasm.As[*Pie](s.Ctx.Popups.At(0))
			s.Frame()

			if len(items) == 2 {
				require.InDelta(t, tc.x, n.cx, 1)
				require.InDelta(t, tc.y, n.cy, 1)
			}

			rd := rasm.CtxRenderer(n.Ctx())
			center := rasm.R(n.cx-19*rd.Scale(), n.cy-19*rd.Scale(), 38*rd.Scale(), 38*rd.Scale()).Snap()
			titleWidth := text.PlainWidth(rd, tc.title) + 2*float32(rd.Pad())
			title := rasm.Pixels(
				int(n.cx-titleWidth*0.5), int(n.cy-21*rd.Scale()-float32(rd.Unit())),
				int(titleWidth), rd.Unit(),
			)
			s.Motion(int(n.cx), int(n.cy), 0)
			require.Equal(t, -1, n.Hot)

			testPieRows(t, s, n, tc.font, center, title)

			r := n.RowRect(1)
			s.Click((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2, 0)
			require.Equal(t, 1, picked)
		})
	}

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

	require.InDelta(t, 200, pie.cx, 0.01)
	require.InDelta(t, 150, pie.cy, 0.01)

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

func TestPie_RowRect(t *testing.T) {
	s := coretest.New(rasm.Init(&column.Column{}), 256, 192)
	defer s.Close()

	s.Ctx.SetAnimations(false)
	s.Ctx.SetFontSize(32)

	picked := -1
	items := make([]rasm.MenuItem, 8)

	for i := range items {
		items[i] = rasm.MenuItem{Text: "Item", Enabled: 1, Fn: func(any) { picked = i }}
	}

	OpenPie(s.Ctx, items, "", 128, 96)

	n := rasm.As[*Pie](s.Ctx.Popups.At(0))
	s.Frame()
	require.True(t, n.compact)

	s.Motion(128, 70, 0)
	require.Equal(t, 3, n.Hot)

	r := n.RowRect(3)
	x, y := r.Min.X+9, (r.Min.Y+r.Max.Y)/2
	s.Motion(x, y, 0)
	require.Equal(t, 3, n.Hot)
	s.Click(x, y, 0)
	require.Equal(t, 3, picked)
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

func testPieRows(t *testing.T, s *coretest.Session, n *Pie, font float32, center, title image.Rectangle) {
	t.Helper()

	items := n.Items
	rd := rasm.CtxRenderer(n.Ctx())

	for i := range items {
		r := n.RowRect(i)
		require.False(t, r.Empty(), "%v", r)
		require.True(t, r.In(n.LayoutRect.Snap()), "%v", r)

		if font != 0 {
			require.GreaterOrEqual(t, float32(r.Dy()), rd.LineHeight(), "%v", r)
			require.GreaterOrEqual(t, float32(r.Dy()), rd.RowHeight()-1, "%v", r)
		}

		require.False(t, r.Overlaps(center), "%v and %v", r, center)

		if n.Title != "" && !n.compact {
			require.False(t, r.Overlaps(title), "%v and title %v", r, title)
		}

		if font == 0 && (len(items) == 2 || i < 2 || i >= 4) {
			require.GreaterOrEqual(t, float32(r.Dx()), text.PlainWidth(rd, items[i].Text)+2*rd.LayoutPad())
		}

		for j := range i {
			require.False(t, r.Overlaps(n.RowRect(j)), "%v and %v", r, n.RowRect(j))
		}

		s.Motion((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2, 0)
		require.Equal(t, i, n.Hot)
	}
}
