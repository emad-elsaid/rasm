// SPDX-License-Identifier: GPL-3.0-or-later

package tabs

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

func labelNode(s string) *rasm.Base {
	return text.New(s, text.Opt{}).BaseWidget()
}

func TestStrip_Select(t *testing.T) {
	var calls []string

	n := New([]Tab{{Title: "One"}, {Title: "Two"}}, Opt{
		OnChange: func(i int) {
			require.Equal(t, 1, i)

			calls = append(calls, "change")
		},
	})
	root := column.New(column.Opt{}, n)
	s := coretest.New(root, 320, 160)

	defer s.Close()

	s.Ctx.Tap = func(e rasm.Event) {
		if c, ok := e.(rasm.ChangeEvent); ok && c.N == &n.Base {
			require.InDelta(t, 1, c.A, 0)
			require.Same(t, n.Pages()[1], n.CurrentPage())

			calls = append(calls, "tap")
		}
	}

	n.Select(1)
	n.Select(1)
	n.SetCurrent(0)
	require.Equal(t, []string{"tap", "change"}, calls)

	x, w := tabGeom(rasm.RendererOf(n), n, 1)
	s.Click(x+w/2, n.Y+tabH(n)/2, 0)
	require.Equal(t, []string{"tap", "change", "tap", "change"}, calls)
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func TestTabs_SetScrollX(t *testing.T) {
	n := overflowTabs(rasm.NewRenderer(), 150)
	require.Equal(t, -1, n.HoveredIndex())

	n.SetCurrent(1)
	n.SetScrollX(12)
	require.Equal(t, 12, n.ScrollX)
	require.Equal(t, 1, n.Current)
	require.Same(t, n.Pages()[1], n.CurrentPage())
}

func TestTabs_Arrange(t *testing.T) {
	t.Run("add page after first frame", func(t *testing.T) {
		n := New([]Tab{{Title: "A"}}, Opt{})
		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()

		second := labelNode("second")
		n.Add(second)
		n.SetItems([]string{"A", "B"})
		s.Frame()

		x, w := tabGeom(rasm.RendererOf(n), n, 1)

		s.Click(x+w/2, 10, 0)
		s.Frame()
		require.Same(t, second, n.CurrentPage())
		require.Positive(t, second.W)
	})

	t.Run("HiddenLoopSleepsAndResumes", func(t *testing.T) {
		rd := rasm.NewRenderer()
		child := labelNode("animated")
		tabs := New([]Tab{
			{Title: "Still", Page: labelNode("static")},
			{Title: "Loop", Page: column.New(column.Opt{}, child)},
		}, Opt{})
		s := coretest.New(tabs, 320, 120)

		defer s.Close()

		anim.Setter(child.SetHeight).
			From(1).
			To(2).
			Duration(time.Second).
			Ease(anim.Linear).
			Repeat(-1).
			Play(child.AnimationPlayer()).
			Release()
		s.Frame()
		require.False(t, s.Ctx.Animating())

		_, width := tabGeom(rd, tabs, 0)
		s.Click(width+10, 5, 0)
		s.Frame()
		require.True(t, s.Ctx.Animating())

		start := s.Now().Add(16 * time.Millisecond)
		s.Ctx.Playback.Tick(start)
		s.Ctx.Playback.Tick(start.Add(100 * time.Millisecond))

		require.InDelta(t, 1.1, child.HeightUnits, 1e-5)

		s.Click(5, 5, 0)
		s.Frame()
		require.False(t, s.Ctx.Animating())
		s.Click(width+10, 5, 0)
		s.Frame()
		require.True(t, s.Ctx.Animating())
		s.Ctx.Playback.Tick(start.Add(400 * time.Millisecond))

		require.InDelta(t, 1.1, child.HeightUnits, 1e-5)
		s.Ctx.Playback.Tick(start.Add(500 * time.Millisecond))

		require.InDelta(t, 1.2, child.HeightUnits, 1e-5)
	})

	t.Run("TabsSelectAndPages", func(t *testing.T) {
		rd := rasm.NewRenderer()
		tabs := New(nil, Opt{})
		require.NotNil(t, tabs)

		tabs.Items = []string{"One", "Two"}

		p1, p2 := labelNode("page one"), labelNode("page two")
		tabs.Add(p1)
		tabs.Add(p2)

		rasm.Arrange(tabs, 0, 0, 200, 100, rd)

		tabs.Current = 0
		rasm.Natural(tabs, rd)
		tabs.Arrange(rd)
		require.NotZero(t, p1.Visible())
		require.Zero(t, p2.Visible())

		// the second tab starts after the first's text width + 2 units + 2 px
		tx, tw := tabGeom(rd, tabs, 1)
		require.Positive(t, tx)
		tabs.Press(&input.Event{X: tx + tw/2, Y: 5})
		require.Equal(t, 1, tabs.Current)
		tabs.Arrange(rd)
		require.NotZero(t, p2.Visible())
		require.Zero(t, p1.Visible())

		// Ctrl+wheel cycles (delta > 0 goes back)
		tabs.Wheel(&input.Event{Mods: input.Ctrl, Delta: 1})
		require.Equal(t, 0, tabs.Current)
	})

	t.Run("TabsNoOverflowIgnoresOffset", func(t *testing.T) {
		rd := rasm.NewRenderer()
		n := overflowTabs(rd, 3000)

		n.ScrollX = 50
		n.Arrange(rd)
		require.Zero(t, n.ScrollX)

		x, _ := tabGeom(rd, n, 0)
		require.Equal(t, n.X, x)
		require.Zero(t, n.Wheel(&input.Event{Y: n.Y + 2, Delta: -1}))
		require.Zero(t, n.ScrollX)
	})

	t.Run("TabsSelectReveals", func(t *testing.T) {
		rd := rasm.NewRenderer()
		n := overflowTabs(rd, 150)
		total := tabsExtent(rd, n)
		n.SelectTab(len(tabLabels) - 1)
		require.Equal(t, total-n.W, n.ScrollX)
		requireTabVisible(t, rd, n, len(tabLabels)-1)
		n.SelectTab(0)
		require.Zero(t, n.ScrollX)

		n.SelectTab(4)
		requireTabVisible(t, rd, n, 4)
		require.Positive(t, n.ScrollX)

		n.SetCurrent(1)
		n.Arrange(rd)
		requireTabVisible(t, rd, n, 1)
	})

	t.Run("TabsResizeReclamps", func(t *testing.T) {
		rd := rasm.NewRenderer()
		n := overflowTabs(rd, 150)
		total := tabsExtent(rd, n)

		n.ScrollX = total - n.W
		n.W = 400
		n.Arrange(rd)
		require.Equal(t, total-400, n.ScrollX)

		n.W = 3000
		n.Arrange(rd)
		require.Zero(t, n.ScrollX)
	})
}

type grabPage struct {
	rasm.Base
	onForget func()
}

func (*grabPage) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Flags: rasm.ClsInteractive}
}

