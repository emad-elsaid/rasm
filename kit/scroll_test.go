// Tests for the scroll view and the stand-alone scrollbar.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/stretchr/testify/require"
)

type wrapProbe struct {
	Base
	fullW, fitH, wrapH int
}

func (c *wrapProbe) Measure(_ *Renderer) (int, int) {
	h := c.fitH
	if c.W < c.fullW {
		h = c.wrapH
	}

	return max(c.W, c.fullW), h
}

func (w *wrapProbe) WidgetInfo() Metadata {
	return Metadata{Name: "scroll-wrap-probe"}
}

// newWrapProbe builds content taller than it looks once squeezed under fullW.
func newWrapProbe(t *testing.T, h, fullW, fitH, wrapH int) (*Node, *Node) {
	t.Helper()
	sc := NewScroll().BaseWidget()
	sc.HeightUnits = float32(h) / float32(Unit())
	kid := InitBase(&wrapProbe{
		fullW: fullW,
		fitH:  fitH,
		wrapH: wrapH,
	})
	kid.Flags |= NFEvents // makes Hit return the child itself
	sc.Add(kid)

	return sc, kid
}

func settleScroll(sc *Node, w, h int) {
	MeasureReset()
	sc.X, sc.Y, sc.W, sc.H = 0, 0, w, h
	testRD.scrollArrange(sc)
}

func drawnPixels(r *gpu.Raster) int {
	n := 0

	for _, px := range r.Pixels() {
		if px != 0 {
			n++
		}
	}

	return n
}

func TestScrollViewLane(t *testing.T) {
	const w, h = 300, 200
	bar := scrollBarWFor(testRD)

	tests := []struct {
		name           string
		fitH, wrapH    int
		wantLane       int
		wantW          int
		wantH, wantMax int
	}{
		{"fits at full width", h - 20, h + 60, 0, w, h, 0},
		{"overflows at full width", h + 50, h + 80, bar, w - bar, h + 80, h + 80 - h},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sc, kid := newWrapProbe(t, h, w, tt.fitH, tt.wrapH)
			settleScroll(sc, w, h)
			require.Equal(t, tt.wantW, kid.W, "the child gets the lane-free width when no bar is due")
			require.Equal(t, tt.wantLane, testRD.scrollLaneW(sc))
			require.Equal(t, tt.wantH, kid.H, "the child height is the post-squeeze measurement")
			require.Equal(t, tt.wantMax, testRD.scrollMax(sc))

			// the right edge belongs to the bar only in scrolling mode
			if tt.wantLane == 0 {
				require.Same(t, kid, scrollHit(sc, w-1, 10))
			} else {
				require.Same(t, sc, scrollHit(sc, w-1, 10))
				require.Same(t, kid, scrollHit(sc, w-bar-1, 10))
			}

			// only the scrolling mode draws the bar
			r := gpu.NewRaster(w, h)
			rd := testFrame(r)
			rd.scrollDrawTree(sc)
			rd.EndFrame()
			if tt.wantLane == 0 {
				require.Zero(t, drawnPixels(r), "a fitting scroll view draws no bar")
			} else {
				require.Positive(t, drawnPixels(r), "an overflowing scroll view draws the bar")
			}

			// a second pass keeps the same mode and geometry
			settleScroll(sc, w, h)
			require.Equal(t, tt.wantW, kid.W)
			require.Equal(t, tt.wantLane, testRD.scrollLaneW(sc))
		})
	}
}

