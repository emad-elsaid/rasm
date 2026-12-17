// Tests for tab strip overflow: scrolling, reveal, chevrons, clipping.
//
// SPDX-License-Identifier: GPL-3.0-or-later
package panel

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

var tabLabels = []string{"Alpha", "Bravo", "Charlie", "Delta", "Echo", "Foxtrot", "Golf", "Hotel"}

func overflowTabs(w int) *kit.Node {
	t := NewTabs().BaseWidget()

	t.Items.V = append([]string(nil), tabLabels...)
	for range tabLabels {
		t.Add(labelNode("page"))
	}
	t.X, t.Y, t.W, t.H = 10, 20, w, 120
	tabsArrange(testRD, t)

	return t
}

// tabsExtent is the strip's full width, read at offset zero.
func tabsExtent(t *kit.Node) int {
	off := t.ScrollX
	t.ScrollX = 0
	x, w := tabGeom(testRD, t, len(t.Items.V)-1)
	t.ScrollX = off

	return x + w - t.X
}

func requireTabVisible(t *testing.T, n *kit.Node, i int) {
	t.Helper()
	x, w := tabGeom(testRD, n, i)
	require.GreaterOrEqual(t, x, n.X)
	require.LessOrEqual(t, x+w, n.X+n.W)
}

func TestTabsNoOverflowIgnoresOffset(t *testing.T) {
	n := overflowTabs(3000)
	n.ScrollX = 50
	tabsArrange(testRD, n)
	require.Zero(t, n.ScrollX)
	x, _ := tabGeom(testRD, n, 0)
	require.Equal(t, n.X, x)
	require.Zero(t, tabsWheel(n, &kit.InputEvent{Y: n.Y + 2, Delta: -1}))
	require.Zero(t, n.ScrollX)
}

func TestTabsGeometryWithOffset(t *testing.T) {
	n := overflowTabs(150)
	total := tabsExtent(n)
	require.Greater(t, total, n.W)
	x0, _ := tabGeom(testRD, n, 1)
	n.ScrollX = 40
	x1, w1 := tabGeom(testRD, n, 1)
	require.Equal(t, x0-40, x1)
	require.Equal(t, 1, tabsTabAt(testRD, n, x1+w1/2, n.Y+5))
	n.ScrollX = 100000
	tabsArrange(testRD, n)
	require.Equal(t, total-n.W, n.ScrollX)
	require.Equal(t, -1, tabsTabAt(testRD, n, n.X-3, n.Y+5))
}

func TestTabsWheelScrollsOnlyWhenOverflowing(t *testing.T) {
	n := overflowTabs(150)
	in := n.Y + 2
	require.Equal(t, 1, tabsWheel(n, &kit.InputEvent{Y: in, Delta: -1}))
	require.Greater(t, n.ScrollX, 0)
	up := n.ScrollX
	require.Equal(t, 1, tabsWheel(n, &kit.InputEvent{Y: in, Delta: 1}))
	require.Less(t, n.ScrollX, up)
	n.ScrollX = 0
	tabsWheel(n, &kit.InputEvent{Y: in, WheelY: -30})
	require.Equal(t, 30, n.ScrollX)
	require.Zero(t, tabsWheel(n, &kit.InputEvent{Y: n.Y + tabH(n) + 5, Delta: -1}))

	wide := overflowTabs(3000)
	require.Zero(t, tabsWheel(wide, &kit.InputEvent{Y: in, Delta: -1}))
}

func TestTabsCtrlWheelStillCycles(t *testing.T) {
	n := overflowTabs(150)
	require.Equal(t, 1, tabsWheel(n, &kit.InputEvent{Y: n.Y + 2, Mods: kit.Ctrl, Delta: -1}))
	require.Equal(t, 1, n.Current)
	require.Equal(t, 1, tabsWheel(n, &kit.InputEvent{Y: n.Y + 2, Mods: kit.Ctrl, Delta: 1}))
	require.Equal(t, 0, n.Current)
}