func (p *grabPage) ForgetDrag(subtree *rasm.Base) {
	if subtree == &p.Base {
		p.onForget()
	}
}

func TestStrip_ArrangePage(t *testing.T) {
	t.Run("grab cleanup resizes earlier sibling", func(t *testing.T) {
		first := labelNode("first")
		page := &grabPage{onForget: func() {
			first.Ctx().Layout()
			first.SetFontScale(2)
		}}
		n := New([]Tab{{Page: rasm.InitBase(page)}, {}}, Opt{})
		s := coretest.New(column.New(column.Opt{}, first, n), 320, 240)

		defer s.Close()

		s.Frame()

		height := first.H

		s.Press(page.X+5, page.Y+5, 0)
		require.Same(t, &page.Base, s.Ctx.Grab)
		require.Nil(t, s.Focus())
		n.Select(1)
		s.Ctx.Layout()
		require.Nil(t, s.Ctx.Grab)
		require.Greater(t, first.H, height)
		require.False(t, s.Ctx.LayoutDirty)
	})

	for want, name := range []string{"grab redirects selection", "grab redirects outer selection"} {
		t.Run(name, func(t *testing.T) {
			page := &grabPage{}
			inner := New([]Tab{{Page: rasm.InitBase(page)}, {}}, Opt{})
			root := inner

			if want == 1 {
				root = New([]Tab{{Page: inner}, {}}, Opt{})
			}

			page.onForget = func() { root.Select(want) }

			s := coretest.New(root, 320, 160)

			defer s.Close()

			s.Frame()
			s.Press(page.X+5, page.Y+5, 0)
			require.Same(t, &page.Base, s.Ctx.Grab)
			inner.Select(1)
			s.Ctx.Layout()
			require.Nil(t, s.Ctx.Grab)
			require.Equal(t, want, root.Current)
			require.True(t, root.CurrentPage().Visible())
			require.False(t, root.Pages()[1-root.Current].Visible())
		})
	}

	for _, tc := range []struct {
		name     string
		switchTo func(*Strip, int)
	}{
		{"Select", (*Strip).Select},
		{"SetCurrent", (*Strip).SetCurrent},
		{"SelectTab", (*Strip).SelectTab},
	} {
		t.Run(tc.name, func(t *testing.T) {
			field := textfield.New("", "A", textfield.Opt{Live: true})
			n := New([]Tab{{Page: field}, {}}, Opt{})
			s := coretest.New(n, 320, 160)

			defer s.Close()

			s.Frame()
			s.Ctx.FocusNode(field)
			require.Same(t, &field.Base, s.Focus())
			tc.switchTo(&n.Strip, 1)
			s.Ctx.Layout()
			s.Key("z", "z", 0)
			require.False(t, field.Visible())
			require.Equal(t, "A", field.Text)
			require.Nil(t, s.Focus())

			field.SetVisible(false)
			n.Select(0)
			s.Frame()
			require.False(t, field.Visible())
			field.SetVisible(true)
			s.Frame()
			require.True(t, field.Visible())
			require.Nil(t, s.Focus())
		})
	}

	t.Run("commit redirects selection", func(t *testing.T) {
		var (
			changes []string
			n       *Tabs
		)

		field := textfield.New("", "A", textfield.Opt{OnChange: func(value string) {
			changes = append(changes, value)

			n.Select(0)
		}})
		page := column.New(column.Opt{}, field)

		n = New([]Tab{{}, {Page: page}, {}}, Opt{Current: 1})

		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(field)
		s.Ctx.IME.Event(rasm.ImeCompositionStart, nil)
		s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Composite: "文"})
		require.True(t, s.Ctx.IME.Composing())
		require.Empty(t, changes)

		n.Select(2)
		s.Frame()
		require.Equal(t, []string{"文"}, changes)
		require.Nil(t, s.Focus())
		require.False(t, s.Ctx.IME.Composing())
		require.Zero(t, n.Current)
		require.True(t, n.Pages()[0].Visible())
		require.False(t, page.Visible())
		require.False(t, n.Pages()[2].Visible())
	})

	t.Run("commit starts another edit on the reselected page", func(t *testing.T) {
		var (
			n *Tabs
			s *coretest.Session
		)

		next := textfield.New("", "B", textfield.Opt{})
		field := textfield.New("", "A", textfield.Opt{OnChange: func(string) {
			n.Select(0)
			s.Ctx.Layout()
			s.Ctx.FocusNode(next)
			s.Key("y", "y", 0)
			require.Same(t, &next.Base, s.Focus())
		}})
		page := column.New(column.Opt{}, field, next)

		n = New([]Tab{{Page: page}, {}}, Opt{})
		s = coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(field)
		s.Key("z", "z", 0)
		n.Select(1)
		s.Ctx.Layout()

		require.Equal(t, "z", field.Text)
		require.True(t, page.Visible())
		require.Same(t, &next.Base, s.Focus())
		require.NotNil(t, next.Edit)
		require.Equal(t, "y", next.Edit.Text)
	})

	t.Run("commit removes and reuses pages", func(t *testing.T) {
		var n *Tabs

		reused := labelNode("reused")
		removed := labelNode("removed")
		other := column.New(column.Opt{})
		field := textfield.New("", "A", textfield.Opt{OnChange: func(string) {
			n.Remove(removed)
			other.Add(reused)
		}})

		n = New([]Tab{{Page: field}, {Page: other}, {Page: removed}, {Page: reused}}, Opt{})

		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(field)
		s.Key("z", "z", 0)
		n.Select(1)
		s.Frame()

		require.Equal(t, "z", field.Text)
		require.Len(t, n.Pages(), 2)
		require.Same(t, other, n.Page())
		require.True(t, reused.Visible())
		require.Positive(t, reused.W)
		require.True(t, n.caption.Visible())
	})

	t.Run("commit moves an earlier page", func(t *testing.T) {
		var n *Tabs

		a, b := labelNode("A"), labelNode("B")
		field := textfield.New("", "A", textfield.Opt{OnChange: func(string) {
			n.Move(a, 1)
		}})

		n = New([]Tab{{Page: a}, {Page: b}, {Page: field}}, Opt{Current: 2})

		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(field)
		s.Key("z", "z", 0)
		n.Select(1)
		s.Ctx.Layout()
		require.Same(t, a, n.Pages()[1])
		require.True(t, n.CurrentPage().Visible())
		require.NotEqual(t, a.Visible(), b.Visible())
	})

	t.Run("commit focuses a page moved into the selected slot", func(t *testing.T) {
		var n *Tabs

		next := textfield.New("", "B", textfield.Opt{})
		field := textfield.New("", "A", textfield.Opt{OnChange: func(string) {
			n.Move(next, 1)
			n.Ctx().Layout()
			n.Ctx().FocusNode(next)
			require.Same(t, &next.Base, n.Ctx().Focus)
		}})

		n = New([]Tab{{Page: field}, {}, {Page: next}}, Opt{})

		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(field)
		s.Key("z", "z", 0)
		n.Select(1)
		s.Ctx.Layout()
		require.Same(t, next, n.Page())
		require.True(t, next.Visible())
		require.Same(t, &next.Base, s.Focus())
	})

	t.Run("nested commit redirects outer strip", func(t *testing.T) {
		var outer *Tabs

		field := textfield.New("", "A", textfield.Opt{OnChange: func(string) {
			outer.Select(1)
		}})
		inner := New([]Tab{{Page: field}, {}}, Opt{})

		outer = New([]Tab{{Page: inner}, {}}, Opt{})

		s := coretest.New(outer, 320, 160)

		defer s.Close()

		s.Frame()
		s.Ctx.FocusNode(field)
		s.Key("z", "z", 0)
		inner.Select(1)
		s.Ctx.Layout()
		require.False(t, inner.Visible())
		require.True(t, outer.Pages()[1].Visible())
	})

	for i, name := range []string{"commit resizes earlier sibling", "layout-invisible field commits and resizes earlier sibling"} {
		t.Run(name, func(t *testing.T) {
			first := labelNode("first")
			field := textfield.New("", "A", textfield.Opt{OnChange: func(string) {
				first.SetFontScale(2)
			}})
			n := New([]Tab{{Page: field}, {}}, Opt{})
			s := coretest.New(column.New(column.Opt{}, first, n), 320, 240)

			defer s.Close()

			s.Frame()

			height := first.H

			s.Ctx.FocusNode(field)
			s.Key("z", "z", 0)
			field.SetLayoutVisible(i == 0)
			require.Same(t, &field.Base, s.Focus())
			n.Select(1)
			s.Ctx.Layout()
			require.Nil(t, s.Focus())
			require.Equal(t, "z", field.Text)
			require.Greater(t, first.H, height)
		})
	}

	t.Run("cancel touch selection", func(t *testing.T) {
		field := textfield.New("", "one two", textfield.Opt{Live: true})
		page := column.New(column.Opt{Padding: 70}, field)
		n := New([]Tab{{Page: page}, {}}, Opt{})
		s := coretest.New(n, 400, 300)

		defer s.Close()

		s.Ctx.FocusNode(field)
		require.True(t, s.Ctx.ShowTouchOverlay())
		s.Frame()

		x, y := float32(20), float32(field.Y-30)
		s.Touch(1, input.TouchDown, x, y, 0)

		hit := s.Ctx.Grab
		require.True(t, hit.IsWithin(&field.Base))
		n.Select(1)
		s.Frame()
		require.Nil(t, hit.Ctx())
		s.Touch(1, input.TouchUp, x, y, 0)
		require.Empty(t, s.Clipboard())
		require.Equal(t, "one two", field.Text)
	})
}

