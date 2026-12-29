// SPDX-License-Identifier: GPL-3.0-or-later

package sidetabs

import (
	"slices"
	"testing"
	"time"

	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/tooltip"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/a11y"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/button"
	"github.com/emad-elsaid/rasm/widgets/popoverpanel"
	"github.com/emad-elsaid/rasm/widgets/tabs"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/emad-elsaid/rasm/widgets/textfield"
	"github.com/stretchr/testify/require"
)

type removingPopup struct {
	rasm.Base

	remove func()
}

type movingParent struct {
	rasm.Base
	rasm.Container

	move func()
}

type cleanupPopup struct {
	rasm.Base

	close func()
}

type touchField struct {
	textfield.TextField

	layer cleanupPopup
}

type externalGrab struct {
	rasm.Base

	forget func(*rasm.Base)
}

func TestSidetabs_SyncButtons(t *testing.T) {
	t.Run("reorder keeps a borrowed selector until popup cleanup", func(t *testing.T) {
		n := &Sidetabs{Tabs: []SideTab{{Title: "A"}, {Title: "B"}}}
		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()

		a, b := n.buttons[0], n.buttons[1]
		panel := &popoverpanel.PopoverPanel{Owner: &n.Base, Body: a}
		nested := &removingPopup{remove: func() { n.Remove(b) }}

		s.Ctx.Popups.Open(panel, n, nil)
		s.Ctx.Popups.Open(rasm.InitBase(nested), a, panel)
		s.Frame()
		require.True(t, n.Move(n.Child(1), 0))
		s.Frame()
		require.Same(t, panel, a.ParentWidget())
		require.Same(t, b, n.ChildBase(2))
		require.Same(t, a, n.ChildBase(3))

		s.Ctx.Popups.CloseAll()
		s.Frame()
		require.Nil(t, b.Parent())
		require.NotSame(t, b, n.buttons[0])
		require.Equal(t, "B", tooltip.Of(n.buttons[0]))
		require.Same(t, a, n.buttons[1])
		require.Equal(t, 1, n.Current)
	})

	t.Run("borrowed selectors cross after one returns", func(t *testing.T) {
		n := &Sidetabs{Tabs: []SideTab{{Title: "A"}, {Title: "B"}, {Title: "C"}}}
		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()

		b, c := n.buttons[1], n.buttons[2]
		panel := &popoverpanel.PopoverPanel{Owner: &n.Base, Body: c}
		s.Ctx.Popups.Open(panel, n, nil)
		s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &n.Base, Body: b}, n, panel)
		require.True(t, n.Move(n.Child(2), 0))
		s.Frame()
		require.Same(t, s.Ctx.Popups.At(1), b.Parent())
		require.Same(t, c, n.buttons[0])

		s.Ctx.Popups.CloseAfter(panel)
		s.Frame()
		require.Same(t, &panel.Base, c.Parent())
		require.Same(t, c, n.ChildBase(3))
		require.Equal(t, []string{"C", "A", "B"}, n.Titles())
	})

	t.Run("new borrowed page precedes the selectors", func(t *testing.T) {
		n := &Sidetabs{Tabs: []SideTab{{Title: "A"}, {Title: "B"}}}
		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()

		page := &text.Text{String: "C"}
		require.True(t, n.Add(page))
		n.Select(2)
		s.Ctx.Popups.Open(&popoverpanel.PopoverPanel{Owner: &n.Base, Body: &page.Base}, n, nil)
		s.Frame()
		require.Same(t, s.Ctx.Popups.At(0), page.Parent())
		require.Nil(t, n.CurrentPage())
		require.Same(t, page, n.Child(2))
		require.Same(t, n.buttons[0], n.ChildBase(3))

		s.Ctx.Popups.CloseAll()
		s.Frame()
		require.Same(t, page, n.Page())
	})

	t.Run("popup cleanup preserves reserved titles", func(t *testing.T) {
		n := rasm.Init(&Sidetabs{Tabs: []SideTab{{Title: "A"}, {Title: "B"}}})
		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()
		n.SetItems([]string{"A", "B", "Reserved"})

		first := n.buttons[0]

		var during []string

		popup := &removingPopup{remove: func() { during = n.Titles() }}
		s.Ctx.Popups.Open(rasm.InitBase(popup), n.buttons[1], nil)
		n.Remove(n.Pages()[1])
		s.Frame()

		page := rasm.Init(&text.Text{String: "new"})
		require.True(t, n.Add(page))
		s.Frame()
		require.Equal(t, []string{"A", "Reserved"}, n.Titles())
		require.Equal(t, []string{"A"}, during)
		require.Same(t, &page.Base, n.A11yChild(1))
		require.Same(t, first, n.A11yChild(2))
		require.Same(t, n.buttons[1], n.A11yChild(3))
	})

	t.Run("cleanup reuses an obsolete button as a page", func(t *testing.T) {
		n := rasm.Init(&Sidetabs{Tabs: []SideTab{{Title: "A"}, {Title: "B"}, {Title: "C"}}})
		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()

		b := n.buttons[1]
		popup := &removingPopup{remove: func() {
			n.Remove(b)
			require.True(t, n.Add(b))
		}}
		s.Ctx.Popups.Open(rasm.InitBase(popup), n.buttons[2], nil)
		n.Remove(n.Pages()[2])
		n.Remove(n.Pages()[1])
		s.Frame()
		require.Len(t, n.Pages(), 2)
		require.Same(t, b, n.Pages()[1])
		require.NotSame(t, b, n.buttons[1])

		s.Click(8, sideTabY(n, 1)+sideTabH(n)/2, 0)
		require.Same(t, b, n.CurrentPage())
	})

	n := rasm.Init(&Sidetabs{Tabs: []SideTab{{Title: "A"}, {Title: "B"}, {Title: "C"}}})
	s := coretest.New(n, 320, 160)

	defer s.Close()

	s.Frame()

	a := n.buttons[0]
	popup := &removingPopup{remove: func() {
		n.Remove(n.Pages()[1])
		n.Pages()
		n.SetItems([]string{"Alpha"})
	}}
	s.Ctx.Popups.Open(rasm.InitBase(popup), n.buttons[2], nil)
	n.Remove(n.Pages()[2])
	s.Frame()
	require.Equal(t, []string{"Alpha"}, n.Titles())
	require.Len(t, n.buttons, 1)
	require.Same(t, a, n.buttons[0])
	require.Equal(t, "Alpha", tooltip.Of(a))

	n.Relayout()
	s.Frame()
	require.Same(t, a, n.buttons[0])
}

