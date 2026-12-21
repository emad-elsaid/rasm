// SPDX-License-Identifier: GPL-3.0-or-later

package sidebar

import (
	"fmt"
	"sync"
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/widgets/column"
	"github.com/emad-elsaid/rasm/widgets/panel"
	"github.com/stretchr/testify/require"
)

func regionSetup() {
	rasm.SetScale(1)
	rasm.MeasureReset()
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
	require.Equal(t, rasm.RendererOf(s).Unit(), sidebarTabsW(rasm.RendererOf(s), s))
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

func mustTabRects(n *Sidebar) []rasm.Rect {
	r, _ := sidebarTabRects(testRD, n)

	return r
}

func TestSidebarTabRects(t *testing.T) {
	regionSetup()

	s := New(Opt{})

	for _, c := range []string{"Item", "Tool", "View"} {
		p := panel.New("", panel.Opt{})

		p.Category = c
		s.Add(p)
	}

	s.X, s.Y, s.W, s.H = 100, 50, 200, 300

	rects, cats := sidebarTabRects(testRD, s)
	require.Equal(t, []string{"Item", "Tool", "View"}, cats)
	require.Len(t, rects, 3)

	pad := int(rasm.FloorF(4*testRD.Scale() + 0.5))
	padText := int(rasm.FloorF(6*testRD.Scale()+0.5)) + 2*max(1, int(testRD.Scale()+0.5))

	xmax := s.X + s.W
	for i, r := range rects {
		require.Equal(t, xmax-sidebarTabsW(rasm.RendererOf(s), s), r.Xmin)
		require.Equal(t, xmax-3, r.Xmax)

		tw := int(rasm.FloorF(testRD.TextWidth(cats[i], false) + 0.5))
		require.Equal(t, tw+2*padText, r.H())

		if i == 0 {
			require.Equal(t, s.Y+pad, r.Ymin)
		} else {
			require.Equal(t, rects[i-1].Ymax+pad, r.Ymin)
		}
	}

	// the hit test is the same rects
	r := rects[1]
	require.Equal(t, 1, sidebarTabAt(testRD, s, r.Xmin+1, r.Ymin+1))
	require.Equal(t, -1, sidebarTabAt(testRD, s, s.X+10, s.Y+10))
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

	rects, _ := sidebarTabRects(testRD, s)

	require.Equal(t, 1, s.Press(&rasm.InputEvent{X: rects[1].Xmin + 1, Y: rects[1].Ymin + 1}))
	require.Equal(t, 1, s.Current)
	require.Equal(t, []float64{1}, events)

	// Ctrl+wheel cycles, plain wheel does not
	require.Zero(t, s.Wheel(&rasm.InputEvent{Delta: 1}))
	require.Equal(t, 1, s.Wheel(&rasm.InputEvent{Delta: 1, Mods: rasm.Ctrl}))
	require.Equal(t, 0, s.Current) // up = previous, wrapping back
	require.Equal(t, []float64{1, 0}, events)
	require.Equal(t, 1, s.Wheel(&rasm.InputEvent{Delta: -1, Mods: rasm.Ctrl}))
	require.Equal(t, 1, s.Current)
}

func TestSidebar_Draw(t *testing.T) {
	regionSetup()

	r := drawRig(120, 200)
	// a bare draw of the rotated text helper: some white ink lands
	New(Opt{}).textRotated(testRD, 20, 10, "Item", [4]uint8{255, 255, 255, 255})

	var lit int

	for _, px := range r.Pixels() {
		if px != 0 {
			lit++
		}
	}

	require.Greater(t, lit, 0)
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

// shared: frame setup and drawing assertions use the same renderer in serial tests.
var testRD = rasm.NewRenderer()

func testFrame(r *gpu.Raster) {
	testRD.BeginFrame(r, r.Width(), r.Height())
}

func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testFrame(r)
	testRD.ClipReset(w, h)

	return r
}