func TestTabsSelectReveals(t *testing.T) {
	n := overflowTabs(150)
	total := tabsExtent(n)
	tabsSelect(n, len(tabLabels)-1)
	require.Equal(t, total-n.W, n.ScrollX)
	requireTabVisible(t, n, len(tabLabels)-1)
	tabsSelect(n, 0)
	require.Zero(t, n.ScrollX)
	tabsSelect(n, 4)
	requireTabVisible(t, n, 4)
	require.Greater(t, n.ScrollX, 0)
	n.SetCurrent(1)
	tabsArrange(testRD, n)
	requireTabVisible(t, n, 1)
}

func TestTabsClickHalfClippedTabRevealsIt(t *testing.T) {
	n := overflowTabs(150)
	tx, tw := tabGeom(testRD, n, 3)
	n.ScrollX = tx - n.X - tw/2 // half off the left edge
	tx, tw = tabGeom(testRD, n, 3)
	tabsPress(n, &kit.InputEvent{X: tx + tw - 3, Y: n.Y + 5})
	require.Equal(t, 3, n.Current)
	x, _ := tabGeom(testRD, n, 3)
	require.GreaterOrEqual(t, x, n.X+tabH(n))
	requireTabVisible(t, n, 3)
}

func TestTabsChevrons(t *testing.T) {
	n := overflowTabs(150)
	total := tabsExtent(n)
	cw := tabH(n)
	n.Current = 2
	tabsPress(n, &kit.InputEvent{X: n.X + 2, Y: n.Y + 5}) // no left chevron at the start
	require.Equal(t, 0, n.Current)
	tabsPress(n, &kit.InputEvent{X: n.X + n.W - cw/2, Y: n.Y + 5})
	require.Greater(t, n.ScrollX, 0)
	require.Equal(t, 0, n.Current)
	mid := n.ScrollX
	require.Equal(t, 1, tabsMove(n, &kit.InputEvent{X: n.X + cw/2, Y: n.Y + 5}))
	tabsPress(n, &kit.InputEvent{X: n.X + cw/2, Y: n.Y + 5})
	require.Less(t, n.ScrollX, mid)
	require.Equal(t, 0, n.Current)

	for range 20 {
		tabsPress(n, &kit.InputEvent{X: n.X + n.W - cw/2, Y: n.Y + 5})
	}
	require.Equal(t, total-n.W, n.ScrollX)
	tabsPress(n, &kit.InputEvent{X: n.X + n.W - 2, Y: n.Y + 5}) // no right chevron at the end
	require.Equal(t, len(tabLabels)-1, n.Current)
}

func TestTabsResizeReclamps(t *testing.T) {
	n := overflowTabs(150)
	total := tabsExtent(n)
	n.ScrollX = total - n.W
	n.W = 400
	tabsArrange(testRD, n)
	require.Equal(t, total-400, n.ScrollX)
	n.W = 3000
	tabsArrange(testRD, n)
	require.Zero(t, n.ScrollX)
}

func overflowSide(h int) *kit.Node {
	n := NewSidetabs().BaseWidget()

	n.Items.V = make([]string, 12)
	for range 12 {
		n.Add(labelNode("page"))
	}
	n.X, n.Y, n.W, n.H = 5, 10, 200, h
	sidetabsArrange(testRD, n)

	return n
}

func TestSidetabsOwnDynamicIconItems(t *testing.T) {
	n := NewSidetabs()
	require.True(t, kit.SetPropStrs(n, "icons", []string{"OBJECT_DATA"}))
	require.Equal(t, 1, kit.PropStrsCount(n, "icons"))
	require.Equal(t, kit.IconsLookup("OBJECT_DATA"), n.BaseWidget().ItemIcon(0))
}

func sideExtent(n *kit.Node) int {
	return sideTabY(n, len(n.Kids)-1) - n.Y + sideTabH(n) + sideGap(n)
}

func requireSideVisible(t *testing.T, n *kit.Node, i int) {
	t.Helper()
	y := sideTabY(n, i) - n.Scroll
	require.GreaterOrEqual(t, y, n.Y)
	require.LessOrEqual(t, y+sideTabH(n), n.Y+n.H)
}