func TestSidetabs_Reorder(t *testing.T) {
	for _, pages := range [][]SideTab{nil, {{Title: "removed"}}} {
		t.Run("move first untitled page before layout", func(t *testing.T) {
			n := rasm.Init(&Sidetabs{Tabs: pages})
			if len(pages) > 0 {
				n.Remove(n.CurrentPage())
			}

			a, b := rasm.Init(&column.Column{}), rasm.Init(&column.Column{})
			n.Add(a)
			n.Add(b)
			require.True(t, n.Move(a, -1))
			require.Same(t, &a.Base, n.CurrentPage())

			s := coretest.New(n, 320, 160)

			defer s.Close()

			s.Frame()
			require.True(t, a.Visible())
			require.False(t, b.Visible())
		})
	}

	t.Run("move across multiple selectors and back", func(t *testing.T) {
		n := rasm.Init(&Sidetabs{Tabs: []SideTab{{Title: "A"}, {Title: "B"}, {Title: "C"}}})
		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()

		page := n.Pages()[0]
		a, b, c := n.buttons[0], n.buttons[1], n.buttons[2]
		require.True(t, n.Move(page, 2))
		s.Frame()
		require.Same(t, b, n.A11yChild(3))
		require.Same(t, c, n.A11yChild(4))
		require.Same(t, a, n.A11yChild(5))

		require.True(t, n.Move(page, 0))
		s.Frame()
		require.Same(t, a, n.A11yChild(3))
		require.Same(t, b, n.A11yChild(4))
		require.Same(t, c, n.A11yChild(5))
	})

	t.Run("prepend while pressing B", func(t *testing.T) {
		var changes []int

		n := rasm.Init(&Sidetabs{
			Tabs:     []SideTab{{Title: "A"}, {Title: "B", Icon: icons.Text(), Group: true}},
			OnChange: func(i int) { changes = append(changes, i) },
		})
		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()

		a, b := n.buttons[0], n.buttons[1]
		page := n.Pages()[1]

		s.Press(8, b.Box().Y+b.Box().H/2, 0)
		require.Same(t, b, s.Ctx.Grab)
		require.True(t, n.AddAt(rasm.Init(&text.Text{String: "X"}), 0))
		s.Frame()
		require.Empty(t, changes)
		require.Equal(t, []string{"", "A", "B"}, n.Titles())
		require.Equal(t, icons.Text(), n.ItemIcon(2))
		require.True(t, sideGroupStart(n, 2))
		t.Run("identity", func(t *testing.T) {
			require.Same(t, a, n.buttons[1])
			require.Same(t, b, n.buttons[2])
			require.Same(t, n.buttons[0], n.A11yChild(3))
			require.Same(t, a, n.A11yChild(4))
			require.Same(t, b, n.A11yChild(5))
		})

		s.Release(8, sideTabY(n, 2)+sideTabH(n)/2, 0)
		require.Nil(t, s.Ctx.Grab)
		require.Equal(t, []int{2}, changes)
		require.Same(t, page, n.CurrentPage())
	})

	t.Run("replace pressed page before layout", func(t *testing.T) {
		var changes []int

		n := rasm.Init(&Sidetabs{
			Tabs:     []SideTab{{Title: "A"}, {Title: "B"}},
			OnChange: func(i int) { changes = append(changes, i) },
		})
		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()

		b := n.buttons[1]
		y := b.Box().Y + b.Box().H/2
		s.Press(8, y, 0)
		n.Remove(n.Pages()[1])
		require.True(t, n.AddAt(rasm.Init(&text.Text{String: "X"}), 1))

		s.Release(8, y, 0)
		s.Frame()
		require.Empty(t, changes)
		require.NotSame(t, b, n.buttons[1])
		require.Nil(t, s.Ctx.Grab)
		s.Click(8, y, 0)
		require.Equal(t, []int{1}, changes)
	})

	t.Run("replacement after removal frame", func(t *testing.T) {
		n := rasm.Init(&Sidetabs{Tabs: []SideTab{{Title: "A"}, {Title: "B"}}})
		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()
		n.Remove(n.Pages()[1])
		s.Frame()
		require.Len(t, n.buttons, 1)

		replacement := rasm.Init(&text.Text{String: "replacement"})
		require.True(t, n.AddAt(replacement, 1))
		n.SetItems([]string{"A", "C"})
		s.Frame()
		require.Len(t, n.buttons, 2)
		require.Len(t, n.Pages(), 2)

		s.Click(8, sideTabY(n, 1)+sideTabH(n)/2, 0)
		s.Frame()
		require.Same(t, replacement, n.Page())
		require.True(t, replacement.Visible())
	})

	n := rasm.Init(&Sidetabs{Tabs: []SideTab{{Title: "A", Icon: icons.Text()}, {Title: "B", Icon: icons.ObjectData()}}})
	s := coretest.New(n, 320, 160)

	defer s.Close()

	s.Frame()

	a, b := n.Pages()[0], n.Pages()[1]
	first := n.buttons[0]
	n.SetItems([]string{"Alpha", "Beta", "Extra"})
	n.SetCurrent(2)
	require.Zero(t, n.Current)

	require.True(t, n.Move(b, 0))
	require.Equal(t, icons.ObjectData(), n.ItemIcon(0))

	s.Frame()
	require.Equal(t, []string{"Beta", "Alpha"}, n.Titles())
	require.Same(t, a, n.CurrentPage())
	require.Same(t, first, n.buttons[1])
	require.Same(t, n.buttons[0], n.A11yChild(2))
	require.Same(t, first, n.A11yChild(3))
	require.Equal(t, icons.Text(), n.ItemIcon(1))
	require.Equal(t, "Alpha", rasm.As[*button.Button](first).TooltipText())

	s.Click(8, sideTabY(n, 0)+sideTabH(n)/2, 0)
	require.Same(t, b, n.CurrentPage())
}

