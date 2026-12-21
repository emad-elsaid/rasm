// SPDX-License-Identifier: GPL-3.0-or-later

package scroll

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/gpu"
	"github.com/stretchr/testify/require"
)

// shared: frame setup and drawing assertions use the same renderer in serial tests.
var testRD = rasm.NewRenderer()

func testFrame(r *gpu.Raster) *rasm.Renderer {
	testRD.Theme = rasm.ActiveTheme()
	testRD.BeginFrame(r, r.Width(), r.Height())

	return testRD
}

type wrapProbe struct {
	rasm.Base
	fullW, fitH, wrapH int
}

func (c *wrapProbe) Measure(_ *rasm.Renderer) (int, int) {
	h := c.fitH
	if c.W < c.fullW {
		h = c.wrapH
	}

	return max(c.W, c.fullW), h
}

func (w *wrapProbe) WidgetInfo() rasm.Metadata {
	return rasm.Metadata{Name: "scroll-wrap-probe"}
}

// newWrapProbe builds content taller than it looks once squeezed under fullW.
func newWrapProbe(t *testing.T, h, fullW, fitH, wrapH int) (*Scroll, *rasm.Base) {
	t.Helper()

	sc := New(nil, Opt{})

	sc.HeightUnits = float32(h) / float32(rasm.Unit())

	kid := rasm.InitBase(&wrapProbe{
		fullW: fullW,
		fitH:  fitH,
		wrapH: wrapH,
	})
	kid.SetEvents(true) // makes Hit return the child itself
	sc.Add(kid)

	return sc, kid
}

func settleScroll(sc *Scroll, w, h int) {
	rasm.MeasureReset()

	sc.X, sc.Y, sc.W, sc.H = 0, 0, w, h
	sc.Arrange(testRD)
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

func TestScrollLaneW(t *testing.T) {
	t.Run("ScrollViewLane", func(t *testing.T) {
		const w, h = 300, 200

		bar := BarWidth(testRD)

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
				require.Equal(t, tt.wantLane, scrollLaneW(testRD, sc))
				require.Equal(t, tt.wantH, kid.H, "the child height is the post-squeeze measurement")
				require.Equal(t, tt.wantMax, scrollMax(testRD, sc))

				// the right edge belongs to the bar only in scrolling mode
				if tt.wantLane == 0 {
					require.Same(t, kid, sc.Hit(w-1, 10))
				} else {
					require.Same(t, &sc.Base, sc.Hit(w-1, 10))
					require.Same(t, kid, sc.Hit(w-bar-1, 10))
				}

				// only the scrolling mode draws the bar
				r := gpu.NewRaster(w, h)
				rd := testFrame(r)
				sc.DrawTree(rd)
				rd.EndFrame()

				if tt.wantLane == 0 {
					require.Zero(t, drawnPixels(r), "a fitting scroll view draws no bar")
				} else {
					require.Positive(t, drawnPixels(r), "an overflowing scroll view draws the bar")
				}

				// a second pass keeps the same mode and geometry
				settleScroll(sc, w, h)
				require.Equal(t, tt.wantW, kid.W)
				require.Equal(t, tt.wantLane, scrollLaneW(testRD, sc))
			})
		}
	})

	t.Run("ScrollViewLaneStableWhenSqueezed", func(t *testing.T) {
		const w, h = 300, 200

		bar := BarWidth(testRD)
		sc, kid := newWrapProbe(t, h, w, h-20, h+80)

		// previously squeezed under the lane: text wrapped and overflowed
		rasm.Arrange(kid, 0, 0, w-bar, h+80, testRD)
		rasm.MeasureReset()

		_, squeezedH := rasm.Natural(kid, testRD)
		require.Equal(t, h+80, squeezedH, "the squeezed child only overflows because of the lane")

		// widening measures at the full width first, so the lane is dropped
		settleScroll(sc, w, h)
		require.Equal(t, w, kid.W)
		require.Zero(t, scrollLaneW(testRD, sc))
		require.Zero(t, scrollMax(testRD, sc))

		// and the decision is a fixed point
		settleScroll(sc, w, h)
		require.Equal(t, w, kid.W)
		require.Zero(t, scrollLaneW(testRD, sc))
		require.Zero(t, scrollMax(testRD, sc))
	})

	t.Run("ScrollViewLaneShrinksIntoScroll", func(t *testing.T) {
		const w, h = 400, 200

		bar := BarWidth(testRD)
		sc, kid := newWrapProbe(t, h, 300, h-20, h+80)

		settleScroll(sc, w, h)
		require.Equal(t, w, kid.W)
		require.Zero(t, scrollLaneW(testRD, sc))

		// narrowing past the comfortable width wraps the text and takes the lane
		const narrow = 280

		settleScroll(sc, narrow, h)
		require.Equal(t, narrow-bar, kid.W)
		require.Equal(t, bar, scrollLaneW(testRD, sc))
		require.Equal(t, h+80, kid.H, "the squeezed child wraps to its taller height")
		require.Equal(t, h+80-h, scrollMax(testRD, sc))

		settleScroll(sc, narrow, h)
		require.Equal(t, narrow-bar, kid.W)
		require.Equal(t, bar, scrollLaneW(testRD, sc))
		require.Equal(t, h+80, kid.H)
		require.Equal(t, h+80-h, scrollMax(testRD, sc))
	})
}

