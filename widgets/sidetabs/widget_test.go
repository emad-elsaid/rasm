// SPDX-License-Identifier: GPL-3.0-or-later

package sidetabs

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func overflowSide(rd *rasm.Renderer, h int) *Sidetabs {
	n := rasm.Init(&Sidetabs{Tabs: make([]SideTab, 12)})

	rasm.Arrange(n, 5, 10, 200, float32(h), rd)

	return n
}

func TestSidetabs_SetScroll(t *testing.T) {
	n := overflowSide(rasm.NewRenderer(), 100)
	require.Equal(t, -1, n.HoveredIndex())

	n.SetScroll(8)
	n.Arrange(rasm.RendererOf(n))
	require.Equal(t, 8, n.Scroll)
	require.Zero(t, n.Current)
}

func sideGap(n *Sidetabs) int {
	return scalar.IRound(0.5 * rasm.RendererOf(n).LayoutUnit())
}

func TestSidetabs_Init(t *testing.T) {
	t.Run("GroupedPages", func(t *testing.T) {
		st := rasm.Init(&Sidetabs{
			Tabs: []SideTab{
				{Icon: icons.ObjectData(), Title: "Object", Page: rasm.Init(&column.Column{})},
				{Icon: icons.Modifier(), Title: "Modifiers", Page: rasm.Init(&column.Column{}), Group: true},
			},
		})
		require.Equal(t, []icons.Icon{icons.ObjectData(), icons.Modifier()}, st.ItemIcons)
		require.Equal(t, []string{"Object", "Modifiers"}, st.Titles())
		require.Equal(t, []string{"0", "1"}, st.Groups)
		require.Equal(t, 0, st.Current)
		st.SetCurrent(1)
		require.Equal(t, 1, st.Current)
	})

	t.Run("TabPageIdentity", func(t *testing.T) {
		var missing *text.Text

		for _, side := range []bool{false, true} {
			page := rasm.Init(&text.Text{Text: "second"})

			var tabsWidget interface {
				rasm.Widget
				Select(index int)
				Page() rasm.Widget
			}

			if side {
				tabsWidget = rasm.Init(&Sidetabs{Tabs: []SideTab{{Page: missing}, {Page: page}}})
			} else {
				tabsWidget = rasm.Init(&tabs.Tabs{Tabs: []tabs.Tab{{Page: missing}, {Page: page}}})
			}

			var source rasm.Widget

			rasm.On(tabsWidget, rasm.Handlers{Change: func(w rasm.Widget) { source = w }})
			tabsWidget.Select(1)
			require.Same(t, tabsWidget, source)
			require.Same(t, page, tabsWidget.Page())
		}
	})

	n := rasm.Init(&Sidetabs{})
	n.SetIcons([]icons.Icon{icons.ObjectData()})
	require.Len(t, n.ItemIcons, 1)
	require.Equal(t, icons.ObjectData(), n.ItemIcon(0))
}

func sideExtent(n *Sidetabs) int {
	return sideTabY(n, len(n.Items)-1) - n.Y + sideTabH(n) + sideGap(n)
}

func sideTabYS(n *Sidetabs, i int) int {
	return sideTabY(n, i) - sideOff(n)
}

func requireSideVisible(t *testing.T, n *Sidetabs, i int) {
	t.Helper()

	y := sideTabY(n, i) - n.Scroll
	require.GreaterOrEqual(t, y, n.Y)
	require.LessOrEqual(t, y+sideTabH(n), n.Y+n.H)
}

func TestSidetabs_Hit(t *testing.T) {
	pages := []SideTab{
		{Title: "Code review", Icon: icons.Text()},
		{Title: "Activity", Icon: icons.Console()},
		{Title: "Viewport", Icon: icons.ShadingRendered(), Group: true},
	}
	n := rasm.Init(&Sidetabs{Tabs: pages})
	s := coretest.New(n, 640, 480)

	defer s.Close()

	s.Frame()

	for i, page := range pages {
		t.Run(page.Title, func(t *testing.T) {
			y := sideTabYS(n, i)
			s.Motion(n.X+sideBarW(n)/2, y+sideTabH(n)/2, 0)
			s.Advance(time.Second)
			s.Frame()

			require.True(t, tooltip.Visible(s.Ctx))
			require.IsType(t, &button.Button{}, s.Ctx.Hover.Widget())
			require.Equal(t, page.Title, tooltip.Of(s.Ctx.Hover))

			tip := tooltip.Rect(s.Ctx)
			require.GreaterOrEqual(t, tip.Min.Y, y+sideTabH(n))
			require.Less(t, tip.Min.Y, y+2*sideTabH(n))

			before := n.Current
			s.Press(n.X+sideBarW(n)/2, y+sideTabH(n)/2, 0)
			require.Equal(t, before, n.Current)
			s.Release(n.X+sideBarW(n)/2, y+sideTabH(n)/2, 0)
			require.Equal(t, i, n.Current)
		})
	}

	n.Select(len(pages))
	require.Equal(t, len(pages)-1, n.Current)
}