func TestTabs_Measure(t *testing.T) {
	rd := rasm.NewRenderer()
	tabs := New(nil, Opt{})

	tabs.Items = []string{"A", "BB"}

	page := labelNode("wide page")
	tabs.Add(page)

	w, h := rasm.Natural(tabs, rd)
	pw, ph := rasm.Natural(page, rd)
	require.InDelta(t, 1.25*rd.LayoutUnit()+ph, h, 0)
	require.GreaterOrEqual(t, w, pw)

	var tabsW float32

	for _, s := range tabs.Items {
		tabsW += rd.TextWidth(s, false) + 2*rd.LayoutUnit() + 2
	}

	require.GreaterOrEqual(t, w, tabsW)
}

func a11yRig() (*rasm.Context, *rasm.Base) {
	root := column.New(column.Opt{}).BaseWidget()
	ctx := rasm.NewContext(root)
	a11y.Install(ctx)

	ctx.WinW, ctx.WinH = 400, 300
	ctx.Host = rasm.HostFuncs{RequestFunc: func() {}}

	return ctx, root
}

func a11yByRole(t *testing.T, nodes []a11y.Node, role uint16) (int, a11y.Node) {
	t.Helper()

	for i, n := range nodes {
		if n.Role == role {
			return i, n
		}
	}

	t.Fatalf("no accessibility node with role %d", role)

	return -1, a11y.Node{}
}

