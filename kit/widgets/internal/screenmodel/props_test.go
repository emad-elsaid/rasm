// Tests for the screen/area/region subsystem: layout shapes, the area
// operators, action zones and edge resizing, region properties and layout,
// maximize/focus, the saved layout, event payloads and drawn pixels.
//
// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodel

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/stretchr/testify/require"
)

func TestRegionOverlap(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	_, main := headerOf(t, a)
	tb := label.New("tools", label.Opt{}).BaseWidget()
	require.True(t, RegionSetName(tb, "toolbar"))
	require.True(t, a.Add(tb))
	r.layout()

	require.True(t, regionOf(tb).Overlap)
	require.True(t, RegionOverlap(tb))
	require.Equal(t, 56, tb.W) // UI_TOOLBAR_WIDTH
	// the toolbar floats over the main region: the main keeps its width
	require.Equal(t, 600, main.W)
	require.Equal(t, tb.X, main.X)

	// overlap can be turned off; then it takes its share of the area
	require.True(t, RegionSetOverlap(tb, false))
	r.layout()
	require.False(t, regionOf(tb).Overlap)
	require.Equal(t, 56, main.X)
}

func TestRegionSetHotkey(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	hdr, _ := headerOf(t, a)
	r.layout()
	require.True(t, RegionSetHotkey(hdr, "n"))
	r.take()

	require.Equal(t, 1, a.Key(&kit.InputEvent{Keysym: "n"}))
	r.layout()
	require.Equal(t, 0, hdr.H)
	ev := r.take()
	e := findEvent(ev, hdr, kit.EvResize)
	require.NotNil(t, e)
	require.Equal(t, 26.0, e.a) // a = the region size
	require.Equal(t, 1.0, e.b)  // b = hidden
	require.NotNil(t, findEvent(ev, r.scr, kit.EvChange))

	require.Equal(t, 1, a.Key(&kit.InputEvent{Keysym: "n"}))
	r.layout()
	require.Equal(t, 26, hdr.H)
}
