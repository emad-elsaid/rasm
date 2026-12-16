// Tests for the editor regions: sidebar categories, tab rects, active
// logic and the area header layout.
// SPDX-License-Identifier: GPL-3.0-or-later
package screen

import (
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/controls"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
)

import (
	"fmt"
	"sync"
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"

	"github.com/stretchr/testify/require"
)

func regionSetup(t *testing.T) {
	t.Helper()
	kit.SetScale(1)
	kit.MeasureReset()
}

func TestSidebarCategoriesAndActive(t *testing.T) {
	regionSetup(t)
	s := NewSidebar().BaseWidget()
	for _, spec := range []struct {
		cat    string
		pinned bool
	}{
		{"Item", false}, {"Tool", false}, {"Item", false}, {"View", true},
	} {
		p := panel.NewPanel().BaseWidget()
		p.Category = spec.cat
		if spec.pinned {
			p.Flags |= kit.NFPinned
		}
		s.Add(p)
	}
	cats := sidebarCategories(s)
	require.Equal(t, []string{"Item", "Tool", "View"}, cats)
	require.Equal(t, kit.RendererOf(s).Unit(), sidebarTabsW(kit.RendererOf(s), s))
	require.True(t, SidebarTabsVisible(s))

	s.Current = 99
	require.Equal(t, "View", sidebarActive(s, cats))
	s.Current = -5
	require.Equal(t, "Item", sidebarActive(s, cats))

	active := sidebarActive(s, cats)
	require.True(t, inSidebarActive(s.Kids[0], active))
	require.False(t, inSidebarActive(s.Kids[1], active))
	require.True(t, inSidebarActive(s.Kids[3], active)) // pinned shows under any tab
}

func TestSidebarSingleCategoryHasNoTabs(t *testing.T) {
	regionSetup(t)
	s := NewSidebar().BaseWidget()
	s.Add(panel.NewPanel())
	s.Add(panel.NewPanel())
	s.Kids[1].Category = ""
	require.Len(t, sidebarCategories(s), 1)
	require.Zero(t, sidebarTabsW(kit.RendererOf(s), s))
	require.False(t, SidebarTabsVisible(s))
	require.Nil(t, mustTabRects(s))
	require.False(t, SidebarTabsVisible(nil))
}

func mustTabRects(n *kit.Node) []kit.Rect {
	r, _ := sidebarTabRects(testRD, n)
	return r
}