func TestSidetabs_Detached(t *testing.T) {
	t.Run("reserved titles before first layout", func(t *testing.T) {
		n := rasm.Init(&Sidetabs{})
		n.SetItems([]string{"A", "B", "C"})

		a, b := rasm.Init(&column.Column{}), rasm.Init(&column.Column{})
		n.Add(a)
		n.Add(b)
		n.Remove(a)
		require.Equal(t, []string{"B"}, n.Titles())

		n.Add(rasm.Init(&column.Column{}))

		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()
		require.Equal(t, "B", tooltip.Of(n.buttons[0]))
		require.Equal(t, "C", tooltip.Of(n.buttons[1]))
	})

	t.Run("removed selector before layout", func(t *testing.T) {
		n := rasm.Init(&Sidetabs{Tabs: []SideTab{{Title: "A"}, {Title: "B"}}})
		s := coretest.New(n, 320, 160)

		defer s.Close()

		a11y.Install(s.Ctx)
		s.Frame()

		nodes, _ := a11y.Tree(s.Ctx, "")
		id := coretest.A11yByName(t, nodes, "B").ID

		n.Remove(n.Pages()[1])

		nodes, _ = a11y.Tree(s.Ctx, "")
		for _, node := range nodes {
			require.NotEqual(t, "B", node.Name)
		}

		require.False(t, a11y.Action(s.Ctx, &a11y.Request{ID: id, Action: a11y.Click}))
	})

	n := rasm.Init(&Sidetabs{Tabs: []SideTab{{Title: "A"}}})
	s := coretest.New(n, 320, 160)

	defer s.Close()

	s.Frame()

	for range 2 {
		removed := n.buttons[0]
		n.Remove(n.Pages()[0])
		s.Frame()
		require.Empty(t, n.buttons)
		require.Nil(t, removed.Parent())

		require.True(t, n.Add(removed))
		require.Len(t, n.Pages(), 1)
		s.Frame()
		require.Same(t, removed, n.CurrentPage())
		require.Len(t, n.buttons, 1)
		require.NotSame(t, removed, n.buttons[0])
	}
}

func TestSidetabs_SetIcons(t *testing.T) {
	n := rasm.Init(&Sidetabs{Tabs: []SideTab{{Title: "A"}, {Title: "B"}}})
	s := coretest.New(n, 320, 160)

	defer s.Close()

	s.Frame()
	require.True(t, n.Move(n.Pages()[0], 1))

	marks := []icons.Icon{icons.ObjectData(), icons.Text()}
	n.SetIcons(marks)
	s.Frame()
	require.Equal(t, marks, n.ItemIcons)
}

func TestSidetabs_SetGroups(t *testing.T) {
	n := rasm.Init(&Sidetabs{Tabs: []SideTab{{Title: "A"}, {Title: "B"}}})
	s := coretest.New(n, 320, 160)

	defer s.Close()

	s.Frame()
	require.True(t, n.Move(n.Pages()[0], 1))
	n.SetGroups([]string{"0", "1"})
	s.Frame()
	require.True(t, sideGroupStart(n, 1))
}

func TestSidetabs_Layout(t *testing.T) {
	t.Run("page wraps beside the strip", func(t *testing.T) {
		rd := rasm.NewRenderer()
		page := &text.Text{String: "one two three four five six seven eight", Wrap: true}
		n := rasm.Init(&Sidetabs{Tabs: []SideTab{{Page: page}}})
		strip, _ := sideMetrics(rd)
		_, want := rasm.Layout(page, rd, rasm.Loose(60)).Preferred()
		_, height := rasm.Layout(n, rd, rasm.Loose(60+strip)).Preferred()
		require.InDelta(t, want, height, 0.001)
	})

	n := rasm.Init(&Sidetabs{})
	s := coretest.New(n, 320, 240)

	defer s.Close()

	n.SetItems([]string{"future"})
	n.SetScroll(8)
	s.Frame()
	require.Zero(t, n.Scroll)
	require.False(t, sideOverflow(n))
	require.Zero(t, sideExtent(n))

	rd := s.Ctx.RD

	for range 4 {
		n.Add(rasm.Init(&text.Text{}))
	}

	n.SetGroups([]string{"1", "0", "1", "0"})

	_, height := rasm.Layout(n, rd, rasm.Loose(0)).Preferred()
	require.InDelta(t, 7.1*rd.LayoutUnit(), height, 0.001)
	require.Empty(t, n.buttons)
	s.Frame()
	require.Len(t, n.buttons, 4)
	require.Equal(t, "future", tooltip.Of(n.buttons[0]))

	n.Remove(n.Pages()[2])

	_, height = rasm.Layout(n, rd, rasm.Loose(0)).Preferred()
	require.InDelta(t, 5.2*rd.LayoutUnit(), height, 0.001)
	require.Len(t, n.buttons, 4)

	for len(n.Pages()) > 0 {
		n.Remove(n.Pages()[0])
	}

	_, height = rasm.Layout(n, rd, rasm.Loose(0)).Preferred()
	require.Zero(t, height)
}

func TestSidetabs_SetScroll(t *testing.T) {
	t.Run("resizing to fit stops reverse paging", func(t *testing.T) {
		n := overflowSide(rasm.NewRenderer(), 140)
		s := coretest.New(n, 200, 140)

		defer s.Close()

		n.SetScroll(40)
		rasm.Layout(n, s.Ctx.RD, rasm.Tight(200, 140)).At(s.Ctx.RD, 0, 0)
		s.Click(8, 4, 0)
		require.Zero(t, n.Scroll)
		require.Positive(t, n.offset)

		s.Resize(200, sideTotal(n)+20)
		s.Frame()
		s.Ctx.Playback.Tick(s.Now())
		s.Advance(45 * time.Millisecond)
		s.Ctx.Playback.Tick(s.Now())
		require.Zero(t, n.offset)
		require.Zero(t, n.DisplayOffset(n.Scroll))
	})

	t.Run("redrawing a new offset interrupts paging", func(t *testing.T) {
		n := overflowSide(rasm.NewRenderer(), 140)
		s := coretest.New(n, 200, 140)

		defer s.Close()

		limits := rasm.Tight(200, 140)
		rasm.Layout(n, s.Ctx.RD, limits).At(s.Ctx.RD, 0, 0)
		s.Click(8, 136, 0)
		require.Positive(t, n.Scroll)

		goal := n.Scroll

		n.Scroll = 8
		n.Redraw()
		rasm.Layout(n, s.Ctx.RD, limits).At(s.Ctx.RD, 0, 0)
		s.Advance(45 * time.Millisecond)
		s.Ctx.Playback.Tick(s.Now())
		require.Equal(t, 8, n.offset)

		n.Scroll = goal
		n.Redraw()
		rasm.Layout(n, s.Ctx.RD, limits).At(s.Ctx.RD, 0, 0)
		require.Equal(t, goal, n.offset)
	})

	t.Run("detached paging moves buttons immediately", func(t *testing.T) {
		n := overflowSide(rasm.NewRenderer(), 140)
		n.Press(&input.Event{X: n.Box().X + 8, Y: n.Box().Y + 136})
		require.Positive(t, n.Scroll)
		require.Equal(t, n.Scroll, n.offset)
	})

	t.Run("setting an offset interrupts paging", func(t *testing.T) {
		n := overflowSide(rasm.NewRenderer(), 140)
		s := coretest.New(n, 200, 140)

		defer s.Close()

		rasm.Layout(n, s.Ctx.RD, rasm.Tight(200, 140)).At(s.Ctx.RD, 0, 0)
		s.Click(8, 136, 0)
		require.Positive(t, n.Scroll)
		n.SetScroll(8)
		s.Advance(45 * time.Millisecond)
		s.Ctx.Playback.Tick(s.Now())
		require.Equal(t, 8, n.offset)
	})

	n := overflowSide(rasm.NewRenderer(), 100)
	require.Equal(t, -1, n.HoveredIndex())

	n.SetScroll(8)
	n.Placed(rasm.RendererOf(n))
	require.Equal(t, 8, n.Scroll)
	require.Zero(t, n.Current)
}

