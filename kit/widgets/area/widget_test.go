// SPDX-License-Identifier: GPL-3.0-or-later

package area_test

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/emad-elsaid/bui-go/kit/coretest"
	"github.com/emad-elsaid/bui-go/kit/widgets/area"
	"github.com/emad-elsaid/bui-go/kit/widgets/areaheader"
	"github.com/emad-elsaid/bui-go/kit/widgets/column"
	"github.com/emad-elsaid/bui-go/kit/widgets/label"
	"github.com/emad-elsaid/bui-go/kit/widgets/panel"
	"github.com/emad-elsaid/bui-go/kit/widgets/screen"
	"github.com/emad-elsaid/bui-go/kit/widgets/sidebar"
	"github.com/stretchr/testify/require"
)

func areaBody(name string) *kit.Base {
	return column.New(column.Opt{}, label.New(name, label.Opt{})).BaseWidget()
}

func TestAreaRegionsMapping(t *testing.T) {
	header := label.New("header", label.Opt{})
	body := areaBody("body")
	sideContent := sidebar.New(sidebar.Opt{}, panel.New("Tools", panel.Opt{}))
	resized := [2]int{}
	a := area.New("3D Viewport", body, area.Opt{
		Fill:   true,
		Header: []kit.Widget{header},
	}, screen.ApplyRegion(label.New("footer", label.Opt{}), screen.RegionOpts{
		Region: screen.RegionFooter,
		Hidden: true,
	}), screen.ApplyRegion(sideContent, screen.RegionOpts{
		Region:    screen.RegionSidebar,
		Side:      "right",
		Size:      new(220),
		Overlap:   new(false),
		Hotkey:    "n",
		Resizable: new(false),
		MaxSize:   new(320),
		OnResize:  func(size int, hidden bool) { resized = [2]int{size, kit.Btoi(hidden)} },
	}))
	require.Equal(t, "area", a.Type())
	require.Equal(t, "3D Viewport", a.Editor())
	require.Equal(t, 1, a.Fill)
	require.Len(t, a.Kids, 4)

	hdr := kit.As[*areaheader.Areaheader](screen.AreaRegionOf(a, screen.RegionHeader))
	require.NotNil(t, hdr)
	require.Equal(t, "areaheader", hdr.Type())
	require.Same(t, header.BaseWidget(), hdr.Kids[0])
	require.Zero(t, header.Weight, "header children keep their natural width")
	require.Same(t, body.Widget, screen.AreaRegionOf(a, screen.RegionWindow))
	require.Same(t, sideContent, screen.AreaRegionOf(a, screen.RegionSidebar))

	require.Equal(t, screen.RegionSidebar, screen.RegionName(sideContent))
	require.Equal(t, "top", screen.RegionSide(hdr), "the header's default side")
	require.Equal(t, "right", screen.RegionSide(sideContent))
	require.Equal(t, 220, screen.RegionSize(sideContent))
	require.False(t, screen.RegionOverlap(sideContent))
	require.False(t, screen.RegionResizable(sideContent))
	require.Equal(t, 320, screen.RegionMaxSize(sideContent))
	require.Equal(t, "n", screen.RegionHotkey(sideContent))
	require.False(t, screen.RegionHidden(sideContent))
	footer := screen.AreaRegionOf(a, screen.RegionFooter)
	require.NotNil(t, footer)
	require.True(t, screen.RegionHidden(footer))
	require.Equal(t, "bottom", screen.RegionSide(footer))
	require.Empty(t, screen.RegionName(screen.AreaRegionOf(a, screen.RegionWindow)))

	ctx := coretest.Bind(column.New(column.Opt{}, a))
	ctx.Configure(800, 500)
	ctx.Deliver(sideContent.BaseWidget(), kit.NewEvent(sideContent.BaseWidget(), kit.EvResize, nil, 240, 1))
	require.Equal(t, [2]int{240, 1}, resized)

	require.Equal(t, "", (*area.Area)(nil).Editor())
	require.Equal(t, "", screen.AreaFull(nil))
	require.Empty(t, screen.RegionName(nil))
	require.Zero(t, screen.RegionSize(nil))
}
