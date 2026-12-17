// SPDX-License-Identifier: GPL-3.0-or-later

package scrollbar

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestScrollbarAxis(t *testing.T) {
	rd := kit.NewRenderer()
	sb := New(Opt{})
	width, height := kit.Natural(sb, rd)
	require.Greater(t, height, width)

	sb.SetVertical(false)
	w, h := kit.Natural(sb, rd)
	require.Equal(t, height, w)
	require.Equal(t, width, h)
}

func TestScrollbarFractions(t *testing.T) {
	sb := New(Opt{})
	require.NotNil(t, sb)
	sb.X, sb.Y, sb.W, sb.H = 0, 0, 12, 200
	sb.Value, sb.Factor = 0.25, 0.5
	track, thumb, length := sb.rects()
	require.Equal(t, 198, length) // the track is inset 1 px top and bottom
	require.Greater(t, track.H(), 0)
	require.Greater(t, thumb.H(), 0)
	require.Equal(t, 0.25*200, float64(thumb.Ymin))

	// set/get first/last clamp to 0..1
	sb.SetFirst(-1)
	require.InDelta(t, 0.0, sb.Value, 0)
	sb.SetLast(2)
	require.InDelta(t, 1.0, sb.Factor, 0)

	// wheel asks the client for a unit step
	var got kit.ScrollEvent
	ctx := kit.NewContext(sb)
	ctx.Tap = func(e kit.Event) {
		if event, ok := e.(kit.ScrollEvent); ok {
			got = event
		}
	}
	sb.Wheel(&kit.InputEvent{Delta: -3})
	require.Equal(t, 1, got.Mode)
	require.Equal(t, 3.0, got.Amount)
}

func TestScrollbarMovetoClampsSpan(t *testing.T) {
	sb := New(Opt{})
	sb.X, sb.Y, sb.W, sb.H = 0, 0, 12, 100
	sb.Value, sb.Factor = 0.8, 1.0
	var got float64
	ctx := kit.NewContext(sb)
	ctx.Tap = func(e kit.Event) {
		if event, ok := e.(kit.ScrollEvent); ok {
			got = event.Amount
		}
	}
	sb.moveTo(0.9) // span 0.2: max first is 0.8
	require.InDelta(t, 0.8, got, 1e-9)
}