func a11yByName(t *testing.T, nodes []a11y.Node, name string) a11y.Node {
	t.Helper()

	for _, n := range nodes {
		if n.Name == name {
			return n
		}
	}

	t.Fatalf("no accessibility node named %q", name)

	return a11y.Node{}
}

func TestTabH(t *testing.T) {
	rd := rasm.NewRenderer()
	ctx, root := a11yRig()
	tabs := New(nil, Opt{})

	tabs.Items = []string{"One", "Two"}
	tabs.X, tabs.Y, tabs.W, tabs.H = 10, 10, 200, 100

	page1, page2 := column.New(column.Opt{}).BaseWidget(), column.New(column.Opt{}).BaseWidget()

	l1, l2 := labelNode("Page1"), labelNode("Page2")
	page1.Add(l1)
	page2.Add(l2)
	page2.SetLayoutVisible(false)
	tabs.Add(page1)
	tabs.Add(page2)
	root.Add(tabs)

	nodes, _ := a11y.Tree(ctx, "")
	tli, _ := a11yByRole(t, nodes, a11y.RoleTabList)

	for i, name := range tabs.Items {
		tx, tw := tabGeom(rd, tabs, i)
		item := a11yByName(t, nodes, name)
		require.Equal(t, uint16(a11y.RoleTab), item.Role)
		require.NotZero(t, item.Flags&a11y.Selectable)
		require.Equal(t, tli, int(item.Parent))
		require.InDelta(t, float32(tx), item.X, 0)
		require.InDelta(t, float32(tabs.Y), item.Y, 0)
		require.InDelta(t, float32(tw), item.W, 0)
		require.InDelta(t, float32(tabH(tabs)), item.H, 0)

		if i == tabs.Current {
			require.NotZero(t, item.Flags&a11y.Selected)
		} else {
			require.Zero(t, item.Flags&a11y.Selected)
		}
	}

	a11yByName(t, nodes, "Page1")

	for _, n := range nodes {
		require.NotEqual(t, "Page2", n.Name)
	}

	two := a11yByName(t, nodes, "Two")
	require.True(t, a11y.Action(ctx, &a11y.Request{ID: two.ID, Action: a11y.Click}))
	require.Equal(t, 1, tabs.Current)
}

