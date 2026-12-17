// SPDX-License-Identifier: GPL-3.0-or-later

package sidetabs

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/stretchr/testify/require"
)

var testRD = kit.NewRenderer()

func labelNode(text string) *kit.Base {
	return label.New(text, label.Opt{}).BaseWidget()
}

func drawRig(w, h int) *gpu.Raster {
	r := gpu.NewRaster(w, h)
	testRD.BeginFrame(r, w, h)
	testRD.ClipReset(w, h)

	return r
}

func pixel(r *gpu.Raster, x, y int) uint32 {
	return r.Pixels()[y*r.Width()+x]
}

func overflowSide(h int) *Sidetabs {
	n := New(nil, Opt{})

	n.Items = make([]string, 12)
	for range 12 {
		n.Add(labelNode("page"))
	}
	n.X, n.Y, n.W, n.H = 5, 10, 200, h
	n.Arrange(testRD)

	return n
}

func TestSidetabsOwnDynamicIconItems(t *testing.T) {
	n := New(nil, Opt{})
	n.SetIconNames([]string{"OBJECT_DATA"})
	require.Equal(t, 1, n.IconNameCount())
	require.Equal(t, kit.IconsLookup("OBJECT_DATA"), n.ItemIcon(0))
}

func sideExtent(n *Sidetabs) int {
	return sideTabY(n, len(n.Kids)-1) - n.Y + sideTabH(n) + sideGap(n)
}

func requireSideVisible(t *testing.T, n *Sidetabs, i int) {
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
	require.Equal(t, 1, n.Wheel(bar))
	require.Greater(t, n.Scroll, 0)
	require.Zero(t, n.Current)
	ctrl := &kit.InputEvent{X: n.X + 2, Y: n.Y + 30, Mods: kit.Ctrl, Delta: -1}
	n.Wheel(ctrl)
	require.Equal(t, 1, n.Current)

	tall := overflowSide(2000)
	tall.Wheel(bar)
	require.Zero(t, tall.Scroll)
	require.Equal(t, 1, tall.Current) // today's behaviour: the bar cycles tabs
}

func TestSideTabsRevealChevronsAndResize(t *testing.T) {
	n := overflowSide(100)
	total := sideExtent(n)
	n.SelectTab(11)
	require.Equal(t, total-n.H, n.Scroll)
	requireSideVisible(t, n, 11)
	n.SelectTab(0)
	require.Zero(t, n.Scroll)

	bw := sideBarW(n)
	n.Press(&kit.InputEvent{X: n.X + bw/2, Y: n.Y + n.H - 2})
	require.Greater(t, n.Scroll, 0)
	require.Zero(t, n.Current)
	mid := n.Scroll
	n.Press(&kit.InputEvent{X: n.X + bw/2, Y: n.Y + 2})
	require.Less(t, n.Scroll, mid)

	n.Scroll = 100000
	n.Arrange(testRD)
	require.Equal(t, total-n.H, n.Scroll)
	n.H = 2000
	n.Arrange(testRD)
	require.Zero(t, n.Scroll)
}

func fillSentinel(r interface {
	FillRect(x, y, w, h float32, c [4]float32)
}, w, h int,
) {
	r.FillRect(0, 0, float32(w), float32(h), [4]float32{1, 0, 1, 1})
}

func TestSideTabsDrawClipsToNodeRect(t *testing.T) {
	r := drawRig(300, 300)
	fillSentinel(r, 300, 300)
	sentinel := pixel(r, 0, 0)
	n := overflowSide(100)
	n.X, n.Y = 20, 20
	n.Draw(testRD)

	for y := n.Y + n.H; y < 300; y++ {
		for x := n.X; x < n.X+sideBarW(n); x++ {
			require.Equal(t, sentinel, pixel(r, x, y), "x=%d y=%d", x, y)
		}
	}
}
