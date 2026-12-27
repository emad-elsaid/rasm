// SPDX-License-Identifier: GPL-3.0-or-later

package sidetabs

import (
	"slices"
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
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func overflowSide(rd *rasm.Renderer, h int) *Sidetabs {
	n := New(make([]SideTab, 12), Opt{})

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

func TestNew(t *testing.T) {
	t.Run("GroupedPages", func(t *testing.T) {
		st := New([]SideTab{
			{Icon: icons.ObjectData(), Title: "Object", Page: column.New(column.Opt{})},
			{Icon: icons.Modifier(), Title: "Modifiers", Page: column.New(column.Opt{}), Group: true},
		}, Opt{})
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
			page := text.New("second", text.Opt{})

			var tabsWidget interface {
				rasm.Widget
				Select(index int)
				Page() rasm.Widget
			}

			if side {
				tabsWidget = New([]SideTab{{Page: missing}, {Page: page}}, Opt{})
			} else {
				tabsWidget = tabs.New([]tabs.Tab{{Page: missing}, {Page: page}}, tabs.Opt{})
			}

			var source rasm.Widget

			rasm.On(tabsWidget, rasm.Handlers{Change: func(w rasm.Widget) { source = w }})
			tabsWidget.Select(1)
			require.Same(t, tabsWidget, source)
			require.Same(t, page, tabsWidget.Page())
		}
	})

	n := New(nil, Opt{})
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

type cleanupPopup struct {
	rasm.Base
	close func()
}

func (p *cleanupPopup) Destroy() {
	p.close()
}

type externalGrab struct {
	rasm.Base
	forget func(*rasm.Base)
}

func (*externalGrab) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Flags: rasm.ClsInteractive}
}

func (g *externalGrab) ForgetDrag(page *rasm.Base) {
	g.forget(page)
}

func grabStrip(side bool, first, last rasm.Widget) (*tabs.Strip, *rasm.Base) {
	if side {
		n := New([]SideTab{{Page: first}, {}, {Page: last}}, Opt{})

		return &n.Strip, &n.Base
	}

	n := tabs.New([]tabs.Tab{{Page: first}, {}, {Page: last}}, tabs.Opt{})

	return &n.Strip, &n.Base
}