func TestSidetabs_Init(t *testing.T) {
	t.Run("initial index after removal", func(t *testing.T) {
		a, b, c := &column.Column{}, &column.Column{}, &column.Column{}
		n := &Sidetabs{Tabs: []SideTab{{Page: a}, {Page: b}, {Page: c}}, Current: 1}
		source := &movingParent{move: func() { n.Remove(a) }}
		rasm.InitBase(source, source.Component())
		require.True(t, source.Add(b))
		n.Init()
		require.Same(t, c, n.Page())
	})

	t.Run("a title change during page attachment takes precedence", func(t *testing.T) {
		page := &column.Column{}
		n := &Sidetabs{Tabs: []SideTab{{Title: "One", Page: page}, {Title: "Two"}}}
		source := &movingParent{move: func() { n.SetItems([]string{"Updated"}) }}
		rasm.InitBase(source, source.Component())
		require.True(t, source.Add(page))
		n.Init()
		require.Equal(t, []string{"Updated", ""}, n.Titles())
		require.Equal(t, "Updated", tooltip.Of(n.buttons[0]))
	})

	t.Run("literal page keeps its concrete identity", func(t *testing.T) {
		page := &text.Text{}
		n := rasm.Init(&Sidetabs{Tabs: []SideTab{{Page: page}}})
		require.Same(t, page, n.Page())
	})

	for _, tc := range []struct {
		name    string
		inspect bool
	}{
		{"detach moves earlier page", false},
		{"inspect before moving earlier page", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := rasm.Init(&column.Column{}), rasm.Init(&column.Column{})
			other := rasm.Init(&column.Column{})
			parent := &movingParent{move: func() {
				if tc.inspect {
					require.Len(t, rasm.As[*Sidetabs](a.Parent()).Pages(), 1)
				}

				other.Add(a)
			}}
			rasm.InitBase(parent, parent.Component())
			parent.Add(b)

			n := rasm.Init(&Sidetabs{
				Tabs: []SideTab{{Title: "A", Page: a}, {
					Title: "B", Page: b, Icon: icons.Modifier(), Group: true,
				}},
			})
			require.Len(t, n.buttons, 1)

			selector := n.buttons[0]
			s := coretest.New(n, 320, 160)

			defer s.Close()

			s.Frame()
			require.Same(t, b, n.Page())
			require.Equal(t, []string{"B"}, n.Titles())
			require.Equal(t, []string{"1"}, n.Groups)
			require.Equal(t, []icons.Icon{icons.Modifier()}, n.ItemIcons)
			require.Len(t, n.buttons, 1)
			require.Same(t, selector, n.buttons[0])
			require.Equal(t, "B", tooltip.Of(n.buttons[0]))
		})
	}

	t.Run("one selector per attached page", func(t *testing.T) {
		page := rasm.Init(&column.Column{})
		n := rasm.Init(&Sidetabs{Tabs: []SideTab{{Title: "A", Page: page}, {Title: "B", Page: page}}})
		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()
		require.Len(t, n.buttons, 1)
		require.Same(t, page, n.Page())
	})

	t.Run("mounted page rejected", func(t *testing.T) {
		page := rasm.Init(&column.Column{})
		s := coretest.New(page, 320, 160)

		defer s.Close()

		n := rasm.Init(&Sidetabs{Tabs: []SideTab{{Title: "A", Page: page}}})
		require.Empty(t, n.Pages())
		require.Empty(t, n.buttons)
	})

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
			page := rasm.Init(&text.Text{String: "second"})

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