// shared: tab scenarios use a fixed sequence of labels to compare overflow.
var tabLabels = []string{"Alpha", "Bravo", "Charlie", "Delta", "Echo", "Foxtrot", "Golf", "Hotel"}

func overflowTabs(rd *rasm.Renderer, w int) *Tabs {
	t := New(nil, Opt{})

	t.Items = append([]string(nil), tabLabels...)
	for range tabLabels {
		t.Add(labelNode("page"))
	}

	rasm.Arrange(t, 10, 20, float32(w), 120, rd)

	return t
}

// tabsExtent is the strip's full width, read at offset zero.
func tabsExtent(rd *rasm.Renderer, t *Tabs) int {
	off := t.ScrollX

	t.ScrollX = 0

	x, w := tabGeom(rd, t, len(t.Items)-1)

	t.ScrollX = off

	return x + w - t.X
}

func requireTabVisible(t *testing.T, rd *rasm.Renderer, n *Tabs, i int) {
	t.Helper()

	x, w := tabGeom(rd, n, i)
	require.GreaterOrEqual(t, x, n.X)
	require.LessOrEqual(t, x+w, n.X+n.W)
}

func TestTabsTabAt(t *testing.T) {
	rd := rasm.NewRenderer()
	n := overflowTabs(rd, 150)
	total := tabsExtent(rd, n)
	require.Greater(t, total, n.W)

	x0, _ := tabGeom(rd, n, 1)

	n.ScrollX = 40

	x1, w1 := tabGeom(rd, n, 1)
	require.Equal(t, x0-40, x1)
	require.Equal(t, 1, tabsTabAt(rd, n, x1+w1/2, n.Y+5))

	n.ScrollX = 100000
	n.Arrange(rd)
	require.Equal(t, total-n.W, n.ScrollX)
	require.Equal(t, -1, tabsTabAt(rd, n, n.X-3, n.Y+5))
}