func TestScrollMax(t *testing.T) {
	// The scroll range must include the extra height caused by wrapping beside the scrollbar.
	t.Run("ScrollViewSqueezedBottomReachable", func(t *testing.T) {
		const row = 10

		bar := BarWidth(testRD)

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
				require.Equal(t, bar, scrollLaneW(testRD, sc))

				squeezedH := tt.fitH
				if tt.w-bar < tt.fullW {
					squeezedH = tt.wrapH
				}

				require.Equal(t, squeezedH, kid.H, "the child height follows the squeezed measurement")
				require.Equal(t, squeezedH-tt.h, scrollMax(testRD, sc))

				sc.Scroll = scrollMax(testRD, sc)
				sc.Arrange(testRD)
				require.Equal(t, sc.Y+sc.H, kid.Y+kid.H)

				last := sc.Y - sc.Scroll + squeezedH - row
				require.GreaterOrEqual(t, last, sc.Y, "the last row starts inside the view")
				require.LessOrEqual(t, last+row, sc.Y+sc.H, "the last row ends inside the view")
			})
		}
	})

	t.Run("ScrollView", func(t *testing.T) {
		sc := New(nil, Opt{})
		require.NotNil(t, sc)

		content := New(nil, Opt{}) // a tall page: a nested scroll measures 15 units

		content.Rows = 15
		sc.Add(content)

		sc.Rows = 5

		_, h := rasm.Natural(sc, testRD)
		require.Equal(t, 5*rasm.Unit(), h)

		sc.X, sc.Y, sc.W, sc.H = 0, 0, 100, 100

		sc.Scroll = 50
		sc.Arrange(testRD)
		require.Equal(t, 50, sc.Scroll)
		require.Equal(t, -50, content.Y)
		require.Equal(t, 300, content.H) // at least the content, not the view

		// wheel scrolls down by 2 units per notch; clamps at the end
		sc.Wheel(&rasm.InputEvent{Delta: -1})
		require.Equal(t, 50+2*rasm.Unit(), sc.Scroll)

		sc.Scroll = scrollMax(testRD, sc)
		sc.WheelRem = -5 // a carried sub-pixel remainder is dropped at the end
		sc.Wheel(&rasm.InputEvent{Delta: -1, WheelY: -1})
		require.Equal(t, scrollMax(testRD, sc), sc.Scroll)
		require.Zero(t, sc.WheelRem)
	})
}
