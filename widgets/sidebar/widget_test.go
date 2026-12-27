// SPDX-License-Identifier: GPL-3.0-or-later

package sidebar

import (
	"fmt"
	"image"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/internal/scalar"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/stretchr/testify/require"
)

func regionSetup() {
}

func TestSidebarCategories(t *testing.T) {
	regionSetup()

	t.Run("LastCategory", func(t *testing.T) {
		s := New(Opt{})
		for i := range 33 {
			p := panel.New("", panel.Opt{})

			p.Category = fmt.Sprintf("Tab %d", i)
			s.Add(p)
		}

		s.SetCurrent(32)
		require.Equal(t, 32, s.Current)
		require.Equal(t, "Tab 32", sidebarActive(s, sidebarCategories(s)))
	})

	s := New(Opt{})

	for _, spec := range []struct {
		cat    string
		pinned bool
	}{
		{"Item", false}, {"Tool", false}, {"Item", false}, {"View", true},
	} {
		p := panel.New("", panel.Opt{})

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

	s := New(Opt{})
	s.Add(panel.New("", panel.Opt{}))
	s.Add(panel.New("", panel.Opt{}))

	rasm.As[*panel.Panel](s.Child(1)).Category = ""

	require.Len(t, sidebarCategories(s), 1)
	require.Zero(t, sidebarTabsW(rasm.RendererOf(s), s))
	require.False(t, s.TabsVisible())
	require.Nil(t, mustTabRects(s))
	require.False(t, (*Sidebar)(nil).TabsVisible())
}

func mustTabRects(n *Sidebar) []image.Rectangle {
	r, _ := sidebarTabRects(rasm.NewRenderer(), n)

	return r
}

func TestSidebarTabRects(t *testing.T) {
	regionSetup()

	rd := rasm.NewRenderer()
	s := New(Opt{})

	for _, c := range []string{"Item", "Tool", "View"} {
		p := panel.New("", panel.Opt{})

		p.Category = c
		s.Add(p)
	}

	s.X, s.Y, s.W, s.H = 100, 50, 200, 300

	rects, cats := sidebarTabRects(rd, s)
	require.Equal(t, []string{"Item", "Tool", "View"}, cats)
	require.Len(t, rects, 3)

	pad := int(scalar.FloorF(4*rd.Scale() + 0.5))
	padText := int(scalar.FloorF(6*rd.Scale()+0.5)) + 2*max(1, int(rd.Scale()+0.5))

	xmax := s.X + s.W
	for i, r := range rects {
		require.Equal(t, xmax-scalar.IRound(sidebarTabsW(rasm.RendererOf(s), s)), r.Min.X)
		require.Equal(t, xmax-3, r.Max.X)

		tw := int(scalar.FloorF(rd.TextWidth(cats[i], false) + 0.5))
		require.Equal(t, tw+2*padText, r.Dy())

		if i == 0 {
			require.Equal(t, s.Y+pad, r.Min.Y)
		} else {
			require.Equal(t, rects[i-1].Max.Y+pad, r.Min.Y)
		}
	}

	// the hit test is the same rects
	r := rects[1]
	require.Equal(t, 1, sidebarTabAt(rd, s, r.Min.X+1, r.Min.Y+1))
	require.Equal(t, -1, sidebarTabAt(rd, s, s.X+10, s.Y+10))
}

func TestSidebar_Wheel(t *testing.T) {
	regionSetup()

	s := New(Opt{})

	for _, c := range []string{"Item", "Tool", "View"} {
		p := panel.New("", panel.Opt{})

		p.Category = c
		s.Add(p)
	}

	root := column.New(column.Opt{}).BaseWidget()
	root.Add(s)

	ctx := rasm.NewContext(root)

	s.X, s.Y, s.W, s.H = 0, 0, 200, 300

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
