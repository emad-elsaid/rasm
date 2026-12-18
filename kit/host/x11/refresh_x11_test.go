//go:build linux

// SPDX-License-Identifier: GPL-3.0-or-later

package x11

import (
	"image"
	"testing"
	"time"

	"github.com/jezek/xgb"
	"github.com/jezek/xgb/randr"
	"github.com/stretchr/testify/require"
)

func TestWindow_WatchOutputs(t *testing.T) {
	events, failures := len(xgb.NewEventFuncs), len(xgb.NewErrorFuncs)
	w := newCursorWindow(t)
	defer w.ctx.Free()
	defer w.Free()
	require.Len(t, xgb.NewEventFuncs, events)
	require.Len(t, xgb.NewErrorFuncs, failures)
	if !w.nextOutputCheck.IsZero() {
		_, err := randr.GetCrtcInfo(w.conn, 0, 0).Reply()
		require.Error(t, err, "a disappearing CRTC still completes its request")
		w.nextOutputCheck = time.Now().Add(-time.Second)
		w.RenderNow()
		require.True(t, w.nextOutputCheck.After(time.Now()))
	}
}

func TestModePeriod(t *testing.T) {
	mode := randr.ModeInfo{Htotal: 2200, Vtotal: 1125, DotClock: 148500000}
	require.Equal(t, time.Second/60, modePeriod(mode))
	mode.ModeFlags = randr.ModeFlagInterlace
	require.Equal(t, time.Second/120, modePeriod(mode))
	mode.ModeFlags = randr.ModeFlagDoubleScan
	require.Equal(t, time.Second/30, modePeriod(mode))
	mode.DotClock = 0
	require.Zero(t, modePeriod(mode))
}

func TestWindow_SelectOutput(t *testing.T) {
	start := time.Now()
	w := &Window{w: 100, h: 100, frameDue: start.Add(time.Second / 60), outputs: []output{
		{image.Rect(-100, 0, 0, 100), time.Second / 120},
		{image.Rect(0, 0, 100, 100), time.Second / 75},
	}}
	w.selectOutput(image.Pt(-60, 0))
	require.Equal(t, start.Add(time.Second/120), w.frameDue)
	w.selectOutput(image.Pt(-40, 0))
	require.Equal(t, start.Add(time.Second/75), w.frameDue)
	w.outputs = nil
	w.selectOutput(image.Point{})
	require.Equal(t, start.Add(time.Second/60), w.frameDue)
}
