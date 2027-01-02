// SPDX-License-Identifier: GPL-3.0-or-later

package tabs

import (
	"image/color"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

type grabPage struct {
	rasm.Base

	onForget func()
}

type touchPage struct {
	rasm.Base

	layer rasm.Widget
}

type resizeLayer struct {
	rasm.Base

	first *rasm.Base
}

type movingParent struct {
	rasm.Base
	rasm.Container

	move func()
}

// shared: tab scenarios use a fixed sequence of labels to compare overflow.
var tabLabels = []string{"Alpha", "Bravo", "Charlie", "Delta", "Echo", "Foxtrot", "Golf", "Hotel"}

func TestStrip_Select(t *testing.T) {
	var calls []string

	n := rasm.Init(&Tabs{
		Tabs: []Tab{{Title: "One"}, {Title: "Two"}},
		OnChange: func(i int) {
			require.Equal(t, 1, i)

			calls = append(calls, "change")
		},
	})
	root := rasm.Init(&column.Column{Content: []rasm.Widget{n}})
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

func TestTabs_SetScrollX(t *testing.T) {
	n := overflowTabs(rasm.NewRenderer(), 150)
	require.Equal(t, -1, n.HoveredIndex())

	n.SetCurrent(1)
	n.SetScrollX(12)
	require.Equal(t, 12, n.ScrollX)
	require.Equal(t, 1, n.Current)
	require.Same(t, n.Pages()[1], n.CurrentPage())
}

func TestTabs_Placed(t *testing.T) {
	t.Run("a borrowed page does not select its neighbor", func(t *testing.T) {
		first, second := labelNode("First"), labelNode("Second")
		n := rasm.Init(&Tabs{Tabs: []Tab{{Page: first}, {Page: second}}})
		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()
		s.Ctx.Popups.Open(rasm.Init(&popoverpanel.PopoverPanel{Owner: &n.Base, Body: first}), n, nil)
		s.Frame()
		require.Same(t, s.Ctx.Popups.At(0), first.Parent())
		require.Nil(t, n.CurrentPage())
		require.False(t, second.Visible())
		require.Equal(t, []*rasm.Base{first, second}, n.Pages())

		n.Select(1)
		s.Frame()
		require.Same(t, second, n.CurrentPage())
		require.True(t, second.Visible())

		s.Ctx.Popups.CloseAll()
		s.Frame()
		require.False(t, first.Visible())
		require.Same(t, second, n.CurrentPage())
	})

	t.Run("add page after first frame", func(t *testing.T) {
		n := rasm.Init(&Tabs{Tabs: []Tab{{Title: "A"}}})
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
		tabs := rasm.Init(&Tabs{
			Tabs: []Tab{
				{Title: "Still", Page: labelNode("static")},
				{Title: "Loop", Page: rasm.Init(&column.Column{Content: []rasm.Widget{child}})},
			},
		})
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
		tabs := rasm.Init(&Tabs{})
		require.NotNil(t, tabs)

		tabs.Items = []string{"One", "Two"}

		p1, p2 := labelNode("page one"), labelNode("page two")
		tabs.Add(p1)
		tabs.Add(p2)

		rasm.Arrange(tabs, 0, 0, 200, 100, rd)

		tabs.Current = 0
		rasm.Natural(tabs, rd)
		tabs.Placed(rd)
		require.NotZero(t, p1.Visible())
		require.Zero(t, p2.Visible())

		// the second tab starts after the first's text width + 2 units + 2 px
		tx, tw := tabGeom(rd, tabs, 1)
		require.Positive(t, tx)
		tabs.Press(&input.Event{X: tx + tw/2, Y: 5})
		require.Equal(t, 1, tabs.Current)
		tabs.Placed(rd)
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
		n.Placed(rd)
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
		n.Placed(rd)
		requireTabVisible(t, rd, n, 1)
	})

	t.Run("TabsResizeReclamps", func(t *testing.T) {
		rd := rasm.NewRenderer()
		n := overflowTabs(rd, 150)
		total := tabsExtent(rd, n)

		n.ScrollX = total - n.W
		n.W = 400
		n.Placed(rd)
		require.Equal(t, total-400, n.ScrollX)

		n.W = 3000
		n.Placed(rd)
		require.Zero(t, n.ScrollX)
	})
}

func TestStrip_ArrangePage(t *testing.T) {
	t.Run("touch cleanup resizes earlier sibling after focus clears", func(t *testing.T) {
		first := labelNode("first")
		page := &touchPage{layer: rasm.InitBase(&resizeLayer{first: first})}
		n := rasm.Init(&Tabs{Tabs: []Tab{{Page: rasm.InitBase(page)}, {}}})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{first, n}}), 320, 240)

		defer s.Close()

		s.Frame()

		height := first.H

		require.True(t, s.Ctx.TakeFocus(page))
		require.True(t, s.Ctx.ShowTouchOverlay())

		s.Ctx.Focus = nil

		n.Select(1)
		s.Ctx.Layout()
		require.Greater(t, first.H, height)
		require.False(t, s.Ctx.LayoutDirty)
	})

	t.Run("grab cleanup resizes earlier sibling", func(t *testing.T) {
		first := labelNode("first")
		page := &grabPage{onForget: func() {
			first.Ctx().Layout()
			first.SetFontScale(2)
		}}
		n := rasm.Init(&Tabs{Tabs: []Tab{{Page: rasm.InitBase(page)}, {}}})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{first, n}}), 320, 240)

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
			inner := rasm.Init(&Tabs{Tabs: []Tab{{Page: rasm.InitBase(page)}, {}}})
			root := inner

			if want == 1 {
				root = rasm.Init(&Tabs{Tabs: []Tab{{Page: inner}, {}}})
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
			field := rasm.Init(&textfield.TextField{Text: "A", Live: true})
			n := rasm.Init(&Tabs{Tabs: []Tab{{Page: field}, {}}})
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

		field := rasm.Init(&textfield.TextField{Text: "A", OnChange: func(value string) {
			changes = append(changes, value)

			n.Select(0)
		}})
		page := rasm.Init(&column.Column{Content: []rasm.Widget{field}})

		n = rasm.Init(&Tabs{Tabs: []Tab{{}, {Page: page}, {}}, Current: 1})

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

		next := rasm.Init(&textfield.TextField{Text: "B"})
		field := rasm.Init(&textfield.TextField{Text: "A", OnChange: func(string) {
			n.Select(0)
			s.Ctx.Layout()
			s.Ctx.FocusNode(next)
			s.Key("y", "y", 0)
			require.Same(t, &next.Base, s.Focus())
		}})
		page := rasm.Init(&column.Column{Content: []rasm.Widget{field, next}})

		n = rasm.Init(&Tabs{Tabs: []Tab{{Page: page}, {}}})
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
		other := rasm.Init(&column.Column{})
		field := rasm.Init(&textfield.TextField{Text: "A", OnChange: func(string) {
			n.Remove(removed)
			other.Add(reused)
		}})

		n = rasm.Init(&Tabs{Tabs: []Tab{{Page: field}, {Page: other}, {Page: removed}, {Page: reused}}})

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
		field := rasm.Init(&textfield.TextField{Text: "A", OnChange: func(string) {
			n.Move(a, 1)
		}})

		n = rasm.Init(&Tabs{Tabs: []Tab{{Page: a}, {Page: b}, {Page: field}}, Current: 2})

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

		next := rasm.Init(&textfield.TextField{Text: "B"})
		field := rasm.Init(&textfield.TextField{Text: "A", OnChange: func(string) {
			selected := n.CurrentPage()
			require.True(t, n.Move(next, 1))
			require.Same(t, selected, n.CurrentPage())
			n.SetCurrent(1)
			n.Ctx().Layout()
			n.Ctx().FocusNode(next)
			require.Same(t, &next.Base, n.Ctx().Focus)
		}})

		n = rasm.Init(&Tabs{Tabs: []Tab{{Page: field}, {}, {Page: next}}})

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

		field := rasm.Init(&textfield.TextField{Text: "A", OnChange: func(string) {
			outer.Select(1)
		}})
		inner := rasm.Init(&Tabs{Tabs: []Tab{{Page: field}, {}}})

		outer = rasm.Init(&Tabs{Tabs: []Tab{{Page: inner}, {}}})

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
			field := rasm.Init(&textfield.TextField{Text: "A", OnChange: func(string) {
				first.SetFontScale(2)
			}})
			n := rasm.Init(&Tabs{Tabs: []Tab{{Page: field}, {}}})
			s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{first, n}}), 320, 240)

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
		field := rasm.Init(&textfield.TextField{Text: "one two", Live: true})
		page := rasm.Init(&column.Column{Padding: 70, Content: []rasm.Widget{field}})
		n := rasm.Init(&Tabs{Tabs: []Tab{{Page: page}, {}}})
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