func TestSidetabs_Placed(t *testing.T) {
	t.Run("nested dismissal shifts a hidden page popup below the original boundary", func(t *testing.T) {
		strip, owner := grabStrip(true, nil, nil)
		sibling := rasm.Init(&text.Text{String: "sibling"})
		s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{sibling, owner}}), 320, 320)

		defer s.Close()

		s.Frame()

		page := strip.CurrentPage()
		lower := rasm.Init(&column.Column{})
		replacement := rasm.Init(&column.Column{})
		middle := &cleanupPopup{close: func() {
			s.Ctx.Popups.Open(replacement, page, lower)
			require.Same(t, &replacement.Base, s.Ctx.Popups.At(1))
		}}
		top := &cleanupPopup{close: func() {
			sibling.SetLayoutHidden(true)
			require.Same(t, &replacement.Base, s.Ctx.Popups.At(0))
		}}

		s.Ctx.Popups.Open(lower, sibling, nil)
		s.Ctx.Popups.Open(rasm.InitBase(middle), page, lower)
		s.Ctx.Popups.Open(rasm.InitBase(top), page, middle)
		strip.Select(1)
		s.Ctx.Layout()

		require.Zero(t, s.Ctx.Popups.Len())
		require.Nil(t, replacement.Ctx())
	})

	t.Run("nested popup redirects focus above a departing parent", func(t *testing.T) {
		strip, owner := grabStrip(true, nil, nil)
		s := coretest.New(owner, 320, 160)

		defer s.Close()

		s.Frame()

		old := strip.CurrentPage()
		lower := rasm.Init(&column.Column{})
		field := rasm.Init(&textfield.TextField{})
		top := &cleanupPopup{close: func() {
			strip.Select(2)
			s.Ctx.Layout()
			s.Ctx.Popups.Open(field, strip.CurrentPage(), lower)
			s.Ctx.FocusNode(field)
			require.Same(t, &field.Base, s.Focus())
		}}

		s.Ctx.Popups.Open(lower, old, nil)
		s.Ctx.Popups.Open(rasm.InitBase(top), old, lower)
		strip.Select(1)
		s.Ctx.Layout()

		require.Nil(t, lower.Ctx())
		require.Equal(t, 1, s.Ctx.Popups.Len())
		require.Same(t, &field.Base, s.Ctx.Popups.At(0))
		require.Same(t, strip.Pages()[2], s.Ctx.Popups.Owner(0))
		require.Same(t, &field.Base, s.Focus())
		s.Key("y", "y", 0)
		require.Equal(t, "y", field.Edit.Text)
	})

	for _, tc := range []struct {
		name string
		side bool
		from int
	}{
		{"tabs forward", false, 0},
		{"tabs backward", false, 1},
		{"sidetabs forward", true, 0},
		{"sidetabs backward", true, 1},
	} {
		t.Run(tc.name+" commit focuses selected page", func(t *testing.T) {
			next := rasm.Init(&textfield.TextField{})
			old := rasm.Init(&textfield.TextField{OnChange: func(string) {
				next.Ctx().FocusNode(next)
			}})
			fields := [2]rasm.Widget{old, next}
			strip, owner := grabStrip(tc.side, fields[tc.from], fields[1-tc.from])
			strip.Remove(strip.Pages()[1])
			strip.SetCurrent(tc.from)

			s := coretest.New(owner, 320, 160)

			defer s.Close()

			s.Frame()
			require.False(t, next.Visible())
			s.Ctx.FocusNode(old)
			s.Key("x", "x", 0)
			strip.Select(1 - tc.from)
			s.Ctx.Layout()

			require.Equal(t, "x", old.Text)
			require.Same(t, &next.Base, s.Focus())
			s.Key("y", "y", 0)
			require.Equal(t, "y", next.Edit.Text)
		})
	}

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
			field := rasm.Init(&textfield.TextField{})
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

	for _, tc := range []struct {
		name  string
		side  bool
		hover bool
	}{
		{"tabs touch", false, false},
		{"sidetabs touch", true, false},
		{"tabs hover", false, true},
		{"sidetabs hover", true, true},
	} {
		t.Run(tc.name+" platform IME result keeps pending composition on focus transfer", func(t *testing.T) {
			field := &touchField{}

			next := rasm.Init(&textfield.TextField{Text: "B"})
			_, owner := grabStrip(tc.side, rasm.Init(&column.Column{Content: []rasm.Widget{field, next}}), nil)
			s := coretest.New(owner, 320, 160)

			defer s.Close()

			field.layer.close = func() {
				s.Ctx.FocusNode(next)
			}

			s.Frame()
			s.Ctx.FocusNode(field)
			require.True(t, field.showOverlay(s, tc.hover))
			s.Ctx.IME.Event(rasm.ImeCompositionStart, nil)
			s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Result: "界", Composite: "面"})

			require.Same(t, &next.Base, s.Focus())
			require.Equal(t, "B", next.Edit.Text)
			require.Equal(t, "界面", field.Text)
		})

		t.Run(tc.name+" IME commit precedes overlay focus transfer", func(t *testing.T) {
			field := &touchField{}

			next := rasm.Init(&textfield.TextField{Text: "B"})
			strip, owner := grabStrip(tc.side, field, next)
			s := coretest.New(owner, 320, 160)

			defer s.Close()

			field.layer.close = func() {
				s.Ctx.FocusNode(next)
			}

			s.Frame()
			s.Ctx.FocusNode(field)
			s.Key("x", "x", 0)

			require.True(t, field.showOverlay(s, tc.hover))
			s.Ctx.IME.Event(rasm.ImeCompositionStart, nil)
			s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Composite: "文"})
			require.True(t, s.Ctx.IME.Composing())
			strip.Select(2)
			s.Ctx.Layout()

			require.Nil(t, field.Edit)
			require.Same(t, &next.Base, s.Focus())
			require.NotNil(t, next.Edit)
			require.Equal(t, [2]string{"x文", "B"}, [2]string{field.Text, next.Edit.Text})
		})
	}

	t.Run("direct EndEdit saves the draft before hover destruction restarts editing", func(t *testing.T) {
		field := &touchField{Text: "A"}

		_, owner := grabStrip(true, field, nil)
		s := coretest.New(owner, 320, 160)

		defer s.Close()

		field.layer.close = func() {
			field.Activate()
			s.Key("y", "y", 0)
		}

		s.Frame()
		s.Ctx.FocusNode(field)
		s.Key("x", "x", 0)
		require.True(t, field.showOverlay(s, true))
		s.Ctx.IME.Event(rasm.ImeCompositionStart, nil)
		s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Composite: "文"})
		s.Ctx.EndEdit(true)

		require.Equal(t, "x文", field.Text)
		require.Same(t, &field.Base, s.Focus())
		require.NotNil(t, field.Edit)
		require.Equal(t, "y", field.Edit.Text)
	})

	for _, name := range []string{"tabs", "sidetabs"} {
		t.Run(name+" live IME result switches pages with pending composition", func(t *testing.T) {
			var (
				changes []string
				strip   *tabs.Strip
				s       *coretest.Session
			)

			field := rasm.Init(&textfield.TextField{Live: true, OnChange: func(value string) {
				changes = append(changes, value)

				strip.Select(1)
				s.Ctx.Layout()
			}})

			strip, owner := grabStrip(name == "sidetabs", field, nil)

			s = coretest.New(owner, 320, 160)

			defer s.Close()

			s.Frame()
			s.Ctx.FocusNode(field)
			s.Ctx.IME.Event(rasm.ImeCompositionStart, nil)
			s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Result: "界", Composite: "面"})

			require.False(t, field.Visible())
			require.Nil(t, s.Focus())
			require.Equal(t, "界面", field.Text)
			require.Equal(t, []string{"界", "界面"}, changes)
		})

		t.Run(name+" hover destruction restarts a deferred edit after IME commit", func(t *testing.T) {
			field := &touchField{Text: "A"}

			strip, owner := grabStrip(name == "sidetabs", field, nil)
			s := coretest.New(owner, 320, 160)

			defer s.Close()

			field.layer.close = func() {
				strip.Select(0)
				s.Ctx.Layout()
				field.Activate()
				s.Key("y", "y", 0)
			}

			s.Frame()
			s.Ctx.FocusNode(field)
			s.Key("x", "x", 0)
			require.True(t, field.showOverlay(s, true))
			s.Ctx.IME.Event(rasm.ImeCompositionStart, nil)
			s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Composite: "文"})
			strip.Select(1)
			s.Ctx.Layout()

			require.Same(t, &field.Base, s.Focus())
			require.NotNil(t, field.Edit)
			require.Equal(t, "y", field.Edit.Text)
			require.Equal(t, "x文", field.Text)
		})

		t.Run(name+" touch overlay destruction restarts a deferred edit", func(t *testing.T) {
			var changes []string

			field := &touchField{Text: "A", OnChange: func(value string) {
				changes = append(changes, value)
			}}

			strip, owner := grabStrip(name == "sidetabs", field, nil)
			s := coretest.New(owner, 320, 160)

			defer s.Close()

			field.layer.close = func() {
				strip.Select(0)
				s.Ctx.Layout()
				s.Ctx.FocusNode(field)
				s.Key("y", "y", 0)
			}

			s.Frame()
			s.Ctx.FocusNode(field)
			s.Key("x", "x", 0)
			require.Empty(t, changes)
			require.True(t, s.Ctx.ShowTouchOverlay())
			strip.Select(1)
			s.Ctx.Layout()

			require.Equal(t, []string{"x"}, changes)
			require.Equal(t, "x", field.Text)
			require.Same(t, &field.Base, s.Focus())
			require.NotNil(t, field.Edit)
			require.Equal(t, "y", field.Edit.Text)
		})

		t.Run(name+" live IME commit restarts the same field", func(t *testing.T) {
			var (
				field *textfield.TextField
				strip *tabs.Strip
			)

			field = rasm.Init(&textfield.TextField{Live: true, OnChange: func(value string) {
				require.Equal(t, "文", value)
				strip.Select(0)
				field.Ctx().Layout()
				field.Activate()
			}})

			strip, owner := grabStrip(name == "sidetabs", field, nil)
			s := coretest.New(owner, 320, 160)

			defer s.Close()

			s.Frame()
			s.Ctx.FocusNode(field)

			original := field.Edit

			s.Ctx.IME.Event(rasm.ImeCompositionStart, nil)
			s.Ctx.IME.Event(rasm.ImeComposition, &rasm.ImeEvent{Composite: "文"})
			require.True(t, s.Ctx.IME.Composing())
			strip.Select(1)
			s.Ctx.Layout()

			require.Equal(t, "文", field.Text)
			require.True(t, field.Visible())
			require.Same(t, &field.Base, s.Focus())
			require.NotNil(t, field.Edit)
			require.NotSame(t, original, field.Edit)
			require.False(t, s.Ctx.IME.Composing())
		})

		t.Run(name+" external grab reselects the departing page", func(t *testing.T) {
			field := rasm.Init(&textfield.TextField{Text: "A"})
			grab := &externalGrab{}
			rasm.InitBase(grab)

			strip, owner := grabStrip(name == "sidetabs", field, nil)
			s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{grab, owner}}), 320, 320)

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
			s.Press(grab.Box().X+5, grab.Box().Y+5, 0)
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
			first := rasm.Init(&text.Text{String: "first"})
			next := rasm.Init(&textfield.TextField{Text: "B"})
			grab := &externalGrab{}
			rasm.InitBase(grab)

			strip, owner := grabStrip(tc.side, nil, next)
			old := strip.CurrentPage()

			grab.forget = func(page *rasm.Base) {
				require.NotSame(t, &next.Base, page)

				if page == old {
					selected := strip.CurrentPage()

					require.True(t, strip.Move(next, 1))
					require.Same(t, selected, strip.CurrentPage())
					strip.SetCurrent(1)
					owner.Ctx().Layout()

					if tc.focus {
						owner.Ctx().FocusNode(next)
						require.Same(t, &next.Base, owner.Ctx().Focus)
					}

					first.FontScale = 2
					first.Redraw()
				}
			}

			s := coretest.New(rasm.Init(&column.Column{Content: []rasm.Widget{first, grab, owner}}), 320, 320)

			defer s.Close()

			s.Frame()

			height := first.Box().H

			s.Press(grab.Box().X+5, grab.Box().Y+5, 0)
			require.Same(t, &grab.Base, s.Ctx.Grab)
			strip.Select(1)
			s.Ctx.Layout()
			require.Same(t, &next.Base, strip.CurrentPage())
			require.True(t, next.Visible())

			if tc.focus {
				require.Same(t, &next.Base, s.Focus())
			}

			require.Greater(t, first.Box().H, height)
			require.Same(t, &grab.Base, s.Ctx.Grab)
			require.False(t, s.Ctx.LayoutDirty)
		})
	}

	t.Run("popup cleanup excludes departing button", func(t *testing.T) {
		n := rasm.Init(&Sidetabs{Tabs: make([]SideTab, 2)})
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
		n := rasm.Init(&Sidetabs{Tabs: make([]SideTab, 3), Current: 2})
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
		n := rasm.Init(&Sidetabs{Tabs: make([]SideTab, 3)})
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
		require.Positive(t, pages[2].Box().W)

		for _, b := range n.buttons {
			require.True(t, b.Visible())
		}
	})

	t.Run("replace page after layout", func(t *testing.T) {
		old := rasm.Init(&text.Text{String: "old"})
		last := rasm.Init(&text.Text{String: "last"})
		n := rasm.Init(&Sidetabs{Tabs: []SideTab{{Page: old}, {Page: last}}})
		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()
		n.Remove(old)
		require.Equal(t, []*rasm.Base{&last.Base}, n.Pages())

		replacement := rasm.Init(&text.Text{String: "replacement"})
		require.True(t, n.AddAt(replacement, 0))
		n.Select(1)
		s.Frame()
		require.Same(t, last, n.Page())
		require.True(t, last.Visible())
		require.False(t, replacement.Visible())

		other := rasm.Init(&Sidetabs{})
		require.True(t, other.Add(replacement))
		require.Equal(t, []*rasm.Base{&last.Base}, n.Pages())
		require.True(t, n.AddAt(replacement, 0))
		require.Same(t, last, n.Page())
	})

	t.Run("remove page and control before first layout", func(t *testing.T) {
		page := rasm.Init(&text.Text{String: "kept"})
		removed := rasm.Init(&text.Text{String: "removed"})
		next := rasm.Init(&text.Text{String: "next"})
		n := rasm.Init(&Sidetabs{Tabs: []SideTab{{Page: page}, {Page: removed}, {Page: next}}})
		n.Remove(removed)
		require.Equal(t, []*rasm.Base{&page.Base, &next.Base}, n.Pages())

		button := n.buttons[0]
		n.Remove(button)
		require.Equal(t, []*rasm.Base{&page.Base, &next.Base}, n.Pages())
		require.NotContains(t, n.buttons, button)

		s := coretest.New(n, 320, 160)

		defer s.Close()

		s.Frame()
		require.Positive(t, page.Box().W)
		require.Zero(t, button.Box().W)
		require.True(t, n.buttons[0].Visible())
		s.Click(8, sideTabY(n, 1)+sideTabH(n)/2, 0)
		require.Same(t, next, n.Page())
	})

	t.Run("commit removes a page before the buttons", func(t *testing.T) {
		var n *Sidetabs

		removed := rasm.Init(&text.Text{String: "removed"})
		field := rasm.Init(&textfield.TextField{Text: "A", OnChange: func(string) {
			n.Remove(removed)
		}})

		n = rasm.Init(&Sidetabs{Tabs: []SideTab{{Page: field}, {}, {Page: removed}}})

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

	field := rasm.Init(&textfield.TextField{Text: "A", Live: true})
	n := rasm.Init(&Sidetabs{Tabs: []SideTab{{Page: field}, {}}})
	s := coretest.New(n, 320, 160)

	defer s.Close()

	s.Frame()
	s.Press(field.Box().X+5, field.Box().Y+5, 0)
	require.Same(t, &field.Base, s.Ctx.Grab)
	s.Ctx.Popups.Open(rasm.Init(&text.Text{String: "popup"}), field, nil)
	require.Equal(t, 1, s.Ctx.Popups.Len())

	n.Select(1)
	s.Frame()
	require.Nil(t, s.Ctx.Grab)
	require.Nil(t, s.Focus())
	require.Zero(t, s.Ctx.Popups.Len())
	s.Release(field.Box().X+5, field.Box().Y+5, 0)
	require.Nil(t, s.Focus())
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
			s.Motion(n.Box().X+sideBarW(n)/2, y+sideTabH(n)/2, 0)
			s.Advance(time.Second)
			s.Frame()

			require.True(t, tooltip.Visible(s.Ctx))
			require.IsType(t, &button.Button{}, s.Ctx.Hover.Widget())
			require.Equal(t, page.Title, tooltip.Of(s.Ctx.Hover))

			tip := tooltip.Rect(s.Ctx)
			require.GreaterOrEqual(t, tip.Min.Y, y+sideTabH(n))
			require.Less(t, tip.Min.Y, y+2*sideTabH(n))

			before := n.Current
			s.Press(n.Box().X+sideBarW(n)/2, y+sideTabH(n)/2, 0)
			require.Equal(t, before, n.Current)
			s.Release(n.Box().X+sideBarW(n)/2, y+sideTabH(n)/2, 0)
			require.Equal(t, i, n.Current)
		})
	}

	n.Select(len(pages))
	require.Equal(t, len(pages)-1, n.Current)
}

