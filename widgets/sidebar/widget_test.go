// SPDX-License-Identifier: GPL-3.0-or-later

package sidebar

import (
	"fmt"
	"image"
	"sync"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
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

		s.Current = 32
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
	require.True(t, inSidebarActive(s.Kids[0], active))
	require.False(t, inSidebarActive(s.Kids[1], active))
	require.True(t, inSidebarActive(s.Kids[3], active)) // pinned shows under any tab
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

func TestSidebar_Draw(t *testing.T) {
	regionSetup()

	rd := rasm.NewRenderer()
	r := coretest.Frame(rd, 120, 200)
	// a bare draw of the rotated text helper: some white ink lands
	New(Opt{}).textRotated(rd, 20, 10, "Item", [4]uint8{255, 255, 255, 255})

	var lit int

	for _, px := range r.Pixels() {
		if px != 0 {
			lit++
		}
	}

	require.Positive(t, lit)
}

func TestSidebar_TextRotated(t *testing.T) {
	regionSetup()

	var (
		wg   sync.WaitGroup
		bars [8]*Sidebar
	)

	for g := range bars {
		bars[g] = New(Opt{})

		wg.Go(func() {
			r := gpu.NewRaster(120, 200)
			rd := rasm.NewRenderer()
			rd.BeginFrame(r, r.Width(), r.Height())
			rd.ClipReset(120, 200)

			for i := range 150 {
				bars[g].textRotated(rd, 20, 10, fmt.Sprintf("tab %d-%d", g, i%90), [4]uint8{255, 255, 255, 255})
			}
		})
	}

	wg.Wait()

	for g, bar := range bars {
		require.NotEmpty(t, bar.rotCache)
		require.LessOrEqual(t, len(bar.rotCache), 64)

		for key := range bar.rotCache {
			require.Contains(t, key.text, fmt.Sprintf("tab %d-", g))
		}
	}
}
