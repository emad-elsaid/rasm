// SPDX-License-Identifier: GPL-3.0-or-later

package sidebar

import (
	"fmt"
	"image"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/emad-elsaid/rasm/widgets/text"
	"github.com/stretchr/testify/require"
)

func TestSidebar_Layout(t *testing.T) {
	rd := rasm.NewRenderer()
	label := &text.Text{String: "one two three four five six seven eight", Wrap: true}
	n := rasm.Init(&Sidebar{Content: []rasm.Widget{label}})
	_, height := rasm.Layout(n, rd, rasm.Loose(60+2*rd.LayoutPad())).Preferred()
	_, want := rasm.Layout(label, rd, rasm.Loose(60)).Preferred()
	require.InDelta(t, want+0.2*rd.LayoutUnit(), height, 0.001)
}

func TestSidebarCategories(t *testing.T) {
	regionSetup()

	t.Run("LastCategory", func(t *testing.T) {
		s := rasm.Init(&Sidebar{})
		for i := range 33 {
			p := rasm.Init(&panel.Panel{})

			p.Category = fmt.Sprintf("Tab %d", i)
			s.Add(p)
		}

		s.SetCurrent(32)
		require.Equal(t, 32, s.Current)
		require.Equal(t, "Tab 32", sidebarActive(s, sidebarCategories(s)))
	})

	s := rasm.Init(&Sidebar{})

	for _, spec := range []struct {
		cat    string
		pinned bool
	}{
		{"Item", false}, {"Tool", false}, {"Item", false}, {"View", true},
	} {
		p := rasm.Init(&panel.Panel{})

		p.Category = spec.cat
		p.Pinned = spec.pinned
		s.Add(p)
	}

	cats := sidebarCategories(s)
	require.Equal(t, []string{"Item", "Tool", "View"}, cats)
	require.InDelta(t, rasm.RendererOf(s).LayoutUnit(), sidebarTabsW(rasm.RendererOf(s), s), 0)
	require.True(t, s.TabsVisible())

	s.Current = 99
	require.Equal(t, "View", sidebarActive(s, cats))

	s.Current = -5
	require.Equal(t, "Item", sidebarActive(s, cats))

	active := sidebarActive(s, cats)
	require.True(t, inSidebarActive(s.ChildBase(0), active))
	require.False(t, inSidebarActive(s.ChildBase(1), active))
	require.True(t, inSidebarActive(s.ChildBase(3), active)) // pinned shows under any tab
}

func TestSidebarTabsW(t *testing.T) {
	regionSetup()

	s := rasm.Init(&Sidebar{})
	s.Add(rasm.Init(&panel.Panel{}))
	s.Add(rasm.Init(&panel.Panel{}))

	rasm.As[*panel.Panel](s.Child(1)).Category = ""

	require.Len(t, sidebarCategories(s), 1)
	require.Zero(t, sidebarTabsW(rasm.RendererOf(s), s))
	require.False(t, s.TabsVisible())
	require.Nil(t, mustTabRects(s))
	require.False(t, (*Sidebar)(nil).TabsVisible())
}

func TestSidebarTabRects(t *testing.T) {
	regionSetup()

	rd := rasm.NewRenderer()
	s := rasm.Init(&Sidebar{})

	for _, c := range []string{"Item", "Tool", "View"} {
		p := rasm.Init(&panel.Panel{})

		p.Category = c
		s.Add(p)
	}

	layoutRD := rasm.RendererOf(s)
	rasm.Layout(s, layoutRD, rasm.Tight(200, 300)).At(layoutRD, 100, 50)

	rects, cats := sidebarTabRects(rd, s)
	require.Equal(t, []string{"Item", "Tool", "View"}, cats)
	require.Len(t, rects, 3)

	pad := int(scalar.FloorF(4*rd.Scale() + 0.5))
	padText := int(scalar.FloorF(6*rd.Scale()+0.5)) + 2*max(1, int(rd.Scale()+0.5))

	xmax := s.Box().X + s.Box().W
	for i, r := range rects {
		require.Equal(t, xmax-scalar.IRound(sidebarTabsW(rasm.RendererOf(s), s)), r.Min.X)
		require.Equal(t, xmax-3, r.Max.X)

		tw := int(scalar.FloorF(rd.TextWidth(cats[i], false) + 0.5))
		require.Equal(t, tw+2*padText, r.Dy())

		if i == 0 {
			require.Equal(t, s.Box().Y+pad, r.Min.Y)
		} else {
			require.Equal(t, rects[i-1].Max.Y+pad, r.Min.Y)
		}
	}

	// the hit test is the same rects
	r := rects[1]
	require.Equal(t, 1, sidebarTabAt(rd, s, r.Min.X+1, r.Min.Y+1))
	require.Equal(t, -1, sidebarTabAt(rd, s, s.Box().X+10, s.Box().Y+10))
}

