// Tests for the icon layer: lookups, tints, the SVG raster path and
// the text+icon placement.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/emad-elsaid/bui-go/gpu"
	"github.com/emad-elsaid/bui-go/kit/icons"
	"github.com/stretchr/testify/require"
)

func TestIconsLookup(t *testing.T) {
	// Blender's SVG icons come first, BUI's vector icons after
	require.Equal(t, SVGBase, IconsLookup("NONE"))
	require.Greater(t, IconsLookup("TRASH"), SVGBase)
	require.Equal(t, "TRASH", IconName(IconsLookup("TRASH")))
	require.Equal(t, "ADD", IconName(IconsLookup("ADD")))
	require.Zero(t, IconsLookup(""))
	require.Zero(t, IconsLookup("NO_SUCH_ICON"))

	// every listed name maps back to its own index
	require.Equal(t, 781, icons.SVGCount())
	require.Equal(t, 787, IconListCount())

	for i := range IconListCount() {
		name := IconListName(i)
		require.NotEmpty(t, name, "list entry %d", i)
		require.Equal(t, name, IconName(IconsLookup(name)))
	}
	require.Zero(t, IconListName(IconListCount()))
}

func TestIconTint(t *testing.T) {
	// SCENE_DATA is kind 1: the scene tint
	tint := IconTint(IconsLookup("SCENE_DATA"))
	require.NotNil(t, tint)
	require.InDelta(t, 0xcc/255.0, float64(tint[0]), 1e-6)
	require.InDelta(t, 0xcc/255.0, float64(tint[1]), 1e-6)
	require.InDelta(t, 0xcc/255.0, float64(tint[2]), 1e-6)
	require.Nil(t, IconTint(IconsLookup("TRASH"))) // mono: the text color
}

func TestIconImage(t *testing.T) {
	white := [4]float32{1, 1, 1, 1}
	right := IconImage("RIGHTARROW", 16, white)
	require.NotNil(t, right)
	require.Equal(t, 7, right.W)
	require.Equal(t, 11, right.H)

	down := IconImage("DOWNARROW_HLT", 16, white)
	require.NotNil(t, down)
	require.Equal(t, 11, down.W)
	require.Equal(t, 7, down.H)

	right17 := IconImage("RIGHTARROW", 17, white)
	require.NotNil(t, right17)
	require.Equal(t, 8, right17.W)
	require.Equal(t, 12, right17.H)
	require.NotZero(t, right17.PX[11*8+1]>>24, "scaling to rounded width reaches the bottom row")
}

func TestRenderer_Icon(t *testing.T) {
	r := drawRig(24, 24)
	testRD.Icon(IconsLookup("CHECKMARK"), 12, 12, nil, 1, 0)
	painted := 0

	for _, p := range r.Pixels() {
		if p&0x00FFFFFF != 0 {
			painted++
		}
	}
	require.Greater(t, painted, 0, "the checkmark paints coverage")

	ib := IconImage("CHECKMARK", 16, [4]float32{1, 1, 1, 1})
	require.NotNil(t, ib)
	require.Equal(t, 12, ib.W)
	require.Equal(t, 9, ib.H)
	require.Len(t, ib.PX, 12*9)
	ib20 := IconImage("CHECKBOX_HLT", 20, [4]float32{1, 1, 1, 1})
	require.NotNil(t, ib20)
	require.Equal(t, 15, ib20.W)
	require.Equal(t, 15, ib20.H)
	// ... and a 1600x1600 icon at 55 stays 55 in float32
	ib55 := IconImage("SCENE_DATA", 55, [4]float32{1, 1, 1, 1})
	require.NotNil(t, ib55)
	require.Equal(t, 55, ib55.W)
	require.Equal(t, 55, ib55.H)

	r2 := drawRig(24, 24)
	// MINUS is one of BUI's own vector icons (Blender has no SVG for it)
	viewID := IconsLookup("MINUS")
	require.Less(t, viewID, SVGBase)
	testRD.IconsDraw(viewID, 4, 4, 16, [4]float32{1, 1, 1, 1})
	painted = 0

	for _, p := range r2.Pixels() {
		if p&0x00FFFFFF != 0 {
			painted++
		}
	}
	require.Greater(t, painted, 0, "the vector icon path paints")
}

func TestRenderer_TextIcon(t *testing.T) {
	r := drawRig(120, 20)
	rect := Rect{0, 0, 120, 20}
	require.InDelta(t, float64(TextIconCX(rect, "")), float64(rect.Xmin)+60, 1e-6)
	require.Less(t, TextIconCX(rect, "label"), TextIconCX(rect, ""))
	testRD.TextIcon(rect, "label", IconsLookup("CHECKMARK"), [4]uint8{255, 255, 255, 255}, AlignCenter, true)
	var icon, label int

	for i, p := range r.Pixels() {
		if p&0x00FFFFFF == 0 {
			continue
		}
		if i%120 < 20 {
			icon++
		} else {
			label++
		}
	}
	require.Positive(t, icon, "centered labels keep their icon at the left edge")
	require.Positive(t, label)
}

func TestColorOver(t *testing.T) {
	over := ColorOver([4]uint8{255, 0, 0, 128}, [4]uint8{0, 0, 255, 255})
	// the C's float expression: back + (c-back) * a / 255 + 0.5
	require.Equal(t, uint8(128), over[0])
	require.Equal(t, uint8(0), over[1])
	require.Equal(t, uint8(127), over[2])
	require.Equal(t, uint8(255), over[3])

	sh := ColorShade([4]uint8{250, 10, 128, 200}, 20)
	require.Equal(t, [4]uint8{255, 30, 148, 200}, sh)
}

func painted(r *gpu.Raster) int {
	n := 0

	for _, p := range r.Pixels() {
		if p&0x00FFFFFF != 0 {
			n++
		}
	}

	return n
}

func TestRenderer_TextUnderline(t *testing.T) {
	defer testRD.TextUnderline(-1)
	col := [4]uint8{255, 255, 255, 255}
	r := drawRig(80, 24)
	testRD.TextIn(Rect{0, 0, 80, 24}, "File", col, AlignLeft, false)
	plain := painted(r)

	testRD.TextUnderline(0)
	ru := drawRig(80, 24)
	testRD.TextIn(Rect{0, 0, 80, 24}, "File", col, AlignLeft, false)
	require.Greater(t, painted(ru), plain, "the menu key underline paints")
}