func TestTabs_Layout(t *testing.T) {
	t.Run("inactive page wraps at the new width", func(t *testing.T) {
		rd := rasm.NewRenderer()
		page := &text.Text{String: "one two three four five six", Wrap: true}
		n := rasm.Init(&Tabs{Tabs: []Tab{{Page: labelNode("A")}, {Page: page}}})
		_, want := rasm.NaturalAtWidth(page, rd, 60)
		_, height := rasm.NaturalAtWidth(n, rd, 60)
		require.InDelta(t, want+1.25*rd.LayoutUnit(), height, 0.001)
	})

	t.Run("strip width and cap after rename", func(t *testing.T) {
		rd := rasm.NewRenderer()
		n := rasm.Init(&Tabs{Tabs: []Tab{{Title: "Files", Page: labelNode("I")}}})

		w, _ := rasm.Natural(n, rd)
		require.InDelta(t, rd.TextWidth("Files", false)+2*rd.LayoutUnit()+2, w, 0)

		n.SetItems([]string{"A long tab title that exceeds the strip width limit"})

		w, _ = rasm.Natural(n, rd)
		require.InDelta(t, 12*rd.LayoutUnit(), w, 0)
	})

	rd := rasm.NewRenderer()
	tabs := rasm.Init(&Tabs{})

	tabs.SetItems([]string{"A", "BB"})

	page := labelNode("wide page")
	tabs.Add(page)

	w, h := rasm.Natural(tabs, rd)
	pw, ph := rasm.Natural(page, rd)
	require.InDelta(t, 1.25*rd.LayoutUnit()+ph, h, 0)
	require.GreaterOrEqual(t, w, pw)

	var tabsW float32

	for _, s := range tabs.Titles() {
		tabsW += rd.TextWidth(s, false) + 2*rd.LayoutUnit() + 2
	}

	require.InDelta(t, max(pw, tabsW), w, 0)
}