func TestSidetabs_Wheel(t *testing.T) {
	rd := rasm.NewRenderer()
	n := overflowSide(rd, 100)
	require.Greater(t, sideExtent(n), n.H)

	bar := &input.Event{X: n.X + 2, Y: n.Y + 30}

	bar.Delta = -1
	require.Equal(t, 1, n.Wheel(bar))
	require.Positive(t, n.Scroll)
	require.Zero(t, n.Current)

	ctrl := &input.Event{X: n.X + 2, Y: n.Y + 30, Mods: input.Ctrl, Delta: -1}
	n.Wheel(ctrl)

	require.Equal(t, 1, n.Current)

	tall := overflowSide(rd, 2000)
	tall.Wheel(bar)
	require.Zero(t, tall.Scroll)
	require.Equal(t, 1, tall.Current) // today's behaviour: the bar cycles tabs
}

func TestSidetabs_Press(t *testing.T) {
	t.Run("Release over chevron", func(t *testing.T) {
		n := rasm.Init(&Sidetabs{Tabs: make([]SideTab, 12)})
		s := coretest.New(n, 200, 140)

		defer s.Close()

		s.Frame()
		rasm.Arrange(n, 0, 0, 200, 140, s.Ctx.RD)
		s.Frame()
		require.True(t, sideOverflow(n))

		y := n.Y + n.H - sideChevronH(n)
		s.Press(n.X+8, y-1, 0)
		require.IsType(t, &button.Button{}, s.Ctx.Grab.Widget())
		s.Motion(n.X+8, y+1, 0)
		n.Arrange(s.Ctx.RD)
		s.Release(n.X+8, y+1, 0)
		require.Zero(t, n.Current)
	})

	rd := rasm.NewRenderer()
	n := overflowSide(rd, 140)
	s := coretest.New(n, 200, 140)

	defer s.Close()

	s.Frame()
	rasm.Arrange(n, 0, 0, 200, 140, s.Ctx.RD)
	s.Frame()
	require.False(t, s.Ctx.Animating())
	s.Click(8, 136, 0)

	goal := n.Scroll
	require.Positive(t, goal)
	s.Frame()

	require.Equal(t, sideTabY(n, 0), sideTabYS(n, 0))
	s.Advance(45 * time.Millisecond)
	s.Frame()

	shown := sideTabY(n, 0) - sideTabYS(n, 0)
	require.Positive(t, shown)
	require.Less(t, shown, goal)

	y := sideTabY(n, 3) - shown + sideTabH(n)/2
	require.NotEqual(t, 3, (y+goal-sideGap(n))/sideTabH(n))
	s.Click(8, y, 0)

	require.Equal(t, 3, n.Current)
	require.Equal(t, shown, n.Scroll)
}

func TestSideBarW(t *testing.T) {
	rd := rasm.NewRenderer()
	n := overflowSide(rd, 100)
	total := sideExtent(n)
	n.SelectTab(11)
	require.Equal(t, total-n.H, n.Scroll)
	requireSideVisible(t, n, 11)
	n.SelectTab(0)
	require.Zero(t, n.Scroll)

	bw := sideBarW(n)
	n.Press(&input.Event{X: n.X + bw/2, Y: n.Y + n.H - 2})
	require.Positive(t, n.Scroll)
	require.Zero(t, n.Current)

	mid := n.Scroll
	n.Press(&input.Event{X: n.X + bw/2, Y: n.Y + 2})
	require.Less(t, n.Scroll, mid)

	n.Scroll = 100000
	n.Arrange(rd)
	require.Equal(t, total-n.H, n.Scroll)

	n.H = 2000
	n.Arrange(rd)
	require.Zero(t, n.Scroll)
}

func fillSentinel(r *gpu.Raster, w, h int) {
	r.FillRect(0, 0, float32(w), float32(h), [4]float32{1, 0, 1, 1})
}

func TestSidetabs_DrawTree(t *testing.T) {
	rd := rasm.NewRenderer()
	r := coretest.Frame(rd, 300, 300)
	fillSentinel(r, 300, 300)

	sentinel := pixel(r, 0, 0)
	n := overflowSide(rd, 100)

	n.X, n.Y = 20, 20
	n.DrawTree(rd)

	for y := n.Y + n.H; y < 300; y++ {
		for x := n.X; x < n.X+sideBarW(n); x++ {
			require.Equal(t, sentinel, pixel(r, x, y), "x=%d y=%d", x, y)
		}
	}
}
