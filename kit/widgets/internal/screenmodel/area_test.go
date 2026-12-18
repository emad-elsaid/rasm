// SPDX-License-Identifier: GPL-3.0-or-later

package screenmodel

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/sidebar"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestArea_ActionZoneAt(t *testing.T) {
	t.Run("BeyondTwenty", func(t *testing.T) {
		a := &Area{}
		for i := range 25 {
			az := a.azoneAdd(azoneRegion)
			require.NotNil(t, az)
			az.Rect = kit.NewRct(i, i, 0, 1)
		}
		require.NotNil(t, a.actionZoneAt(24, 0))
	})

	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	require.Len(t, a.azones, 4)

	for _, az := range a.azones {
		require.Equal(t, azoneArea, az.Type)
	}
	// the bottom-left corner zone (screen space, y up)
	tot := a.totrct
	require.NotNil(t, a.actionZoneAt(tot.Xmin, tot.Ymin))
	// the window point of that corner hits the screen (favoring action zones)
	corner := spaceToWindow(kit.NodeRect(r.scr), &kit.Rect{
		Xmin: tot.Xmin, Xmax: tot.Xmin,
		Ymin: tot.Ymin, Ymax: tot.Ymin,
	})
	require.Same(t, &r.scr.Base, r.ctx.HitAt(corner.Xmin, corner.Ymin))
	require.Equal(t, kit.CursorCrosshair, r.scr.CursorAt(corner.Xmin, corner.Ymin))
}

func TestArea_Region(t *testing.T) {
	r := newScreenRig(t, 600)
	a := r.scr.area(0)
	hdr, _ := headerOf(t, a)
	r.layout()

	require.Equal(t, "header", RegionName(hdr))
	require.Equal(t, 1, hdr.Geom.Rowspan)
	require.Equal(t, 1, hdr.Geom.Columnspan)
	require.Equal(t, "top", RegionSide(hdr))
	require.Equal(t, 26, RegionSize(hdr))
	require.False(t, RegionHidden(hdr))
	require.False(t, RegionOverlap(hdr))

	// a header is fixed height: "size" is accepted but not applied
	require.True(t, RegionSetSize(hdr, 34))
	require.Equal(t, 26, RegionSize(hdr))
	r.layout()
	require.Equal(t, 26, hdr.H)
	require.False(t, RegionSetSize(hdr, -1))
	require.False(t, RegionSetSize(hdr, 20000))

	// a non-fixed side region takes its size
	sb := sidebar.New(sidebar.Opt{}).BaseWidget()
	require.True(t, a.Add(sb))
	r.layout()
	require.True(t, RegionSetSize(sb, 210))
	require.Equal(t, 210, RegionSize(sb))
	r.layout()
	require.Equal(t, 210, sb.W)

	checkHeaderProps(t, r, hdr)

	// one region of each type: no second header in the same area
	other := label.New("", label.Opt{}).BaseWidget()
	other.SetGeometry(kit.Geom{Rowspan: 3})
	require.True(t, RegionSetName(other, "toolbar"))
	require.Equal(t, 3, other.Geom.Rowspan)
	other.SetGeometry(kit.Geom{Rowspan: 3, Columnspan: 2})
	require.Equal(t, "toolbar", RegionName(other))
	require.True(t, a.Add(other))
	require.False(t, RegionSetName(other, "header"))
	require.False(t, RegionSetName(other, "not_a_region"))
	require.True(t, RegionSetName(other, "toolbar"))
}