func TestTabs_Wheel(t *testing.T) {
	t.Run("TabsWheelScrollsOnlyWhenOverflowing", func(t *testing.T) {
		rd := rasm.NewRenderer()
		n := overflowTabs(rd, 150)
		in := n.Y + 2
		require.Equal(t, 1, n.Wheel(&input.Event{Y: in, Delta: -1}))
		require.Positive(t, n.ScrollX)

		up := n.ScrollX
		require.Equal(t, 1, n.Wheel(&input.Event{Y: in, Delta: 1}))
		require.Less(t, n.ScrollX, up)

		n.ScrollX = 0
		n.Wheel(&input.Event{Y: in, WheelY: -30})

		require.Equal(t, 30, n.ScrollX)
		require.Zero(t, n.Wheel(&input.Event{Y: n.Y + tabH(n) + 5, Delta: -1}))

		wide := overflowTabs(rd, 3000)
		require.Zero(t, wide.Wheel(&input.Event{Y: in, Delta: -1}))
	})

	t.Run("TabsCtrlWheelStillCycles", func(t *testing.T) {
		rd := rasm.NewRenderer()
		n := overflowTabs(rd, 150)
		require.Equal(t, 1, n.Wheel(&input.Event{Y: n.Y + 2, Mods: input.Ctrl, Delta: -1}))
		require.Equal(t, 1, n.Current)
		require.Equal(t, 1, n.Wheel(&input.Event{Y: n.Y + 2, Mods: input.Ctrl, Delta: 1}))
		require.Equal(t, 0, n.Current)
	})
}

func TestTabGeom(t *testing.T) {
	rd := rasm.NewRenderer()
	n := overflowTabs(rd, 150)
	tx, tw := tabGeom(rd, n, 3)

	n.ScrollX = tx - n.X - tw/2 // half off the left edge
	tx, tw = tabGeom(rd, n, 3)
	n.Press(&input.Event{X: tx + tw - 3, Y: n.Y + 5})
	require.Equal(t, 3, n.Current)

	x, _ := tabGeom(rd, n, 3)
	require.GreaterOrEqual(t, x, n.X+tabH(n))
	requireTabVisible(t, rd, n, 3)
}