func TestSidetabs_Arrange(t *testing.T) {
	for _, tc := range []struct {
		name   string
		side   bool
		target int
	}{
		{"tabs popup reselects the departing page", false, 0},
		{"sidetabs popup reselects the departing page", true, 0},
		{"tabs popup redirects to another page", false, 2},
		{"sidetabs popup redirects to another page", true, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			strip, owner := grabStrip(tc.side, nil, nil)
			s := coretest.New(owner, 320, 160)

			defer s.Close()

			s.Frame()

			page := strip.Pages()[tc.target]
			field := textfield.New("", "", textfield.Opt{})
			popup := &cleanupPopup{close: func() {
				strip.Select(tc.target)
				s.Ctx.Layout()
				s.Ctx.Popups.Open(field, page, nil)
				s.Ctx.FocusNode(field)
				require.Same(t, &field.Base, s.Focus())
			}}
			s.Ctx.Popups.Open(rasm.InitBase(popup), strip.CurrentPage(), nil)
			strip.Select(1)
			s.Ctx.Layout()

			require.True(t, page.Visible())
			require.Same(t, &field.Base, s.Ctx.Popups.At(0))
			require.Same(t, &field.Base, s.Focus())
			s.Key("y", "y", 0)
			require.Equal(t, "y", field.Edit.Text)
		})
	}

	for _, name := range []string{"tabs", "sidetabs"} {
		t.Run(name+" external grab reselects the departing page", func(t *testing.T) {
			field := textfield.New("", "A", textfield.Opt{})
			grab := &externalGrab{}
			rasm.InitBase(grab)

			strip, owner := grabStrip(name == "sidetabs", field, nil)
			s := coretest.New(column.New(column.Opt{}, grab, owner), 320, 320)

			defer s.Close()

			calls := 0

			grab.forget = func(page *rasm.Base) {
				if page != &field.Base {
					return
				}

				calls++
				require.Equal(t, 1, calls)
				strip.Select(0)
				s.Ctx.Layout()
				s.Ctx.FocusNode(field)
				s.Key("y", "y", 0)
				require.Same(t, &field.Base, s.Focus())
			}

			s.Frame()
			s.Press(grab.X+5, grab.Y+5, 0)
			require.Same(t, &grab.Base, s.Ctx.Grab)
			strip.Select(1)
			s.Ctx.Layout()

			require.Equal(t, 1, calls)
			require.True(t, field.Visible())
			require.Same(t, &field.Base, s.Focus())
			require.NotNil(t, field.Edit)
			require.Equal(t, "y", field.Edit.Text)
			require.False(t, s.Ctx.LayoutDirty)
		})
	}

	for _, tc := range []struct {
		name  string
		side  bool
		focus bool
	}{
		{"tabs", false, false},
		{"sidetabs", true, false},
		{"tabs with focus", false, true},
		{"sidetabs with focus", true, true},
	} {
		t.Run(tc.name+" external grab reorders pages", func(t *testing.T) {
			first := text.New("first", text.Opt{})
			next := textfield.New("", "B", textfield.Opt{})
			grab := &externalGrab{}
			rasm.InitBase(grab)

			strip, owner := grabStrip(tc.side, nil, next)
			old := strip.CurrentPage()
			forgotNext := false

			grab.forget = func(page *rasm.Base) {
				if page == &next.Base {
					forgotNext = true
				}

				if page == old {
					owner.Move(next, 1)
					owner.Ctx().Layout()

					if tc.focus {
						owner.Ctx().FocusNode(next)
						require.Same(t, &next.Base, owner.Ctx().Focus)
					}

					first.SetFontScale(2)
				}
			}

			s := coretest.New(column.New(column.Opt{}, first, grab, owner), 320, 320)

			defer s.Close()

			s.Frame()

			height := first.H

			s.Press(grab.X+5, grab.Y+5, 0)
			require.Same(t, &grab.Base, s.Ctx.Grab)
			strip.Select(1)
			s.Ctx.Layout()
			require.False(t, forgotNext)
			require.Same(t, &next.Base, strip.CurrentPage())
			require.True(t, next.Visible())

			if tc.focus {
				require.Same(t, &next.Base, s.Focus())
			}

			require.Greater(t, first.H, height)
			require.Same(t, &grab.Base, s.Ctx.Grab)
			require.False(t, s.Ctx.LayoutDirty)
		})
	}

	t.Run("popup cleanup excludes departing button", func(t *testing.T) {
		n := New(make([]SideTab, 2), Opt{})
		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()

		popup := &cleanupPopup{close: func() { n.Select(len(n.Pages()) - 1) }}
		s.Ctx.Popups.Open(rasm.InitBase(popup), n.buttons[0], nil)
		n.Remove(n.buttons[0])
		s.Ctx.Layout()
		require.Equal(t, 1, n.Current)
		require.True(t, n.CurrentPage().Visible())
	})

	t.Run("popup cleanup reorders pages", func(t *testing.T) {
		n := New(make([]SideTab, 3), Opt{Current: 2})
		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()

		a, b := n.Pages()[0], n.Pages()[1]
		popup := &cleanupPopup{close: func() { n.Move(a, 1) }}
		s.Ctx.Popups.Open(rasm.InitBase(popup), n.CurrentPage(), nil)
		n.Select(1)
		s.Ctx.Layout()
		require.Same(t, a, n.Pages()[1])
		require.True(t, n.CurrentPage().Visible())
		require.NotEqual(t, a.Visible(), b.Visible())
	})

	t.Run("moving controls never creates pages", func(t *testing.T) {
		n := New(make([]SideTab, 3), Opt{})
		pages := slices.Clone(n.Pages())
		require.True(t, n.Move(n.buttons[0], -1))
		require.Equal(t, pages, n.Pages())
		require.True(t, n.Move(n.buttons[1], 0))
		require.True(t, n.Move(n.buttons[2], 2))
		require.Equal(t, pages, n.Pages())

		n.Remove(pages[1])
		require.True(t, n.AddAt(pages[1], 2))
		require.Equal(t, pages, n.Pages())
		n.Select(3)
		require.Zero(t, n.Current)

		s := coretest.New(n, 320, 160)

		defer s.Close()

		n.Select(2)
		s.Frame()
		require.Same(t, pages[2], n.CurrentPage())
		require.Positive(t, pages[2].W)

		for _, b := range n.buttons {
			require.True(t, b.Visible())
		}
	})

	t.Run("replace page after layout", func(t *testing.T) {
		old := text.New("old", text.Opt{})
		last := text.New("last", text.Opt{})
		n := New([]SideTab{{Page: old}, {Page: last}}, Opt{})
		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()
		n.Remove(old)
		require.Equal(t, []*rasm.Base{&last.Base}, n.Pages())

		replacement := text.New("replacement", text.Opt{})
		require.True(t, n.AddAt(replacement, 0))
		n.Select(1)
		s.Frame()
		require.Same(t, last, n.Page())
		require.True(t, last.Visible())
		require.False(t, replacement.Visible())

		other := New(nil, Opt{})
		require.True(t, other.Add(replacement))
		require.Equal(t, []*rasm.Base{&last.Base}, n.Pages())
		require.True(t, n.AddAt(replacement, 0))
		require.Same(t, last, n.Page())
	})

	t.Run("remove page and control before first layout", func(t *testing.T) {
		page := text.New("kept", text.Opt{})
		removed := text.New("removed", text.Opt{})
		next := text.New("next", text.Opt{})
		n := New([]SideTab{{Page: page}, {Page: removed}, {Page: next}}, Opt{})
		n.Remove(removed)
		require.Equal(t, []*rasm.Base{&page.Base, &next.Base}, n.Pages())

		button := n.buttons[0]
		n.Remove(button)
		require.Equal(t, []*rasm.Base{&page.Base, &next.Base}, n.Pages())
		require.NotContains(t, n.buttons, button)

		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()
		require.Positive(t, page.W)
		require.Zero(t, button.W)
		require.True(t, n.buttons[0].Visible())
		s.Click(8, sideTabY(n, 1)+sideTabH(n)/2, 0)
		require.Same(t, next, n.Page())
	})

	t.Run("commit removes a page before the buttons", func(t *testing.T) {
		var n *Sidetabs

		removed := text.New("removed", text.Opt{})
		field := textfield.New("", "A", textfield.Opt{OnChange: func(string) {
			n.Remove(removed)
		}})

		n = New([]SideTab{{Page: field}, {}, {Page: removed}}, Opt{})

		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(field)
		s.Key("z", "z", 0)
		n.Select(1)
		s.Frame()
		require.Len(t, n.Pages(), 2)
		require.True(t, n.buttons[0].Visible())
	})

	field := textfield.New("", "A", textfield.Opt{Live: true})
	n := New([]SideTab{{Page: field}, {}}, Opt{})
	s := coretest.New(n, 320, 160)

	defer s.Close()

	s.Frame()
	s.Press(field.X+5, field.Y+5, 0)
	require.Same(t, &field.Base, s.Ctx.Grab)
	s.Ctx.Popups.Open(text.New("popup", text.Opt{}), field, nil)
	require.Equal(t, 1, s.Ctx.Popups.Len())

	n.Select(1)
	s.Frame()
	require.Nil(t, s.Ctx.Grab)
	require.Nil(t, s.Focus())
	require.Zero(t, s.Ctx.Popups.Len())
	s.Release(field.X+5, field.Y+5, 0)
	require.Nil(t, s.Focus())
}

func TestSidetabs_Hit(t *testing.T) {
	pages := []SideTab{
		{Title: "Code review", Icon: icons.Text()},
		{Title: "Activity", Icon: icons.Console()},
		{Title: "Viewport", Icon: icons.ShadingRendered(), Group: true},
	}
	n := New(pages, Opt{})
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
			require.IsType(t, &button.Button{}, s.Ctx.Hover.Widget)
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
		n := New(make([]SideTab, 12), Opt{})
		s := coretest.New(n, 200, 140)

		defer s.Close()

		s.Frame()
		rasm.Arrange(n, 0, 0, 200, 140, s.Ctx.RD)
		s.Frame()
		require.True(t, sideOverflow(n))

		y := n.Y + n.H - sideChevronH(n)
		s.Press(n.X+8, y-1, 0)
		require.IsType(t, &button.Button{}, s.Ctx.Grab.Widget)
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
