// Tests for the editor regions: sidebar categories, tab rects, active
// logic and the area header layout.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func regionSetup(t *testing.T) {
	t.Helper()
	SetScale(1)
	MeasureReset()
}

func TestSidebarCategoriesAndActive(t *testing.T) {
	regionSetup(t)
	s := NewNode("sidebar")
	for _, spec := range []struct {
		cat    string
		pinned bool
	}{
		{"Item", false}, {"Tool", false}, {"Item", false}, {"View", true},
	} {
		p := NewNode("panel")
		p.Category = spec.cat
		if spec.pinned {
			p.Flags |= NFPinned
		}
		s.Add(p)
	}
	cats := sidebarCategories(s)
	require.Equal(t, []string{"Item", "Tool", "View"}, cats)
	require.Equal(t, Unit(), sidebarTabsW(s))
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
	s := NewNode("sidebar")
	s.Add(NewNode("panel"))
	s.Add(NewNode("panel"))
	s.Kids[1].Category = ""
	require.Len(t, sidebarCategories(s), 1)
	require.Zero(t, sidebarTabsW(s))
	require.False(t, SidebarTabsVisible(s))
	require.Nil(t, mustTabRects(s))
	require.False(t, SidebarTabsVisible(nil))
}

func mustTabRects(n *Node) []Rect {
	r, _ := testRD.sidebarTabRects(n)
	return r
}

func TestSidebarTabRects(t *testing.T) {
	regionSetup(t)
	s := NewNode("sidebar")
	for _, c := range []string{"Item", "Tool", "View"} {
		p := NewNode("panel")
		p.Category = c
		s.Add(p)
	}
	s.X, s.Y, s.W, s.H = 100, 50, 200, 300
	rects, cats := testRD.sidebarTabRects(s)
	require.Equal(t, []string{"Item", "Tool", "View"}, cats)
	require.Len(t, rects, 3)

	pad := int(FloorF(4*settingsNow().scale + 0.5))
	padText := int(FloorF(6*settingsNow().scale+0.5)) + 2*max(1, int(settingsNow().scale+0.5))
	xmax := s.X + s.W
	for i, r := range rects {
		require.Equal(t, xmax-sidebarTabsW(s), r.Xmin)
		require.Equal(t, xmax-3, r.Xmax)
		tw := int(FloorF(testRD.TextWidth(cats[i], false) + 0.5))
		require.Equal(t, tw+2*padText, r.H())
		if i == 0 {
			require.Equal(t, s.Y+pad, r.Ymin)
		} else {
			require.Equal(t, rects[i-1].Ymax+pad, r.Ymin)
		}
	}
	// the hit test is the same rects
	r := rects[1]
	require.Equal(t, 1, testRD.sidebarTabAt(s, r.Xmin+1, r.Ymin+1))
	require.Equal(t, -1, testRD.sidebarTabAt(s, s.X+10, s.Y+10))
}

func TestSidebarPressAndWheel(t *testing.T) {
	regionSetup(t)
	s := NewNode("sidebar")
	for _, c := range []string{"Item", "Tool", "View"} {
		p := NewNode("panel")
		p.Category = c
		s.Add(p)
	}
	root := NewNode("column")
	root.Add(s)
	ctx := NewContext(root)
	s.X, s.Y, s.W, s.H = 0, 0, 200, 300
	var events []float64
	ctx.Tap = func(e Event) {
		n, kind, ref, a, b := rawOf(e)
		_ = n
		_ = kind
		_ = ref
		_ = a
		_ = b
		if kind == EvChange {
			events = append(events, a)
		}
	}
	rects, _ := testRD.sidebarTabRects(s)
	require.Equal(t, 1, sidebarPress(s, &InputEvent{X: rects[1].Xmin + 1, Y: rects[1].Ymin + 1}))
	require.Equal(t, 1, s.Current)
	require.Equal(t, []float64{1}, events)

	// Ctrl+wheel cycles, plain wheel does not
	require.Zero(t, sidebarWheel(s, &InputEvent{Delta: 1}))
	require.Equal(t, 1, sidebarWheel(s, &InputEvent{Delta: 1, Mods: Ctrl}))
	require.Equal(t, 0, s.Current) // up = previous, wrapping back
	require.Equal(t, []float64{1, 0}, events)
	require.Equal(t, 1, sidebarWheel(s, &InputEvent{Delta: -1, Mods: Ctrl}))
	require.Equal(t, 1, s.Current)
}

func TestAreaHeaderLayout(t *testing.T) {
	regionSetup(t)
	h := NewNode("areaheader")
	b1 := NewNode("button")
	b1.Text = "View"
	b2 := NewNode("button")
	b2.Text = "Options"
	sp := NewNode("separator")
	sp.Weight = 1
	h.Add(b1)
	h.Add(sp)
	h.Add(b2)
	require.True(t, isHeaderSpacer(sp))
	require.False(t, isHeaderSpacer(b1))

	w, hh := Natural(h, testRD)
	gap := IRound(0.2 * float32(Unit()))
	w1, _ := Natural(b1, testRD)
	w2, _ := Natural(b2, testRD)
	require.Equal(t, IRound(8*settingsNow().scale)*2+w1+w2+2*gap, w)
	require.Equal(t, HeaderH(), hh)
	require.Equal(t, IRound(26*settingsNow().scale), HeaderH())

	h.X, h.Y, h.W, h.H = 10, 5, 400, hh
	testRD.areaheaderArrange(h)
	ofs := IRound(8 * settingsNow().scale)
	y := h.Y + (h.H-Unit())/2
	require.Equal(t, h.X+ofs, b1.X)
	require.Equal(t, y, b1.Y)
	require.Equal(t, Unit(), b1.H)
	require.Equal(t, b1.X+w1+gap, sp.X)
	require.Greater(t, sp.W, 0) // the spacer takes the slack
	require.Equal(t, sp.X+sp.W, b2.X)
	require.Equal(t, Unit(), sp.H)
}

func TestSidebarDrawRotatedLabel(t *testing.T) {
	regionSetup(t)
	r := drawRig(120, 200)
	// a bare draw of the rotated text helper: some white ink lands
	testRD.textRotated(20, 10, "Item", [4]uint8{255, 255, 255, 255})
	var lit int
	for _, px := range r.Pixels() {
		if px != 0 {
			lit++
		}
	}
	require.Greater(t, lit, 0)
}