func TestSidebar_Wheel(t *testing.T) {
	regionSetup()

	s := rasm.Init(&Sidebar{})

	for _, c := range []string{"Item", "Tool", "View"} {
		p := rasm.Init(&panel.Panel{})

		p.Category = c
		s.Add(p)
	}

	root := rasm.Init(&column.Column{})
	root.Add(s)

	ctx := rasm.NewContext(root)

	rd := rasm.RendererOf(s)
	rasm.Layout(s, rd, rasm.Tight(200, 300)).At(rd, 0, 0)

	var events []float64

	ctx.Tap = func(e rasm.Event) {
		if change, ok := e.(rasm.ChangeEvent); ok {
			events = append(events, change.A)
		}
	}

	rects, _ := sidebarTabRects(ctx.RD, s)

	require.Equal(t, 1, s.Press(&input.Event{X: rects[1].Min.X + 1, Y: rects[1].Min.Y + 1}))
	require.Equal(t, 1, s.Current)
	require.Equal(t, []float64{1}, events)

	// Ctrl+wheel cycles, plain wheel does not
	require.Zero(t, s.Wheel(&input.Event{Delta: 1}))
	require.Equal(t, 1, s.Wheel(&input.Event{Delta: 1, Mods: input.Ctrl}))
	require.Equal(t, 0, s.Current) // up = previous, wrapping back
	require.Equal(t, []float64{1, 0}, events)
	require.Equal(t, 1, s.Wheel(&input.Event{Delta: -1, Mods: input.Ctrl}))
	require.Equal(t, 1, s.Current)
}

func TestSidebar_Press(t *testing.T) {
	t.Run("PanelPin", func(t *testing.T) {
		pinned := false
		pinPanel := rasm.Init(&panel.Panel{
			Title:    text.Text{String: "Pin"},
			Category: "One",
			OnPin:    func(v bool) { pinned = v },
			Content:  []rasm.Widget{rasm.Init(&text.Text{String: "pin"})},
		})
		other := rasm.Init(
			&panel.Panel{
				Title:    text.Text{String: "Other"},
				Category: "Two",
				Content:  []rasm.Widget{rasm.Init(&text.Text{String: "other"})},
			},
		)
		pinSide := rasm.Init(&Sidebar{Content: []rasm.Widget{pinPanel, other}})
		s := coretest.New(pinSide, 240, 300)

		defer s.Close()

		s.Ctx.SetAnimations(false)
		s.Click(pinPanel.Box().X+5, pinPanel.Box().Y+5, input.Shift)

		require.True(t, pinned)
		require.True(t, pinPanel.Pinned)
	})

	t.Run("SidebarTabs", func(t *testing.T) {
		sideChanged := -1
		sb := rasm.Init(&Sidebar{
			Current:  1,
			OnChange: func(i int) { sideChanged = i },
			Content: []rasm.Widget{
				rasm.Init(
					&panel.Panel{
						Title:    text.Text{String: "A"},
						Category: "One",
						Content:  []rasm.Widget{rasm.Init(&text.Text{String: "a"})},
					},
				),
				rasm.Init(
					&panel.Panel{
						Title:    text.Text{String: "B"},
						Category: "Two",
						Content:  []rasm.Widget{rasm.Init(&text.Text{String: "b"})},
					},
				),
				rasm.Init(&panel.Panel{Title: text.Text{String: "C"}, Category: "Two", Pinned: true}),
			},
		})
		require.Equal(t, "sidebar", sb.Type())
		require.Equal(t, 4, sb.ChildCount())
		require.Same(t, &sb.caption, sb.Child(3))
		require.Equal(t, 1, sb.Current)
		require.Equal(t, "One", rasm.As[*panel.Panel](sb.Child(0)).Category)
		require.Equal(t, "Two", rasm.As[*panel.Panel](sb.Child(1)).Category)
		require.True(t, rasm.As[*panel.Panel](sb.Child(2)).Pinned)

		sb.SetCurrent(0)
		require.Equal(t, 0, sb.Current)
		sb.SetCurrent(1) // restore for the tab click below

		s := coretest.New(sb, 240, 300)
		defer s.Close()

		s.Ctx.SetAnimations(false)
		s.Click(sb.Box().X+sb.Box().W-10, sb.Box().Y+10, 0)
		require.Equal(t, 0, sideChanged)
		require.Equal(t, 0, sb.Current)
	})
}

func regionSetup() {
}

func mustTabRects(n *Sidebar) []image.Rectangle {
	r, _ := sidebarTabRects(rasm.NewRenderer(), n)

	return r
}