func TestSideTabsWheelScrollsOnlyWhenOverflowing(t *testing.T) {
	n := overflowSide(100)
	require.Greater(t, sideExtent(n), n.H)
	bar := &kit.InputEvent{X: n.X + 2, Y: n.Y + 30}
	bar.Delta = -1
	require.Equal(t, 1, sidetabsWheel(n, bar))
	require.Greater(t, n.Scroll, 0)
	require.Zero(t, n.Current)
	ctrl := &kit.InputEvent{X: n.X + 2, Y: n.Y + 30, Mods: kit.Ctrl, Delta: -1}
	sidetabsWheel(n, ctrl)
	require.Equal(t, 1, n.Current)

	tall := overflowSide(2000)
	sidetabsWheel(tall, bar)
	require.Zero(t, tall.Scroll)
	require.Equal(t, 1, tall.Current) // today's behaviour: the bar cycles tabs
}

func TestSideTabsRevealChevronsAndResize(t *testing.T) {
	n := overflowSide(100)
	total := sideExtent(n)
	tabsSelect(n, 11)
	require.Equal(t, total-n.H, n.Scroll)
	requireSideVisible(t, n, 11)
	tabsSelect(n, 0)
	require.Zero(t, n.Scroll)

	bw := sideBarW(n)
	sidetabsPress(n, &kit.InputEvent{X: n.X + bw/2, Y: n.Y + n.H - 2})
	require.Greater(t, n.Scroll, 0)
	require.Zero(t, n.Current)
	mid := n.Scroll
	sidetabsPress(n, &kit.InputEvent{X: n.X + bw/2, Y: n.Y + 2})
	require.Less(t, n.Scroll, mid)

	n.Scroll = 100000
	sidetabsArrange(testRD, n)
	require.Equal(t, total-n.H, n.Scroll)
	n.H = 2000
	sidetabsArrange(testRD, n)
	require.Zero(t, n.Scroll)
}

func fillSentinel(r interface {
	FillRect(x, y, w, h float32, c [4]float32)
}, w, h int,
) {
	r.FillRect(0, 0, float32(w), float32(h), [4]float32{1, 0, 1, 1})
}

func TestTabsDrawClipsToNodeRect(t *testing.T) {
	r := drawRig(500, 100)
	fillSentinel(r, 500, 100)
	sentinel := pixel(r, 0, 0)
	n := overflowTabs(150)
	n.X, n.Y = 100, 10
	tabsDraw(testRD, n)

	th := tabH(n)
	for y := n.Y + 2; y < n.Y+th; y++ {
		for x := range 500 {
			if x < n.X || x >= n.X+n.W {
				require.Equal(t, sentinel, pixel(r, x, y), "x=%d y=%d", x, y)
			}
		}
	}
}

func TestTabsDrawChevronsOnlyWhenScrollable(t *testing.T) {
	n := overflowTabs(150)
	cw, y := tabH(n), 10+tabH(n)/2
	draw := func(w, off int) (left, right uint32) {
		r := drawRig(500, 100)
		n := overflowTabs(w)
		n.X, n.Y, n.ScrollX = 100, 10, off
		tabsDraw(testRD, n)

		return pixel(r, n.X+cw/2, y), pixel(r, n.X+n.W-cw/2, y)
	}
	wideL, wideR := draw(3000, 0)
	l0, r0 := draw(150, 0)
	require.Equal(t, wideL, l0, "no left chevron at the start")
	require.NotEqual(t, wideR, r0, "right chevron at the start")
	n = overflowTabs(150)
	total := tabsExtent(n)
	lm, rm := draw(150, 40)
	require.NotEqual(t, wideL, lm)
	require.NotEqual(t, wideR, rm)
	le, rEnd := draw(150, total-150)
	require.NotEqual(t, wideL, le, "left chevron at the end")
	require.NotEqual(t, r0, rEnd, "right chevron hidden at the end")
}

func TestSideTabsDrawClipsToNodeRect(t *testing.T) {
	r := drawRig(300, 300)
	fillSentinel(r, 300, 300)
	sentinel := pixel(r, 0, 0)
	n := overflowSide(100)
	n.X, n.Y = 20, 20
	sidetabsDraw(testRD, n)

	for y := n.Y + n.H; y < 300; y++ {
		for x := n.X; x < n.X+sideBarW(n); x++ {
			require.Equal(t, sentinel, pixel(r, x, y), "x=%d y=%d", x, y)
		}
	}
}