func TestSidebarTabRects(t *testing.T) {
	regionSetup(t)
	s := NewSidebar().BaseWidget()
	for _, c := range []string{"Item", "Tool", "View"} {
		p := panel.NewPanel().BaseWidget()
		p.Category = c
		s.Add(p)
	}
	s.X, s.Y, s.W, s.H = 100, 50, 200, 300
	rects, cats := sidebarTabRects(testRD, s)
	require.Equal(t, []string{"Item", "Tool", "View"}, cats)
	require.Len(t, rects, 3)

	pad := int(kit.FloorF(4*testRD.Scale() + 0.5))
	padText := int(kit.FloorF(6*testRD.Scale()+0.5)) + 2*max(1, int(testRD.Scale()+0.5))
	xmax := s.X + s.W
	for i, r := range rects {
		require.Equal(t, xmax-sidebarTabsW(kit.RendererOf(s), s), r.Xmin)
		require.Equal(t, xmax-3, r.Xmax)
		tw := int(kit.FloorF(testRD.TextWidth(cats[i], false) + 0.5))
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

func TestSidebarPressAndWheel(t *testing.T) {
	regionSetup(t)
	s := NewSidebar().BaseWidget()
	for _, c := range []string{"Item", "Tool", "View"} {
		p := panel.NewPanel().BaseWidget()
		p.Category = c
		s.Add(p)
	}
	root := kit.NewColumn().BaseWidget()
	root.Add(s)
	ctx := kit.NewContext(root)
	s.X, s.Y, s.W, s.H = 0, 0, 200, 300
	var events []float64
	ctx.Tap = func(e kit.Event) {
		n, kind, ref, a, b := rawOf(e)
		_ = n
		_ = kind
		_ = ref
		_ = a
		_ = b
		if kind == kit.EvChange {
			events = append(events, a)
		}
	}
	rects, _ := sidebarTabRects(testRD, s)
	require.Equal(t, 1, sidebarPress(s, &kit.InputEvent{X: rects[1].Xmin + 1, Y: rects[1].Ymin + 1}))
	require.Equal(t, 1, s.Current)
	require.Equal(t, []float64{1}, events)

	// Ctrl+wheel cycles, plain wheel does not
	require.Zero(t, sidebarWheel(s, &kit.InputEvent{Delta: 1}))
	require.Equal(t, 1, sidebarWheel(s, &kit.InputEvent{Delta: 1, Mods: kit.Ctrl}))
	require.Equal(t, 0, s.Current) // up = previous, wrapping back
	require.Equal(t, []float64{1, 0}, events)
	require.Equal(t, 1, sidebarWheel(s, &kit.InputEvent{Delta: -1, Mods: kit.Ctrl}))
	require.Equal(t, 1, s.Current)
}

func TestAreaHeaderLayout(t *testing.T) {
	regionSetup(t)
	h := NewAreaheader().BaseWidget()
	b1 := controls.NewButton().BaseWidget()
	b1.Text = "View"
	b2 := controls.NewButton().BaseWidget()
	b2.Text = "Options"
	sp := kit.NewSeparator().BaseWidget()
	sp.Weight = 1
	h.Add(b1)
	h.Add(sp)
	h.Add(b2)
	require.True(t, isHeaderSpacer(sp))
	require.False(t, isHeaderSpacer(b1))

	w, hh := kit.Natural(h, testRD)
	gap := kit.IRound(0.2 * float32(testRD.Unit()))
	w1, _ := kit.Natural(b1, testRD)
	w2, _ := kit.Natural(b2, testRD)
	require.Equal(t, kit.IRound(8*testRD.Scale())*2+w1+w2+2*gap, w)
	require.Equal(t, headerH(testRD), hh)
	require.Equal(t, kit.IRound(26*testRD.Scale()), headerH(testRD))

	h.X, h.Y, h.W, h.H = 10, 5, 400, hh
	areaheaderArrange(testRD, h)
	ofs := kit.IRound(8 * testRD.Scale())
	y := h.Y + (h.H-testRD.Unit())/2
	require.Equal(t, h.X+ofs, b1.X)
	require.Equal(t, y, b1.Y)
	require.Equal(t, testRD.Unit(), b1.H)
	require.Equal(t, b1.X+w1+gap, sp.X)
	require.Greater(t, sp.W, 0) // the spacer takes the slack
	require.Equal(t, sp.X+sp.W, b2.X)
	require.Equal(t, testRD.Unit(), sp.H)
}

func TestSidebarDrawRotatedLabel(t *testing.T) {
	regionSetup(t)
	r := drawRig(120, 200)
	// a bare draw of the rotated text helper: some white ink lands
	textRotated(testRD, 20, 10, "Item", [4]uint8{255, 255, 255, 255})
	var lit int
	for _, px := range r.Pixels() {
		if px != 0 {
			lit++
		}
	}
	require.Greater(t, lit, 0)
}

func TestRotatedLabelCacheConcurrent(t *testing.T) {
	regionSetup(t)
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := gpu.NewRaster(120, 200)
			rd := kit.NewRenderer()
			rd.BeginFrame(r, r.Width(), r.Height())
			rd.ClipReset(120, 200)
			for i := 0; i < 150; i++ {
				textRotated(rd, 20, 10, fmt.Sprintf("tab %d-%d", g, i%90), [4]uint8{255, 255, 255, 255})
			}
		}()
	}
	wg.Wait()
	rotCacheMu.Lock()
	defer rotCacheMu.Unlock()
	require.LessOrEqual(t, len(rotCache), 64)
}