func TestScrollViewLaneStableWhenSqueezed(t *testing.T) {
	const w, h = 300, 200
	bar := scrollBarWFor(testRD)
	sc, kid := newWrapProbe(t, h, w, h-20, h+80)

	// previously squeezed under the lane: text wrapped and overflowed
	Arrange(kid, 0, 0, w-bar, h+80, testRD)
	MeasureReset()
	_, squeezedH := Natural(kid, testRD)
	require.Equal(t, h+80, squeezedH, "the squeezed child only overflows because of the lane")

	// widening measures at the full width first, so the lane is dropped
	settleScroll(sc, w, h)
	require.Equal(t, w, kid.W)
	require.Zero(t, testRD.scrollLaneW(sc))
	require.Zero(t, testRD.scrollMax(sc))

	// and the decision is a fixed point
	settleScroll(sc, w, h)
	require.Equal(t, w, kid.W)
	require.Zero(t, testRD.scrollLaneW(sc))
	require.Zero(t, testRD.scrollMax(sc))
}

func TestScrollViewLaneShrinksIntoScroll(t *testing.T) {
	const w, h = 400, 200
	bar := scrollBarWFor(testRD)
	sc, kid := newWrapProbe(t, h, 300, h-20, h+80)

	settleScroll(sc, w, h)
	require.Equal(t, w, kid.W)
	require.Zero(t, testRD.scrollLaneW(sc))

	// narrowing past the comfortable width wraps the text and takes the lane
	const narrow = 280
	settleScroll(sc, narrow, h)
	require.Equal(t, narrow-bar, kid.W)
	require.Equal(t, bar, testRD.scrollLaneW(sc))
	require.Equal(t, h+80, kid.H, "the squeezed child wraps to its taller height")
	require.Equal(t, h+80-h, testRD.scrollMax(sc))

	settleScroll(sc, narrow, h)
	require.Equal(t, narrow-bar, kid.W)
	require.Equal(t, bar, testRD.scrollLaneW(sc))
	require.Equal(t, h+80, kid.H)
	require.Equal(t, h+80-h, testRD.scrollMax(sc))
}

// A width-dependent child must scroll to its real bottom: the range comes from
// the height measured after the lane squeezes it.
func TestScrollViewSqueezedBottomReachable(t *testing.T) {
	const row = 10
	bar := scrollBarWFor(testRD)

	tests := []struct {
		name        string
		w, h        int
		fullW       int
		fitH, wrapH int
	}{
		{"child fits the parent width", 400, 100, 200, 130, 200},
		{"lane squeeze wraps past the view", 300, 100, 300, 110, 121},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sc, kid := newWrapProbe(t, tt.h, tt.fullW, tt.fitH, tt.wrapH)
			settleScroll(sc, tt.w, tt.h)
			require.Equal(t, bar, testRD.scrollLaneW(sc))

			squeezedH := tt.fitH
			if tt.w-bar < tt.fullW {
				squeezedH = tt.wrapH
			}
			require.Equal(t, squeezedH, kid.H, "the child height follows the squeezed measurement")
			require.Equal(t, squeezedH-tt.h, testRD.scrollMax(sc))

			sc.Scroll = testRD.scrollMax(sc)
			testRD.scrollArrange(sc)
			require.Equal(t, sc.Y+sc.H, kid.Y+kid.H)
			last := sc.Y - sc.Scroll + squeezedH - row
			require.GreaterOrEqual(t, last, sc.Y, "the last row starts inside the view")
			require.LessOrEqual(t, last+row, sc.Y+sc.H, "the last row ends inside the view")
		})
	}
}

func TestScrollView(t *testing.T) {
	sc := NewScroll().BaseWidget()
	require.NotNil(t, sc)
	content := NewScroll().BaseWidget() // a tall page: a nested scroll measures 15 units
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
	sc.Widget.(*Scroll).WheelRem = -5 // a carried sub-pixel remainder is dropped at the end
	scrollWheel(sc, &InputEvent{Delta: -1, WheelY: -1})
	require.Equal(t, testRD.scrollMax(sc), sc.Scroll)
	require.Zero(t, sc.Widget.(*Scroll).WheelRem)
}

func TestScrollbarFractions(t *testing.T) {
	sb := NewScrollbar().BaseWidget()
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
	sb := NewScrollbar().BaseWidget()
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