func TestSidetabs_Wheel(t *testing.T) {
	rd := rasm.NewRenderer()
	n := overflowSide(rd, 100)
	require.Greater(t, sideExtent(n), n.Box().H)

	bar := &input.Event{X: n.Box().X + 2, Y: n.Box().Y + 30}

	bar.Delta = -1
	require.Equal(t, 1, n.Wheel(bar))
	require.Positive(t, n.Scroll)
	require.Zero(t, n.Current)

	ctrl := &input.Event{X: n.Box().X + 2, Y: n.Box().Y + 30, Mods: input.Ctrl, Delta: -1}
	n.Wheel(ctrl)

	require.Equal(t, 1, n.Current)

	tall := overflowSide(rd, 2000)
	tall.Wheel(bar)
	require.Zero(t, tall.Scroll)
	require.Equal(t, 1, tall.Current) // today's behaviour: the bar cycles tabs
}

func TestSidetabs_Press(t *testing.T) {
	t.Run("release over chevron without a motion event", func(t *testing.T) {
		n := rasm.Init(&Sidetabs{Tabs: make([]SideTab, 12)})
		s := coretest.New(n, 200, 140)

		defer s.Close()

		rasm.Layout(n, s.Ctx.RD, rasm.Tight(200, 140)).At(s.Ctx.RD, 0, 0)

		y := n.Box().Y + n.Box().H - sideChevronH(n)
		s.Press(8, y-1, 0)
		require.IsType(t, &button.Button{}, s.Ctx.Grab.Widget())

		clicked := false

		s.Ctx.Trace = &rasm.Trace{Event: func(_ *rasm.Base, e rasm.Event) {
			clicked = clicked || e.EventKind() == rasm.BuiltinKind(rasm.EvClick)
		}}
		s.Release(8, y+1, 0)
		require.Zero(t, n.Current)
		require.False(t, clicked)
	})

	t.Run("cancel paging keeps icons on the selected strip", func(t *testing.T) {
		n := overflowSide(rasm.NewRenderer(), 140)
		s := coretest.New(n, 200, 140)

		defer s.Close()

		rasm.Layout(n, s.Ctx.RD, rasm.Tight(200, 140)).At(s.Ctx.RD, 0, 0)
		s.Click(8, 136, 0)
		s.Ctx.Playback.Tick(s.Now())
		s.Advance(45 * time.Millisecond)
		s.Ctx.Playback.Tick(s.Now())
		require.Less(t, n.offset, n.Scroll)

		s.Ctx.Playback.CancelOwner(n)
		require.Equal(t, sideTabYS(n, 0), n.buttons[0].Box().Y)
	})

	t.Run("Release over chevron", func(t *testing.T) {
		n := rasm.Init(&Sidetabs{Tabs: make([]SideTab, 12)})
		s := coretest.New(n, 200, 140)

		defer s.Close()

		s.Ctx.Playback.Tick(s.Now())
		s.Frame()
		rasm.Layout(n, s.Ctx.RD, rasm.Tight(200, 140)).At(s.Ctx.RD, 0, 0)
		s.Ctx.Playback.Tick(s.Now())
		s.Frame()
		require.True(t, sideOverflow(n))

		y := n.Box().Y + n.Box().H - sideChevronH(n)
		s.Press(n.Box().X+8, y-1, 0)
		require.IsType(t, &button.Button{}, s.Ctx.Grab.Widget())
		s.Motion(n.Box().X+8, y+1, 0)
		n.Placed(s.Ctx.RD)
		s.Release(n.Box().X+8, y+1, 0)
		require.Zero(t, n.Current)
	})

	rd := rasm.NewRenderer()
	n := overflowSide(rd, 140)
	s := coretest.New(n, 200, 140)

	defer s.Close()

	s.Ctx.Playback.Tick(s.Now())
	s.Frame()
	rasm.Layout(n, s.Ctx.RD, rasm.Tight(200, 140)).At(s.Ctx.RD, 0, 0)
	s.Ctx.Playback.Tick(s.Now())
	s.Frame()
	require.False(t, s.Ctx.Animating())
	s.Click(8, 136, 0)

	goal := n.Scroll
	require.Positive(t, goal)
	s.Ctx.Playback.Tick(s.Now())
	s.Frame()

	require.Equal(t, sideTabY(n, 0), sideTabYS(n, 0))
	s.Advance(45 * time.Millisecond)
	s.Ctx.Playback.Tick(s.Now())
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

func TestSideReveal(t *testing.T) {
	n := rasm.Init(&Sidetabs{Tabs: make([]SideTab, 12)})
	s := coretest.New(n, 320, 100)

	defer s.Close()

	s.Frame()
	rasm.Layout(n, s.Ctx.RD, rasm.Tight(320, 100)).At(s.Ctx.RD, 0, 0)
	require.True(t, sideOverflow(n))

	last := rasm.Init(&text.Text{String: "last"})
	require.True(t, n.Add(last))
	n.SelectTab(12)
	rasm.Layout(n, s.Ctx.RD, rasm.Tight(320, 100)).At(s.Ctx.RD, 0, 0)

	require.Same(t, last, n.Page())
	requireSideVisible(t, n, 12)

	b := n.buttons[12]
	require.Positive(t, b.Box().H)
	require.Same(t, b, n.Hit(b.Box().X+b.Box().W/2, b.Box().Y+b.Box().H/2))
}

func TestSideBarW(t *testing.T) {
	rd := rasm.NewRenderer()
	n := overflowSide(rd, 100)
	total := sideExtent(n)
	n.SelectTab(11)
	require.Equal(t, total-n.Box().H, n.Scroll)
	requireSideVisible(t, n, 11)
	n.SelectTab(0)
	require.Zero(t, n.Scroll)

	bw := sideBarW(n)
	n.Press(&input.Event{X: n.Box().X + bw/2, Y: n.Box().Y + n.Box().H - 2})
	require.Positive(t, n.Scroll)
	require.Zero(t, n.Current)

	mid := n.Scroll
	n.Press(&input.Event{X: n.Box().X + bw/2, Y: n.Box().Y + 2})
	require.Less(t, n.Scroll, mid)

	n.Scroll = 100000
	n.Placed(rd)
	require.Equal(t, total-n.Box().H, n.Scroll)

	layoutRD := rasm.RendererOf(n)
	rasm.Layout(n, layoutRD, rasm.Tight(float32(n.Box().W), 2000)).At(layoutRD, float32(n.Box().X), float32(n.Box().Y))
	n.Placed(rd)
	require.Zero(t, n.Scroll)
}

func TestSidetabs_DrawTree(t *testing.T) {
	rd := rasm.NewRenderer()
	r := coretest.Frame(rd, 300, 300)
	fillSentinel(r, 300, 300)

	sentinel := pixel(r, 0, 0)
	n := overflowSide(rd, 100)

	layoutRD := rasm.RendererOf(n)
	rasm.Layout(n, layoutRD, rasm.Tight(float32(n.Box().W), float32(n.Box().H))).At(layoutRD, 20, 20)

	rd.Bounds = n.Box()
	n.DrawTree(rd)

	for y := n.Box().Y + n.Box().H; y < 300; y++ {
		for x := n.Box().X; x < n.Box().X+sideBarW(n); x++ {
			require.Equal(t, sentinel, pixel(r, x, y), "x=%d y=%d", x, y)
		}
	}
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func overflowSide(rd *rasm.Renderer, h int) *Sidetabs {
	n := rasm.Init(&Sidetabs{Tabs: make([]SideTab, 12)})

	rasm.Layout(n, rd, rasm.Tight(200, float32(h))).At(rd, 5, 10)

	return n
}

func (p *removingPopup) Destroy() {
	p.remove()
}

func sideGap(n *Sidetabs) int {
	return scalar.IRound(0.5 * rasm.RendererOf(n).LayoutUnit())
}

func (p *movingParent) Detached(*rasm.Base) {
	p.move()
}

func sideExtent(n *Sidetabs) int {
	if len(n.buttons) == 0 {
		return 0
	}

	return sideTabY(n, len(n.buttons)-1) - n.Box().Y + sideTabH(n) + sideGap(n)
}

func sideTabYS(n *Sidetabs, i int) int {
	return sideTabY(n, i) - sideOff(n)
}

func requireSideVisible(t *testing.T, n *Sidetabs, i int) {
	t.Helper()

	y := sideTabY(n, i) - n.Scroll
	require.GreaterOrEqual(t, y, n.Box().Y)
	require.LessOrEqual(t, y+sideTabH(n), n.Box().Y+n.Box().H)
}

func (p *cleanupPopup) Destroy() {
	p.close()
}

func (*cleanupPopup) PlaceHover(*rasm.Renderer) {}

func (f *touchField) Init() {
	f.InitFor(f)
}

func (f *touchField) TouchOverlay() rasm.Widget {
	return rasm.InitBase(&f.layer)
}

func (*touchField) HasHoverOverlay() bool {
	return true
}

func (f *touchField) HoverOverlay(*rasm.Base, bool) rasm.HoverLayer {
	rasm.InitBase(&f.layer)

	return &f.layer
}

func (f *touchField) showOverlay(s *coretest.Session, hover bool) bool {
	if !hover {
		return s.Ctx.ShowTouchOverlay()
	}

	s.Motion(f.Box().X+5, f.Box().Y+5, 0)
	s.Ctx.StartHover(true)

	return s.Ctx.HoverLayer() == &f.layer.Base
}

func (*externalGrab) Metadata() rasm.Metadata {
	return rasm.Metadata{Flags: rasm.ClsInteractive}
}

func (g *externalGrab) ForgetDrag(page *rasm.Base) {
	g.forget(page)
}

func grabStrip(side bool, first, last rasm.Widget) (*tabs.Strip, *rasm.Base) {
	if side {
		n := rasm.Init(&Sidetabs{Tabs: []SideTab{{Page: first}, {}, {Page: last}}})

		return &n.Strip, &n.Base
	}

	n := rasm.Init(&tabs.Tabs{Tabs: []tabs.Tab{{Page: first}, {}, {Page: last}}})

	return &n.Strip, &n.Base
}

func fillSentinel(r *gpu.Raster, w, h int) {
	r.FillRect(0, 0, float32(w), float32(h), [4]float32{1, 0, 1, 1})
}
