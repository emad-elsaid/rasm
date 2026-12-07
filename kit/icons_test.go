// Tests for the icon layer: lookups, tints, the SVG raster path and
// the text+icon placement.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIconLookup(t *testing.T) {
	// Blender's SVG icons come first, BUI's vector icons after
	require.Equal(t, SVGBase, IconsLookup("NONE"))
	require.Greater(t, IconsLookup("TRASH"), SVGBase)
	require.Equal(t, "TRASH", IconName(IconsLookup("TRASH")))
	require.Equal(t, "ADD", IconName(IconsLookup("ADD")))
	require.Zero(t, IconsLookup(""))
	require.Zero(t, IconsLookup("NO_SUCH_ICON"))

	// every listed name maps back to its own index
	require.Equal(t, 781, len(svgIcons))
	require.Equal(t, 787, IconListCount())
	for i := 0; i < IconListCount(); i++ {
		name := IconListName(i)
		require.NotEmpty(t, name, "list entry %d", i)
		require.Equal(t, name, IconName(IconsLookup(name)))
	}
	require.Zero(t, IconListName(IconListCount()))
}

func TestIconTints(t *testing.T) {
	// SCENE_DATA is kind 1: the scene tint
	tint := IconTint(IconsLookup("SCENE_DATA"))
	require.NotNil(t, tint)
	require.InDelta(t, 0xcc/255.0, float64(tint[0]), 1e-6)
	require.InDelta(t, 0xcc/255.0, float64(tint[1]), 1e-6)
	require.InDelta(t, 0xcc/255.0, float64(tint[2]), 1e-6)
	require.Nil(t, IconTint(IconsLookup("TRASH"))) // mono: the text color
}

func TestIconRasterAndDraw(t *testing.T) {
	r := drawRig(24, 24)
	Icon(IconsLookup("CHECKMARK"), 12, 12, nil, 1, 0)
	painted := 0
	for _, p := range r.Pixels() {
		if p&0x00FFFFFF != 0 {
			painted++
		}
	}
	require.Greater(t, painted, 0, "the checkmark paints coverage")

	// the bitmap path returns a square pixmap at the requested size
	ib := IconImage("CHECKMARK", 16, [4]float32{1, 1, 1, 1})
	require.NotNil(t, ib)
	require.Equal(t, 16, ib.W)
	require.Equal(t, 16, ib.H)
	require.Len(t, ib.PX, 16*16)

	r2 := drawRig(24, 24)
	// MINUS is one of BUI's own vector icons (Blender has no SVG for it)
	viewID := IconsLookup("MINUS")
	require.Less(t, viewID, SVGBase)
	IconsDraw(viewID, 4, 4, 16, [4]float32{1, 1, 1, 1})
	painted = 0
	for _, p := range r2.Pixels() {
		if p&0x00FFFFFF != 0 {
			painted++
		}
	}
	require.Greater(t, painted, 0, "the vector icon path paints")
}

func TestTextIconLayout(t *testing.T) {
	r := drawRig(120, 20)
	rect := Rect{0, 0, 120, 20}
	require.InDelta(t, float64(TextIconCX(rect, "")), float64(rect.Xmin)+60, 1e-6)
	require.Less(t, TextIconCX(rect, "label"), TextIconCX(rect, ""))
	TextIcon(rect, "label", IconsLookup("CHECKMARK"), [4]uint8{255, 255, 255, 255}, AlignLeft, true)
	painted := 0
	for _, p := range r.Pixels() {
		if p&0x00FFFFFF != 0 {
			painted++
		}
	}
	require.Greater(t, painted, 0)
}

func TestColorHelpers(t *testing.T) {
	over := ColorOver([4]uint8{255, 0, 0, 128}, [4]uint8{0, 0, 255, 255})
	// the C's float expression: back + (c-back) * a / 255 + 0.5
	require.Equal(t, uint8(128), over[0])
	require.Equal(t, uint8(0), over[1])
	require.Equal(t, uint8(127), over[2])
	require.Equal(t, uint8(255), over[3])

	sh := ColorShade([4]uint8{250, 10, 128, 200}, 20)
	require.Equal(t, [4]uint8{255, 30, 148, 200}, sh)
}
