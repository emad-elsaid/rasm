// SPDX-License-Identifier: GPL-3.0-or-later
package rasm

import (
	"image"
	"testing"

	"github.com/emad-elsaid/rasm/gpu"
	"github.com/emad-elsaid/rasm/icons"
	"github.com/stretchr/testify/require"
)

func TestIconImage(t *testing.T) {
	// Scene icons use the first theme tint.
	tint := icons.SceneData().Tint()
	require.NotNil(t, tint)
	require.InDelta(t, 0xcc/255.0, float64(tint[0]), 1e-6)
	require.InDelta(t, 0xcc/255.0, float64(tint[1]), 1e-6)
	require.InDelta(t, 0xcc/255.0, float64(tint[2]), 1e-6)
	require.Nil(t, icons.Trash().Tint()) // mono: the text color

	white := [4]float32{1, 1, 1, 1}
	right := IconImage(icons.RightArrow(), 16, white)
	require.NotNil(t, right)
	require.Equal(t, 7, right.W)
	require.Equal(t, 11, right.H)

	down := IconImage(icons.DownArrowHlt(), 16, white)
	require.NotNil(t, down)
	require.Equal(t, 11, down.W)
	require.Equal(t, 7, down.H)

	right17 := IconImage(icons.RightArrow(), 17, white)
	require.NotNil(t, right17)
	require.Equal(t, 8, right17.W)
	require.Equal(t, 12, right17.H)
	require.NotZero(t, right17.PX[11*8+1]>>24, "scaling to rounded width reaches the bottom row")
}

func TestRenderer_Icon(t *testing.T) {
	t.Run("FolderOutlineFollowsWindowTheme", func(t *testing.T) {
		rd := NewRenderer()
		id := icons.FileFolder()
		render := func(border uint8) []uint32 {
			frame := gpu.NewRaster(24, 24)
			rd.BeginFrame(frame, 24, 24)

			palette := *rd.Theme

			palette.IconBorder = border
			rd.Theme = &palette
			rd.Fill(0, 0, 24, 24, [4]uint8{153, 153, 153, 255})
			rd.Icon(id, 12, 12, nil, 1, 16)

			return frame.Pixels()
		}
		plain := render(0)
		outlined := render(142)
		require.Equal(t, plain[12*24+12], outlined[12*24+12])
		require.NotEqual(t, plain, outlined)
		require.Equal(t, plain, render(0))
	})

	r := gpu.NewRaster(24, 24)

	testFrame(r).Icon(icons.Checkmark(), 12, 12, nil, 1, 0)

	painted := 0

	for _, p := range r.Pixels() {
		if p&0x00FFFFFF != 0 {
			painted++
		}
	}

	require.Positive(t, painted, "the checkmark paints coverage")

	ib := IconImage(icons.Checkmark(), 16, [4]float32{1, 1, 1, 1})
	require.NotNil(t, ib)
	require.Equal(t, 12, ib.W)
	require.Equal(t, 9, ib.H)
	require.Len(t, ib.PX, 12*9)

	ib20 := IconImage(icons.CheckboxHlt(), 20, [4]float32{1, 1, 1, 1})
	require.NotNil(t, ib20)
	require.Equal(t, 15, ib20.W)
	require.Equal(t, 15, ib20.H)

	// A 1600×1600 icon scaled to 55 pixels stays exactly 55 pixels wide in float32.
	ib55 := IconImage(icons.SceneData(), 55, [4]float32{1, 1, 1, 1})
	require.NotNil(t, ib55)
	require.Equal(t, 55, ib55.W)
	require.Equal(t, 55, ib55.H)

	r2 := gpu.NewRaster(24, 24)
	// MINUS has only a vector definition.
	viewID := icons.Minus()
	testFrame(r2).Icon(viewID, 12, 12, nil, 1, 16)

	painted = 0

	for _, p := range r2.Pixels() {
		if p&0x00FFFFFF != 0 {
			painted++
		}
	}

	require.Positive(t, painted, "the vector icon path paints")
}

func TestRenderer_TextIcon(t *testing.T) {
	r := gpu.NewRaster(120, 20)
	rect := image.Rect(0, 0, 120, 20)
	require.InDelta(t, float64(TextIconCX(rect, "")), float64(rect.Min.X)+60, 1e-6)
	require.Less(t, TextIconCX(rect, "label"), TextIconCX(rect, ""))
	testFrame(r).TextIcon(rect, "label", icons.Checkmark(), [4]uint8{255, 255, 255, 255}, AlignCenter, true)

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
	// Round each channel after interpolating in floating point.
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
	col := [4]uint8{255, 255, 255, 255}
	r := gpu.NewRaster(80, 24)
	rd := testFrame(r)

	rd.TextIn(image.Rect(0, 0, 80, 24), "File", col, AlignLeft, false)

	plain := painted(r)

	rd.TextUnderline(0)

	ru := gpu.NewRaster(80, 24)
	rd.BeginFrame(ru, ru.Width(), ru.Height())

	rd.TextIn(image.Rect(0, 0, 80, 24), "File", col, AlignLeft, false)
	require.Greater(t, painted(ru), plain, "the menu key underline paints")
}
