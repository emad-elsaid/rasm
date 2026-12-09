// Tests for tabs, the scroll view and the stand-alone scrollbar.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTabsSelectAndPages(t *testing.T) {
	tabs := NewNode("tabs")
	require.NotNil(t, tabs)
	tabs.Items.V = []string{"One", "Two"}
	p1, p2 := labelNode("page one"), labelNode("page two")
	tabs.Add(p1)
	tabs.Add(p2)
	tabs.X, tabs.Y, tabs.W, tabs.H = 0, 0, 200, 100
	tabs.Current = 0
	Natural(tabs, testRD)
	testRD.tabsArrange(tabs)
	require.NotZero(t, p1.Flags&NFVisible)
	require.Zero(t, p2.Flags&NFVisible)

	// the second tab starts after the first's text width + 2 units + 2 px
	tx, tw := testRD.tabGeom(tabs, 1)
	require.Greater(t, tx, 0)
	tabsPress(tabs, &InputEvent{X: tx + tw/2, Y: 5})
	require.Equal(t, 1, tabs.Current)
	testRD.tabsArrange(tabs)
	require.NotZero(t, p2.Flags&NFVisible)
	require.Zero(t, p1.Flags&NFVisible)

	// Ctrl+wheel cycles (delta > 0 goes back)
	tabsWheel(tabs, &InputEvent{Mods: Ctrl, Delta: 1})
	require.Equal(t, 0, tabs.Current)
}

func TestTabsMeasure(t *testing.T) {
	tabs := NewNode("tabs")
	tabs.Items.V = []string{"A", "BB"}
	page := labelNode("wide page")
	tabs.Add(page)
	w, h := Natural(tabs, testRD)
	pw, ph := Natural(page, testRD)
	require.Equal(t, tabH()+ph, h)
	require.GreaterOrEqual(t, w, pw)
	tabsW := 0
	for _, s := range tabs.Items.V {
		tabsW += int(testRD.TextWidth(s, false)) + 2*Unit() + 2
	}
	require.GreaterOrEqual(t, w, tabsW)
}

func TestScrollView(t *testing.T) {
	sc := NewNode("scroll")
	require.NotNil(t, sc)
	content := NewNode("scroll") // a tall page: a nested scroll measures 15 units
	content.Rows = 15
	sc.Add(content)
	sc.Rows = 5
	_, h := Natural(sc, testRD)
	require.Equal(t, 5*Unit(), h)
	sc.X, sc.Y, sc.W, sc.H = 0, 0, 100, 100

	sc.Scroll = 50
	testRD.scrollArrange(sc)
	require.Equal(t, 50, sc.Scroll)
	require.Equal(t, -50, content.Y)
	require.Equal(t, 300, content.H) // at least the content, not the view

	// wheel scrolls down by 2 units per notch; clamps at the end
	scrollWheel(sc, &InputEvent{Delta: -1})
	require.Equal(t, 50+2*Unit(), sc.Scroll)
	sc.Scroll = testRD.scrollMax(sc)
	sc.WheelRem = -5 // a carried sub-pixel remainder is dropped at the end
	scrollWheel(sc, &InputEvent{Delta: -1, WheelY: -1})
	require.Equal(t, testRD.scrollMax(sc), sc.Scroll)
	require.Zero(t, sc.WheelRem)
}

func TestScrollbarFractions(t *testing.T) {
	sb := NewNode("scrollbar")
	require.NotNil(t, sb)
	sb.X, sb.Y, sb.W, sb.H = 0, 0, 12, 200
	sb.Value, sb.Factor = 0.25, 0.5
	track, thumb, length := sbRects(sb)
	require.Equal(t, 198, length) // the track is inset 1 px top and bottom
	require.Greater(t, track.H(), 0)
	require.Greater(t, thumb.H(), 0)
	require.Equal(t, 0.25*200, float64(thumb.Ymin))

	// set/get first/last clamp to 0..1
	require.True(t, ScrollbarSetNum(sb, "first", -1))
	require.InDelta(t, 0.0, sb.Value, 0)
	require.True(t, ScrollbarSetNum(sb, "last", 2))
	require.InDelta(t, 1.0, sb.Factor, 0)
	v, ok := ScrollbarGetNum(sb, "first")
	require.True(t, ok)
	require.InDelta(t, 0.0, v, 0)

	// wheel asks the client for a unit step
	var gotA, gotB float64
	ctx := NewContext(sb)
	ctx.Tap = func(e Event) {
		n, kind, ref, a, b := rawOf(e)
		_ = n
		_ = kind
		_ = ref
		_ = a
		_ = b
		if kind == EvScroll {
			gotA, gotB = a, b
		}
	}
	sbWheel(sb, &InputEvent{Delta: -3})
	require.Equal(t, 1.0, gotA)
	require.Equal(t, 3.0, gotB)
}

func TestScrollbarMovetoClampsSpan(t *testing.T) {
	sb := NewNode("scrollbar")
	sb.X, sb.Y, sb.W, sb.H = 0, 0, 12, 100
	sb.Value, sb.Factor = 0.8, 1.0
	var got float64
	ctx := NewContext(sb)
	ctx.Tap = func(e Event) {
		n, kind, ref, a, b := rawOf(e)
		_ = n
		_ = kind
		_ = ref
		_ = a
		_ = b
		if kind == EvScroll {
			got = b
		}
	}
	sbMoveto(sb, 0.9) // span 0.2: max first is 0.8
	require.InDelta(t, 0.8, got, 1e-9)
}