func TestTabs_Press(t *testing.T) {
	t.Run("SelectSecondPage", func(t *testing.T) {
		pageA, pageB := column.New(column.Opt{}), column.New(column.Opt{})
		pageA.Add(text.New("A", text.Opt{}))
		pageB.Add(text.New("B", text.Opt{}))

		changed := -1
		tabsWidget := New([]Tab{{Title: "One", Page: pageA}, {Title: "Two", Page: pageB}},
			Opt{Current: 0, OnChange: func(i int) { changed = i }})

		require.Equal(t, "tabs", tabsWidget.Type())
		require.Equal(t, []string{"One", "Two"}, tabsWidget.Titles())
		require.Equal(t, []*rasm.Base{&pageA.Base, &pageB.Base}, tabsWidget.Pages())
		require.Equal(t, 0, tabsWidget.Current)

		root := column.New(column.Opt{}, tabsWidget)
		s := coretest.New(root, 400, 300)

		defer s.Close()

		s.Ctx.SetAnimations(false)

		x, width := tabGeom(s.Ctx.RD, tabsWidget, 1)
		s.Click(x+width/2, tabsWidget.Y+3, 0)
		require.Equal(t, 1, changed)
		require.Equal(t, 1, tabsWidget.Current)

		tabsWidget.SetCurrent(0)
		require.Equal(t, 0, tabsWidget.Current)
	})

	t.Run("page from displayed position and interrupt with wheel", func(t *testing.T) {
		rd := rasm.NewRenderer()
		n := overflowTabs(rd, 190)
		s := coretest.New(n, 190, 120)

		defer s.Close()

		s.Frame()
		require.False(t, s.Ctx.Animating())
		s.Click(n.W-4, 10, 0)

		goal := n.ScrollX
		require.Positive(t, goal)
		s.Frame()

		x, _ := tabGeom(rd, n, 0)

		require.Zero(t, x)

		frame := rasm.RendererOf(n)
		frame.ClipReset(400, 120)
		frame.ClipPush(300, 0, 80, 80)
		rasm.DrawTree(n, frame)
		frame.ClipPop()
		s.Advance(60 * time.Millisecond)
		s.Frame()

		x, _ = tabGeom(rd, n, 0)

		require.Positive(t, -x)
		require.Less(t, -x, goal)
		s.Click(5, 10, 0)
		s.Frame()

		reverse, _ := tabGeom(rd, n, 0)
		require.Equal(t, x, reverse)
		s.Advance(60 * time.Millisecond)
		s.Frame()

		back, _ := tabGeom(rd, n, 0)

		require.Greater(t, back, x)
		n.Wheel(&input.Event{Y: 10, WheelY: -9})
		s.Frame()
		require.Equal(t, 9-back, n.ScrollX)

		x, _ = tabGeom(rd, n, 0)
		require.Equal(t, -n.ScrollX, x)
		s.Advance(time.Second)
		s.Frame()
		require.False(t, s.Ctx.Animating())
	})

	rd := rasm.NewRenderer()
	n := overflowTabs(rd, 150)
	total := tabsExtent(rd, n)
	cw := tabH(n)

	n.Current = 2
	n.Press(&input.Event{X: n.X + 2, Y: n.Y + 5}) // no left chevron at the start
	require.Equal(t, 0, n.Current)
	n.Press(&input.Event{X: n.X + n.W - cw/2, Y: n.Y + 5})
	require.Positive(t, n.ScrollX)
	require.Equal(t, 0, n.Current)

	mid := n.ScrollX
	require.Equal(t, 1, n.PointerMove(&input.Event{X: n.X + cw/2, Y: n.Y + 5}))
	n.Press(&input.Event{X: n.X + cw/2, Y: n.Y + 5})
	require.Less(t, n.ScrollX, mid)
	require.Equal(t, 0, n.Current)

	for range 20 {
		n.Press(&input.Event{X: n.X + n.W - cw/2, Y: n.Y + 5})
	}

	require.Equal(t, total-n.W, n.ScrollX)
	n.Press(&input.Event{X: n.X + n.W - 2, Y: n.Y + 5}) // no right chevron at the end
	require.Equal(t, len(tabLabels)-1, n.Current)
}