func TestTabH(t *testing.T) {
	t.Run("large text grows the strip, not the chevron width", func(t *testing.T) {
		n := rasm.Init(&Tabs{Tabs: []Tab{{Title: "One"}}})
		s := coretest.New(n, 300, 200)

		defer s.Close()

		s.Ctx.SetFontSize(48)
		s.Frame()

		rd := rasm.RendererOf(n)
		require.GreaterOrEqual(t, float32(tabH(n)-2), rd.LineHeight())
		require.Equal(t, int(1.25*rd.LayoutUnit()), tabChevronW(n))
		require.Equal(t, 0, tabsTabAt(rd, n, 2, n.Y+tabH(n)-1))
	})

	tabs := rasm.Init(&Tabs{
		Tabs: []Tab{
			{Title: "One", Page: labelNode("Page1")},
			{Title: "Two", Page: labelNode("Page2")},
		},
	})
	s := coretest.New(rasm.Init(&column.Column{Padding: 10, Content: []rasm.Widget{tabs}}), 320, 120)

	defer s.Close()

	a11y.Install(s.Ctx)
	s.Frame()
	require.Positive(t, tabs.X)
	require.Positive(t, tabs.Y)

	nodes, _ := a11y.Tree(s.Ctx, "")
	rd := rasm.RendererOf(tabs)

	for i, name := range tabs.Titles() {
		item := coretest.A11yByName(t, nodes, name)
		require.Equal(t, uint16(a11y.RoleTab), item.Role)
		require.Equal(t, uint16(a11y.RoleTabList), nodes[item.Parent].Role)
		require.NotZero(t, item.Flags&a11y.Selectable)
		require.Equal(t, i == 0, item.Flags&a11y.Selected != 0)

		x, y := int(item.X), int(item.Y)
		right, bottom := x+int(item.W), y+int(item.H)
		require.Equal(t, i, tabsTabAt(rd, tabs, x, y))
		require.Equal(t, i, tabsTabAt(rd, tabs, right-1, bottom-1))
		require.Equal(t, -1, tabsTabAt(rd, tabs, x-1, y))
		require.Equal(t, -1, tabsTabAt(rd, tabs, x, y-1))
		require.Equal(t, -1, tabsTabAt(rd, tabs, right, y))
		require.Equal(t, -1, tabsTabAt(rd, tabs, x, bottom))
	}

	coretest.A11yByName(t, nodes, "Page1")
	require.Equal(t, -1, coretest.A11yIndexOfName(nodes, "Page2"))

	two := coretest.A11yByName(t, nodes, "Two")
	require.True(t, a11y.Action(s.Ctx, &a11y.Request{ID: two.ID, Action: a11y.Click}))
	s.Frame()
	require.Equal(t, 1, tabs.Current)

	nodes, _ = a11y.Tree(s.Ctx, "")
	coretest.A11yByName(t, nodes, "Page2")
	require.Equal(t, -1, coretest.A11yIndexOfName(nodes, "Page1"))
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
	n.Placed(rd)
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

func TestMeasureTabs(t *testing.T) {
	t.Run("text scale changes within a rounded font size", func(t *testing.T) {
		rd := rasm.NewRenderer()
		n := rasm.Init(&Tabs{Tabs: []Tab{{Title: "A"}, {Title: "B"}}})
		before := measureTabs(rd, n)
		oldWidth, oldNatural := before.tabs[0].width, before.natural
		size := rd.FontSize()

		rd.TextScale = 1.025
		require.InDelta(t, size, rd.FontSize(), 0)

		fresh := rasm.Init(&Tabs{Tabs: []Tab{{Title: "A"}, {Title: "B"}}})
		want := measureTabs(rd, fresh)
		got := measureTabs(rd, n)

		require.Equal(t, oldWidth, want.tabs[0].width)
		require.InDelta(t, want.natural, oldNatural, 0)
		require.Equal(t, want.tabs, got.tabs)
		require.Equal(t, want.total, got.total)
		require.InDelta(t, want.natural, got.natural, 0)
	})

	t.Run("direct title edit moves the next tab", func(t *testing.T) {
		n := rasm.Init(&Tabs{Tabs: []Tab{{Title: "A"}, {Title: "B"}}})
		rd := rasm.RendererOf(n)

		var item a11y.Node

		require.True(t, n.A11yItem(1, &item))

		n.Items[0] = "Edited directly"
		require.True(t, n.A11yItem(1, &item))
		require.InDelta(t, int(rd.TextWidth(n.Items[0], false))+2*rd.Unit()+2, item.X, 0)
	})

	t.Run("reserved page followed by control", func(t *testing.T) {
		n := rasm.Init(&Tabs{})
		n.SetItems([]string{"A"})

		rd := rasm.RendererOf(n)
		require.Empty(t, measureTabs(rd, n).tabs)
		n.Add(labelNode("page"))
		n.AddControl(labelNode("control"))
		require.Len(t, measureTabs(rd, n).tabs, 1)
	})

	t.Run("replacement backend", func(t *testing.T) {
		n := rasm.Init(&Tabs{Tabs: []Tab{{Title: "A"}, {Title: "B"}}})
		ctx := rasm.NewContext(n)

		defer ctx.Free()

		rd := rasm.RendererOf(n)

		rd.ViewScale = 1.125

		for i, width := range []int{20, 40} {
			calls := 0
			r := gpu.NewRaster(160, 100)
			r.AttachSink(&gpu.FuncSink{MeasureTextFunc: func(string, int, float32, string) (float32, bool) {
				calls++

				return float32(width), true
			}})
			rd.BeginFrame(r, 160, 100)

			if i == 0 {
				measureTabs(rd, n)
			}

			rd.EndFrame()

			var item a11y.Node

			require.True(t, n.A11yItem(0, &item))
			require.InDelta(t, width+2*rd.Unit(), item.W, 0)
			require.True(t, n.A11yItem(1, &item))
			require.InDelta(t, width+2*rd.Unit()+2, item.X, 0)
			require.Equal(t, 2, calls)
		}
	})

	rd := rasm.NewRenderer()
	n := overflowTabs(rd, 280)
	tx, tw := tabGeom(rd, n, 3)

	n.ScrollX = tx - n.X - tw/2
	tx, tw = tabGeom(rd, n, 3)
	n.Press(&input.Event{X: tx + tw - 3, Y: n.Y + 5})
	require.Equal(t, 3, n.Current)

	x, _ := tabGeom(rd, n, 3)
	require.GreaterOrEqual(t, x, n.X+tabH(n))
	requireTabVisible(t, rd, n, 3)
}

func TestStrip_PageStrip(t *testing.T) {
	owner := rasm.Init(&column.Column{})
	s := coretest.New(owner, 190, 120)

	defer s.Close()

	var strip Strip

	strip.InitFor(&owner.Base, nil, nil)

	var offset int

	strip.PageStrip(&offset, Next, 500, 190, 20)
	require.Positive(t, offset)
	require.Equal(t, offset, strip.DisplayOffset(offset))
}

func TestTabs_Press(t *testing.T) {
	t.Run("chevron uses sampled animation clock", func(t *testing.T) {
		n := overflowTabs(rasm.NewRenderer(), 190)
		s := coretest.New(n, 190, 120)

		defer s.Close()

		now := time.Unix(100, 0)

		s.Ctx.SetAnimationClock(func() time.Time { return now })

		s.Frame()
		s.Click(n.X+n.W-4, n.Y+10, 0)

		goal := n.ScrollX
		require.Positive(t, goal)
		s.Advance(3 * time.Second)
		s.Frame()
		require.Zero(t, n.DisplayOffset(goal))
		require.True(t, s.Ctx.Animating())

		now = now.Add(s.Ctx.ThemeSnapshot().Motion.Selection.Duration / 2)

		s.Frame()
		require.InDelta(t, float64(goal)*0.75, n.DisplayOffset(goal), 0.5)
		require.True(t, s.Ctx.Animating())

		s.Ctx.SetAnimations(false)
		s.Frame()
		require.Equal(t, goal, n.DisplayOffset(goal))
		require.Zero(t, n.paging)
		require.False(t, s.Ctx.Animating())
	})

	t.Run("zero duration pages before the next click", func(t *testing.T) {
		n := overflowTabs(rasm.NewRenderer(), 280)
		s := coretest.New(n, 280, 120)

		defer s.Close()

		s.Ctx.RD.Theme.Motion.Selection.Duration = 0
		s.Frame()

		x, _ := tabGeom(s.Ctx.RD, n, 3)
		require.GreaterOrEqual(t, x, n.X+n.W)
		s.Click(n.X+n.W-4, 10, 0)
		require.Positive(t, n.ScrollX)

		x, w := tabGeom(s.Ctx.RD, n, 3)
		s.Click(x+w/2, 10, 0)
		require.Equal(t, 3, n.Current)
	})

	t.Run("SelectSecondPage", func(t *testing.T) {
		pageA, pageB := rasm.Init(&column.Column{}), rasm.Init(&column.Column{})
		pageA.Add(rasm.Init(&text.Text{String: "A"}))
		pageB.Add(rasm.Init(&text.Text{String: "B"}))

		changed := -1
		tabsWidget := rasm.Init(&Tabs{
			Tabs:     []Tab{{Title: "One", Page: pageA}, {Title: "Two", Page: pageB}},
			OnChange: func(i int) { changed = i },
		})

		require.Equal(t, "tabs", tabsWidget.Type())
		require.Equal(t, []string{"One", "Two"}, tabsWidget.Titles())
		require.Equal(t, []*rasm.Base{&pageA.Base, &pageB.Base}, tabsWidget.Pages())
		require.Equal(t, 0, tabsWidget.Current)

		root := rasm.Init(&column.Column{Content: []rasm.Widget{tabsWidget}})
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

func TestDrawChevron(t *testing.T) {
	for _, dir := range []byte{'l', 'h', 't', 'v'} {
		for _, hot := range []bool{false, true} {
			rd := rasm.NewRenderer()

			rd.Theme.Tab.Inner = color.NRGBA{R: 180, G: 100, B: 60, A: 128}
			rd.Theme.TabsBg = color.NRGBA{R: 40, G: 80, B: 120, A: 255}

			var pixels [2]uint32

			for i, shade := range []float32{0, 1} {
				r := coretest.Frame(rd, 40, 40)
				r.FillRect(0, 0, 40, 40, [4]float32{shade, shade, shade, 1})
				DrawChevron(rd, 0, 0, 40, 40, dir, hot)

				pixels[i] = pixel(r, 4, 4)
			}

			require.Equal(t, pixels[0], pixels[1], "dir=%c hot=%v", dir, hot)

			if !hot {
				require.Equal(t, uint32(0x6e5a5a), pixels[0])
			}
		}
	}
}

func TestTabs_Draw(t *testing.T) {
	t.Run("selection glides across the intermediate tab", func(t *testing.T) {
		rd := rasm.NewRenderer()
		n := rasm.Init(&Tabs{Tabs: []Tab{{Title: "One"}, {Title: "Two"}, {Title: "Six"}}})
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

func TestTabs_A11yItem(t *testing.T) {
	t.Run("interleaved control reuses page order", func(t *testing.T) {
		n := rasm.Init(&Tabs{Tabs: make([]Tab, 64)})
		s := coretest.New(n, 320, 120)

		defer s.Close()

		var item a11y.Node

		walk := func() {
			for i := range 64 {
				n.A11yItem(i, &item)
			}
		}
		baseline := testing.AllocsPerRun(5, walk)

		control := labelNode("control")
		n.AddControl(control)
		require.True(t, n.Move(control, 1))
		require.LessOrEqual(t, testing.AllocsPerRun(5, walk), baseline)
	})

	const count = 64

	pages := make([]Tab, count)
	for i := range pages {
		pages[i].Title = "Tab"
	}

	n := rasm.Init(&Tabs{Tabs: pages})
	ctx := rasm.NewContext(n)

	defer ctx.Free()

	rd := rasm.RendererOf(n)

	rd.ViewScale = 1.125

	calls := 0
	r := gpu.NewRaster(160, 100)
	r.AttachSink(&gpu.FuncSink{MeasureTextFunc: func(_ string, _ int, _ float32, s string) (float32, bool) {
		calls++

		return float32(len(s)) + 0.75, true
	}})
	rd.BeginFrame(r, 160, 100)

	defer rd.EndFrame()

	var item a11y.Node

	width := 3 + 2*rd.Unit()

	for i := range pages {
		require.True(t, n.A11yItem(i, &item))
		require.InDelta(t, i*(width+2), item.X, 0)
		require.InDelta(t, width, item.W, 0)
	}

	require.Equal(t, count, calls)
	rasm.Arrange(n, 0, 0, 160, 100, rd)
	require.Equal(t, 1, n.A11yDo(count-1, a11y.Click))
	require.True(t, n.A11yItem(count-1, &item))
	require.InDelta(t, 160, item.X+item.W, 0)
	require.Equal(t, count-1, tabsTabAt(rd, n, 159, 5))
	require.Equal(t, count, calls)

	titles := n.Titles()

	titles[0] = "Longer"
	n.SetItems(titles)
	require.True(t, n.A11yItem(0, &item))
	require.InDelta(t, width+3, item.W, 0)
	require.Equal(t, 2*count, calls)

	rd.ViewScale = 1.5

	require.True(t, n.A11yItem(0, &item))
	require.InDelta(t, 6+2*rd.Unit(), item.W, 0)
	ctx.MeasureReset()
	require.True(t, n.A11yItem(0, &item))
	require.Equal(t, 4*count, calls)
}

func TestTabs_A11yDo(t *testing.T) {
	t.Run("strip controls are not pages", func(t *testing.T) {
		n := rasm.Init(&Tabs{Tabs: []Tab{{Title: "A"}}})
		s := coretest.New(n, 320, 120)

		defer s.Close()

		control := labelNode("control")
		n.AddControl(control)
		require.False(t, n.A11yItem(1, &a11y.Node{}))

		s.Frame()
		require.False(t, n.A11yItem(1, &a11y.Node{}))
		n.SetCurrent(1)
		require.Zero(t, n.Current)
		require.True(t, n.Move(control, 0))
		require.Zero(t, n.A11yDo(1, a11y.Click))
		require.Equal(t, []string{"A"}, n.Titles())
	})

	var changes []int

	n := rasm.Init(&Tabs{
		Tabs:     []Tab{{Title: "A"}, {Title: "B"}},
		Current:  1,
		OnChange: func(i int) { changes = append(changes, i) },
	})
	s := coretest.New(n, 320, 120)

	defer s.Close()

	a11y.Install(s.Ctx)
	s.Frame()
	n.SetItems([]string{"A", "B", "C"})
	s.Frame()

	nodes, _ := a11y.Tree(s.Ctx, "")
	for _, node := range nodes {
		if node.Name == "C" {
			require.False(t, a11y.Action(s.Ctx, &a11y.Request{ID: node.ID, Action: a11y.Click}))
			t.Fatal("published a tab without a page")
		}
	}

	require.Zero(t, n.A11yDo(2, a11y.Click))
	require.False(t, n.A11yItem(-1, &a11y.Node{}))
	require.Equal(t, []string{"A", "B"}, n.Titles())
	n.SetCurrent(2)
	n.SetCurrent(-1)
	require.Equal(t, 1, n.Current)
	require.Empty(t, changes)

	third := labelNode("third")
	n.Add(third)
	s.Frame()

	nodes, _ = a11y.Tree(s.Ctx, "")

	c := coretest.A11yByName(t, nodes, "C")
	request := &a11y.Request{ID: c.ID, Action: a11y.Click}
	require.True(t, a11y.Action(s.Ctx, request))
	require.Same(t, third, n.CurrentPage())
	n.Remove(third)
	require.False(t, a11y.Action(s.Ctx, request))
	require.Equal(t, 1, n.Current)
	require.Equal(t, []int{2}, changes)
}

func TestStrip_SyncPages(t *testing.T) {
	t.Run("replace last selected page before layout", func(t *testing.T) {
		n := rasm.Init(&Tabs{Tabs: []Tab{{Title: "A"}, {Title: "B"}}, Current: 1})
		x := labelNode("X")

		n.Remove(n.Pages()[1])
		n.Add(x)
		n.Add(labelNode("Y"))

		s := coretest.New(n, 320, 120)

		defer s.Close()

		s.Frame()
		require.Same(t, x, n.CurrentPage())
	})

	for _, pages := range [][]Tab{nil, {{Title: "removed"}}} {
		t.Run("move first untitled page before layout", func(t *testing.T) {
			n := rasm.Init(&Tabs{Tabs: pages})
			rd := rasm.RendererOf(n)
			require.Len(t, measureTabs(rd, n).tabs, len(pages))

			if len(pages) > 0 {
				n.Remove(n.CurrentPage())
			}

			a, b := labelNode("A"), labelNode("B")
			n.Add(a)
			n.Add(b)
			require.True(t, n.Move(a, -1))
			require.Same(t, a, n.CurrentPage())
			require.Equal(t, []string{"", ""}, n.Titles())
			require.Equal(t, 4*rd.Unit()+2, measureTabs(rd, n).total)

			s := coretest.New(n, 320, 120)

			defer s.Close()

			s.Frame()
			require.True(t, a.Visible())
			require.False(t, b.Visible())
		})
	}

	t.Run("move then remove selected page before layout", func(t *testing.T) {
		n := rasm.Init(&Tabs{Tabs: []Tab{{Title: "A"}, {Title: "B"}, {Title: "C"}}, Current: 1})
		s := coretest.New(n, 320, 120)

		defer s.Close()

		a, b, c := n.Pages()[0], n.Pages()[1], n.Pages()[2]
		require.True(t, n.Move(c, 0))
		n.Remove(b)
		s.Frame()
		require.Equal(t, []string{"C", "A"}, n.Titles())
		require.Equal(t, 1, n.Current)
		require.Same(t, a, n.CurrentPage())
	})

	t.Run("replace all pages before layout", func(t *testing.T) {
		n := rasm.Init(&Tabs{
			Tabs:     []Tab{{Title: "A"}, {Title: "B"}},
			OnChange: func(int) { t.Fatal("replacement notified") },
		})
		s := coretest.New(n, 320, 120)

		defer s.Close()

		s.Frame()

		a, b := n.Pages()[0], n.Pages()[1]
		n.Remove(a)
		n.Remove(b)

		x := labelNode("X")
		n.Add(x)
		n.Add(labelNode("Y"))
		s.Frame()
		require.Zero(t, n.Current)
		require.Same(t, x, n.CurrentPage())
		require.True(t, x.Visible())
	})

	n := rasm.Init(&Tabs{
		Tabs:     []Tab{{Title: "A"}, {Title: "B"}, {Title: "C"}, {Title: "D"}},
		Current:  1,
		OnChange: func(int) { t.Fatal("removal notified") },
	})
	s := coretest.New(n, 320, 120)

	defer s.Close()

	s.Frame()

	a, b, c := n.Pages()[0], n.Pages()[1], n.Pages()[2]
	n.Remove(a)
	n.Remove(b)
	s.Frame()
	require.Equal(t, []string{"C", "D"}, n.Titles())
	require.Same(t, c, n.CurrentPage())
	require.True(t, c.Visible())
}

func TestStrip_SetItems(t *testing.T) {
	t.Run("detach callback adds another page before insertion", func(t *testing.T) {
		n := rasm.Init(&Tabs{})
		n.SetItems([]string{"A", "B", "C"})

		x, y, z := labelNode("X"), labelNode("Y"), labelNode("Z")
		parent := &movingParent{move: func() { n.Add(y) }}
		rasm.InitBase(parent, parent.Component())
		parent.Add(x)
		n.Add(x)
		n.AddAt(z, 0)

		s := coretest.New(n, 320, 120)

		defer s.Close()

		s.Frame()
		require.Equal(t, []string{"C", "A", "B"}, n.Titles())
	})

	t.Run("reserved titles survive interleaved insertions", func(t *testing.T) {
		n := rasm.Init(&Tabs{})
		n.SetItems([]string{"A", "B", "C"})
		n.Add(labelNode("first"))
		n.AddAt(labelNode("second"), 0)
		n.AddControl(labelNode("control"))
		n.Add(labelNode("third"))

		s := coretest.New(n, 320, 120)

		defer s.Close()

		s.Frame()
		require.Equal(t, []string{"B", "A", "C"}, n.Titles())
	})

	t.Run("reserved titles follow pages before layout", func(t *testing.T) {
		n := rasm.Init(&Tabs{})
		n.SetItems([]string{"A", "B", "C"})

		a, b := labelNode("first"), labelNode("second")
		n.Add(a)
		n.Add(b)
		n.Move(b, 0)
		require.Equal(t, []string{"B", "A"}, n.Titles())

		c := labelNode("third")
		n.Add(c)
		n.Remove(c)
		n.Add(labelNode("fourth"))

		s := coretest.New(n, 320, 120)

		defer s.Close()

		s.Frame()
		require.Equal(t, []string{"B", "A", ""}, n.Titles())
	})

	n := rasm.Init(&Tabs{
		Tabs:     []Tab{{Title: "A"}, {Title: "B"}, {Title: "C"}},
		Current:  7,
		OnChange: func(int) { t.Fatal("configuration notified") },
	})
	s := coretest.New(n, 320, 120)

	defer s.Close()

	s.Frame()
	require.Zero(t, n.Current)

	a, b, c := n.Pages()[0], n.Pages()[1], n.Pages()[2]
	n.SetCurrent(1)
	require.True(t, n.Move(a, -1))
	require.Equal(t, []string{"B", "C", "A"}, n.Titles())
	require.Same(t, b, n.CurrentPage())
	s.Frame()
	require.True(t, b.Visible())
	require.Same(t, &n.caption.Base, n.ChildBase(3))

	n.Remove(b)
	s.Frame()
	require.Same(t, c, n.CurrentPage())
	require.Equal(t, []string{"C", "A"}, n.Titles())

	n.SetItems([]string{"Renamed"})
	require.Equal(t, []string{"Renamed", ""}, n.Titles())

	n.Remove(c)
	n.Remove(a)
	s.Frame()
	require.Empty(t, n.Titles())
	require.Nil(t, n.CurrentPage())
	require.Zero(t, n.A11yDo(0, a11y.Click))
	require.True(t, n.caption.Visible())
}

func TestTabs_Init(t *testing.T) {
	for _, tc := range []struct {
		name          string
		current, want int
	}{
		{"initial index after removal", 1, 1},
		{"negative initial index", -1, 0},
		{"initial index past remaining pages", 3, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, d := &column.Column{}, &column.Column{}
			n := &Tabs{Tabs: []Tab{{Page: a}, {}, {}, {Page: d}}, Current: tc.current}
			source := &movingParent{move: func() {
				n.Remove(a)
				n.SetItems([]string{"B", "C", "D"})
			}}
			rasm.InitBase(source, source.Component())
			require.True(t, source.Add(d))
			n.Init()
			require.Equal(t, []string{"B", "C", "D"}, n.Titles())
			require.Equal(t, tc.want, n.Current)
		})
	}

	t.Run("a page inserted during attachment does not take a declared title", func(t *testing.T) {
		page, extra := &column.Column{}, &column.Column{}
		n := &Tabs{Tabs: []Tab{{Title: "One", Page: page}, {Title: "Two"}}}
		source := &movingParent{move: func() { n.Add(extra) }}
		rasm.InitBase(source, source.Component())
		require.True(t, source.Add(page))
		n.Init()
		require.Equal(t, []string{"", "One", "Two"}, n.Titles())
		require.Same(t, extra, n.Page())
	})

	t.Run("a title change during page attachment takes precedence", func(t *testing.T) {
		page := &column.Column{}
		n := &Tabs{Tabs: []Tab{{Title: "One", Page: page}, {Title: "Two"}}}
		source := &movingParent{move: func() {
			require.Equal(t, []string{"One", "Two"}, n.Items)
			require.Empty(t, n.Titles())
			n.SetItems([]string{"Updated"})
		}}
		rasm.InitBase(source, source.Component())
		require.True(t, source.Add(page))
		n.Init()
		require.Equal(t, []string{"Updated", ""}, n.Titles())
		require.Same(t, n, page.ParentWidget())
	})

	t.Run("literal page keeps its concrete identity", func(t *testing.T) {
		page := &text.Text{}
		n := rasm.Init(&Tabs{Tabs: []Tab{{Page: page}}})
		require.Same(t, page, n.Page())
	})

	t.Run("detach moves earlier page", func(t *testing.T) {
		a, b := rasm.Init(&column.Column{}), rasm.Init(&column.Column{})
		other := rasm.Init(&column.Column{})
		parent := &movingParent{move: func() { other.Add(a) }}
		rasm.InitBase(parent, parent.Component())
		parent.Add(b)

		n := rasm.Init(&Tabs{Tabs: []Tab{{Title: "A", Page: a}, {Title: "B", Page: b}}})
		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()
		require.Same(t, b, n.Page())
		require.Equal(t, []string{"B"}, n.Titles())
	})

	t.Run("TabsAccessors", func(t *testing.T) {
		current := -1
		a, b := rasm.Init(&column.Column{}), rasm.Init(&column.Column{})
		tabs := rasm.Init(&Tabs{
			Tabs:     []Tab{{Title: "One", Page: a}, {Title: "Two", Page: b}},
			OnChange: func(i int) { current = i },
		})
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

func TestStrip_AddControl(t *testing.T) {
	n := &Tabs{Tabs: []Tab{{Title: "A"}}}
	s := coretest.New(n, 360, 180)

	defer s.Close()

	control := labelNode("control")
	n.AddControl(control)
	s.Frame()

	panel := &popoverpanel.PopoverPanel{Owner: &n.Base, Body: control}
	s.Ctx.Popups.Open(panel, n, nil)
	require.Same(t, &panel.Base, control.Parent())

	n.AddControl(control)
	s.Frame()
	require.Same(t, panel, control.ParentWidget())
	require.Equal(t, 1, n.PageCount())
}

func TestStrip_PageCount(t *testing.T) {
	t.Run("caption and control", func(t *testing.T) {
		n := rasm.Init(&Tabs{Tabs: []Tab{{Title: "A"}, {Title: "B"}}})
		n.Select(2)
		require.Zero(t, n.Current)
		require.Equal(t, 2, n.PageCount())

		n.AddControl(labelNode("control"))
		require.Equal(t, 2, n.PageCount())
		require.Len(t, n.Pages(), 2)

		n.AddControl(&n.caption.Base)
		require.True(t, n.Add(labelNode("C")))
		require.Equal(t, 3, n.PageCount())
	})

	t.Run("control without pages", func(t *testing.T) {
		n := rasm.Init(&Tabs{})
		n.AddControl(labelNode("control"))
		require.Zero(t, n.PageCount())
		require.Empty(t, n.Pages())
	})

	t.Run("caption stays with the strip as pages change", func(t *testing.T) {
		n := rasm.Init(&Tabs{Tabs: []Tab{{Title: "A"}, {Title: "B"}}})
		s := coretest.New(n, 320, 160)

		defer s.Close()

		panel := rasm.Init(&popoverpanel.PopoverPanel{Owner: &n.Base, Body: &n.caption.Base})
		s.Ctx.Popups.Open(panel, n, nil)
		require.Zero(t, s.Ctx.Popups.Len())
		require.Same(t, n, n.caption.ParentWidget())
		require.Equal(t, 2, n.PageCount())
		require.Len(t, n.Pages(), 2)

		require.True(t, n.Add(labelNode("C")))
		s.Frame()
		require.Same(t, n, n.caption.ParentWidget())
		require.Equal(t, 3, n.PageCount())
		require.Same(t, &n.caption, n.Child(3))
		require.False(t, rasm.Init(&column.Column{}).Add(&n.caption))
	})
}

func TestStrip_Pages(t *testing.T) {
	a, b := &column.Column{}, &column.Column{}
	n := rasm.Init(&Tabs{Tabs: []Tab{{Title: "A", Page: a}, {Title: "B", Page: b}}})
	pages := n.Pages()
	require.Equal(t, []*rasm.Base{&a.Base, &b.Base}, pages)

	pages[0] = nil

	require.Same(t, a, n.Child(0))
	require.Same(t, a, n.Page())
	require.Equal(t, []string{"A", "B"}, n.Titles())

	require.False(t, n.Move(&n.caption, 1))
	require.Same(t, b, n.Child(1))
	require.Same(t, &n.caption, n.Child(2))
	n.Select(1)
	require.Same(t, b, n.Page())
}

func labelNode(s string) *rasm.Base {
	return rasm.Init(&text.Text{String: s}).BaseWidget()
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func (*grabPage) Metadata() rasm.Metadata {
	return rasm.Metadata{Flags: rasm.FlagInteractive}
}

func (p *grabPage) ForgetDrag(subtree *rasm.Base) {
	if subtree == &p.Base {
		p.onForget()
	}
}

func (p *touchPage) TouchOverlay() rasm.Widget {
	return p.layer
}

func (l *resizeLayer) Destroy() {
	l.first.Ctx().Layout()
	l.first.SetFontScale(2)
}

func overflowTabs(rd *rasm.Renderer, w int) *Tabs {
	t := rasm.Init(&Tabs{})

	t.SetItems(tabLabels)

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

	x, w := tabGeom(rd, t, len(t.Pages())-1)

	t.ScrollX = off

	return x + w - t.X
}

func requireTabVisible(t *testing.T, rd *rasm.Renderer, n *Tabs, i int) {
	t.Helper()

	x, w := tabGeom(rd, n, i)
	require.GreaterOrEqual(t, x, n.X)
	require.LessOrEqual(t, x+w, n.X+n.W)
}

func tabGeom(rd *rasm.Renderer, n *Tabs, i int) (x, w int) {
	g := measureTabs(rd, n)
	tab := g.tabs[i]

	return n.X - g.offset(n) + tab.x, tab.width
}

func fillSentinel(r *gpu.Raster, w, h int) {
	r.FillRect(0, 0, float32(w), float32(h), [4]float32{1, 0, 1, 1})
}

func (p *movingParent) Detached(*rasm.Base) {
	p.move()
}
