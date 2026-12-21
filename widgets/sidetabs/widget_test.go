// SPDX-License-Identifier: GPL-3.0-or-later

package sidetabs

import (
	"testing"
	"time"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/anim"
	"github.com/emad-elsaid/rasm/coretest"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/emad-elsaid/rasm/widgets/label"
	"github.com/stretchr/testify/require"
)

// shared: frame setup and drawing assertions use the same renderer in serial tests.
var testRD = rasm.NewRenderer()

func labelNode(text string) *rasm.Base {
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

func TestNew(t *testing.T) {
	n := New(nil, Opt{})
	n.SetIcons([]*icons.Icon{icons.ObjectData})
	require.Equal(t, 1, len(n.ItemIcons))
	require.Equal(t, icons.ObjectData, n.ItemIcon(0))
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

func TestSidetabs_Wheel(t *testing.T) {
	n := overflowSide(100)
	require.Greater(t, sideExtent(n), n.H)

	bar := &rasm.InputEvent{X: n.X + 2, Y: n.Y + 30}

	bar.Delta = -1
	require.Equal(t, 1, n.Wheel(bar))
	require.Greater(t, n.Scroll, 0)
	require.Zero(t, n.Current)

	ctrl := &rasm.InputEvent{X: n.X + 2, Y: n.Y + 30, Mods: rasm.Ctrl, Delta: -1}
	n.Wheel(ctrl)

	require.Equal(t, 1, n.Current)

	tall := overflowSide(2000)
	tall.Wheel(bar)
	require.Zero(t, tall.Scroll)
	require.Equal(t, 1, tall.Current) // today's behaviour: the bar cycles tabs
}

func TestSidetabs_Press(t *testing.T) {
	n := overflowSide(140)
	s := coretest.New(n, 200, 140)

	defer s.Close()

	s.Frame()
	rasm.Arrange(n, 0, 0, 200, 140, s.Ctx.RD)
	s.Frame()
	require.False(t, s.Ctx.Animating())
	s.Click(8, 136, 0)

	goal := n.Scroll
	require.Positive(t, goal)
	s.Frame()

	if !anim.Available() {
		require.Equal(t, sideTabY(n, 0)-goal, sideTabYS(n, 0))

		return
	}

	require.Equal(t, sideTabY(n, 0), sideTabYS(n, 0))
	s.Advance(45 * time.Millisecond)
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

func TestSideBarW(t *testing.T) {
	n := overflowSide(100)
	total := sideExtent(n)
	n.SelectTab(11)
	require.Equal(t, total-n.H, n.Scroll)
	requireSideVisible(t, n, 11)
	n.SelectTab(0)
	require.Zero(t, n.Scroll)

	bw := sideBarW(n)
	n.Press(&rasm.InputEvent{X: n.X + bw/2, Y: n.Y + n.H - 2})
	require.Greater(t, n.Scroll, 0)
	require.Zero(t, n.Current)

	mid := n.Scroll
	n.Press(&rasm.InputEvent{X: n.X + bw/2, Y: n.Y + 2})
	require.Less(t, n.Scroll, mid)

	n.Scroll = 100000
	n.Arrange(testRD)
	require.Equal(t, total-n.H, n.Scroll)

	n.H = 2000
	n.Arrange(testRD)
	require.Zero(t, n.Scroll)
}

func fillSentinel(r *gpu.Raster, w, h int) {
	r.FillRect(0, 0, float32(w), float32(h), [4]float32{1, 0, 1, 1})
}

func TestSidetabs_Draw(t *testing.T) {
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