func fillSentinel(r *gpu.Raster, w, h int) {
	r.FillRect(0, 0, float32(w), float32(h), [4]float32{1, 0, 1, 1})
}

func TestTabs_Draw(t *testing.T) {
	t.Run("selection glides across the intermediate tab", func(t *testing.T) {
		rd := rasm.NewRenderer()
		n := New([]Tab{{Title: "One"}, {Title: "Two"}, {Title: "Six"}}, Opt{})
		s := coretest.New(n, 400, 100)

		defer s.Close()

		before := s.Frame()
		x, w := tabGeom(rd, n, 1)
		tx, _ := tabGeom(rd, n, 2)
		y := tabH(n) - 4
		rest := pixel(before, x+w/2, y)
		active := pixel(before, x/2, y)
		require.NotEqual(t, rest, active)
		s.Click(tx+5, 10, 0)
		require.Equal(t, 2, n.Current)

		s.Frame()
		s.Advance(55 * time.Millisecond)

		mid := s.Frame()
		require.Equal(t, active, pixel(mid, x+w/2, y))

		s.Advance(125 * time.Millisecond)

		end := s.Frame()
		require.Equal(t, rest, pixel(end, x+w/2, y))
		require.False(t, s.Ctx.Animating())
	})

	t.Run("TabsDrawClipsToNodeRect", func(t *testing.T) {
		rd := rasm.NewRenderer()
		r := coretest.Frame(rd, 500, 100)
		fillSentinel(r, 500, 100)

		sentinel := pixel(r, 0, 0)
		n := overflowTabs(rd, 150)

		rasm.Arrange(n, 100, 10, float32(n.W), 120, rd)
		n.Draw(rd)

		th := tabH(n)
		for y := n.Y + 2; y < n.Y+th; y++ {
			for x := range 500 {
				if x < n.X || x >= n.X+n.W {
					require.Equal(t, sentinel, pixel(r, x, y), "x=%d y=%d", x, y)
				}
			}
		}
	})

	t.Run("TabsDrawChevronsOnlyWhenScrollable", func(t *testing.T) {
		rd := rasm.NewRenderer()
		n := overflowTabs(rd, 150)
		cw, y := tabH(n), 10+tabH(n)/2
		draw := func(w, off int) (left, right uint32) {
			r := coretest.Frame(rd, 500, 100)
			overflow := overflowTabs(rd, w)

			rasm.Arrange(overflow, 100, 10, float32(w), 120, rd)

			overflow.ScrollX = off
			overflow.Draw(rd)

			return pixel(r, overflow.X+cw/2, y), pixel(r, overflow.X+overflow.W-cw/2, y)
		}
		wideL, wideR := draw(3000, 0)
		l0, r0 := draw(150, 0)
		require.Equal(t, wideL, l0, "no left chevron at the start")
		require.NotEqual(t, wideR, r0, "right chevron at the start")

		n = overflowTabs(rd, 150)

		total := tabsExtent(rd, n)

		lm, rm := draw(150, 40)
		require.NotEqual(t, wideL, lm)
		require.NotEqual(t, wideR, rm)

		le, rEnd := draw(150, total-150)
		require.NotEqual(t, wideL, le, "left chevron at the end")
		require.NotEqual(t, r0, rEnd, "right chevron hidden at the end")
	})
}

func TestNew(t *testing.T) {
	t.Run("TabsAccessors", func(t *testing.T) {
		current := -1
		a, b := column.New(column.Opt{}), column.New(column.Opt{})
		tabs := New([]Tab{{Title: "One", Page: a}, {Title: "Two", Page: b}},
			Opt{Current: 0, OnChange: func(i int) { current = i }})
		require.Equal(t, 0, tabs.Current)
		require.Equal(t, []string{"One", "Two"}, tabs.Titles())

		tabs.Select(1)
		require.Equal(t, 1, tabs.Current)
		require.Equal(t, 1, current)
		tabs.Select(1) // unchanged: no callback
		require.Equal(t, 1, current)
		tabs.Select(5) // out of range
		require.Equal(t, 1, tabs.Current)
		require.Equal(t, 1, current)
	})
}
