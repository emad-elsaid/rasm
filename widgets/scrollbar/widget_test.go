// SPDX-License-Identifier: GPL-3.0-or-later

package scrollbar

import (
	"testing"

	"github.com/emad-elsaid/rasm"
	"github.com/emad-elsaid/rasm/input"
	"github.com/stretchr/testify/require"
)

func TestScrollbar_SetVertical(t *testing.T) {
	rd := rasm.NewRenderer()
	sb := rasm.Init(&Scrollbar{})
	width, height := rasm.Layout(sb, rd, rasm.Loose(0)).Preferred()
	require.Greater(t, height, width)

	sb.SetVertical(false)

	w, h := rasm.Layout(sb, rd, rasm.Loose(0)).Preferred()
	require.InDelta(t, height, w, 0)
	require.InDelta(t, width, h, 0)
}

func TestScrollbar_Drag(t *testing.T) {
	for _, horizontal := range []bool{false, true} {
		sb := rasm.Init(&Scrollbar{Horizontal: horizontal, Factor: 0.01})
		ctx := rasm.NewContext(sb)
		t.Cleanup(ctx.Free)

		var amounts []float64

		ctx.Tap = func(e rasm.Event) {
			if event, ok := e.(rasm.ScrollEvent); ok {
				amounts = append(amounts, event.Amount)
			}
		}

		rd := rasm.RendererOf(sb)
		rasm.Layout(sb, rd, rasm.Tight(12, 102)).At(rd, 0, 0)

		press := input.Event{X: 6, Y: 51}
		drag := input.Event{Dy: 10}

		if horizontal {
			rd := rasm.RendererOf(sb)
			rasm.Layout(sb, rd, rasm.Tight(float32(sb.Box().H), float32(sb.Box().W))).At(rd, 0, 0)

			press.X, press.Y = press.Y, press.X
			drag.Dx, drag.Dy = drag.Dy, drag.Dx
		}

		sb.Press(&press)
		sb.Drag(&drag)
		require.InDeltaSlice(t, []float64{0.495, 0.595}, amounts, 1e-9)
	}
}

func TestScrollbar_Wheel(t *testing.T) {
	sb := rasm.Init(&Scrollbar{})
	require.NotNil(t, sb)

	rd := rasm.RendererOf(sb)
	rasm.Layout(sb, rd, rasm.Tight(12, 200)).At(rd, 0, 0)

	sb.Value, sb.Factor = 0.25, 0.5

	track, thumb, length := sb.rects()
	require.Equal(t, 198, length) // the track is inset 1 px top and bottom
	require.Positive(t, track.Dy())
	require.Positive(t, thumb.Dy())
	require.InDelta(t, 0.25*200, float64(thumb.Min.Y), 0)

	// set/get first/last clamp to 0..1
	sb.SetFirst(-1)
	require.InDelta(t, 0.0, sb.Value, 0)
	sb.SetLast(2)
	require.InDelta(t, 1.0, sb.Factor, 0)

	// wheel asks the client for a unit step
	var got rasm.ScrollEvent

	ctx := rasm.NewContext(sb)

	ctx.Tap = func(e rasm.Event) {
		if event, ok := e.(rasm.ScrollEvent); ok {
			got = event
		}
	}

	sb.Wheel(&input.Event{Delta: -3})
	require.Equal(t, 1, got.Mode)
	require.InDelta(t, 3.0, got.Amount, 0)
}

func TestScrollbar_MoveTo(t *testing.T) {
	sb := rasm.Init(&Scrollbar{})

	rd := rasm.RendererOf(sb)
	rasm.Layout(sb, rd, rasm.Tight(12, 100)).At(rd, 0, 0)

	sb.Value, sb.Factor = 0.8, 1.0

	var got float64

	ctx := rasm.NewContext(sb)

	ctx.Tap = func(e rasm.Event) {
		if event, ok := e.(rasm.ScrollEvent); ok {
			got = event.Amount
		}
	}

	sb.moveTo(0.9) // span 0.2: max first is 0.8
	require.InDelta(t, 0.8, got, 1e-9)
}
