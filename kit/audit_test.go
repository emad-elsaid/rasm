// Regression tests for the full-port audit findings.
// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestVectorKeyCopyPaste(t *testing.T) {
	root := NewNode("column")
	root.Flags |= NFVector
	ctx := NewContext(root)
	a, b := NewNode("number"), NewNode("number")
	a.Value, b.Value = 1, 2
	root.Add(a)
	root.Add(b)

	require.Equal(t, 1, vectorKey(root, &Event{Keysym: "c", Mods: Ctrl | Alt}))
	require.Equal(t, "[1.000, 2.000]", ctx.ClipboardGet())

	ctx.ClipboardSet("[4, 5]")
	require.Equal(t, 1, vectorKey(root, &Event{Keysym: "v", Mods: Ctrl | Alt}))
	require.InDelta(t, 4.0, a.Value, 0)
	require.InDelta(t, 5.0, b.Value, 0)

	// without both modifiers it is not the vector's key
	require.Zero(t, vectorKey(root, &Event{Keysym: "c", Mods: Ctrl}))
}

func TestLabelDrawsItsIcon(t *testing.T) {
	r := drawRig(80, 24)
	n := NewNode("label")
	n.Icon = IconsLookup("CHECKMARK")
	n.X, n.Y, n.W, n.H = 0, 0, 40, 20
	n.Class.Draw(n)
	ink := 0
	for y := 0; y < 20; y++ {
		for x := 0; x < 40; x++ {
			if pixel(r, x, y)&0x00FFFFFF != 0 {
				ink++
			}
		}
	}
	require.Greater(t, ink, 0, "an icon-only label draws the icon")
}

func TestGetColorValueAndBg(t *testing.T) {
	n := NewNode("column")
	n.Color = [4]float32{0.1, 0.2, 0.3, 0.4}
	for _, key := range []string{"color", "value", "bg"} {
		c, ok := GetColor(n, key)
		require.True(t, ok, key)
		require.Equal(t, n.Color, c)
	}
}

func TestPopupDamageMarginIncludesShadow(t *testing.T) {
	n := NewNode("column")
	n.Class = &Class{Name: "popup-test", Flags: ClsPopup}
	require.GreaterOrEqual(t, damageMargin(n, true),
		int(float32(activeTheme.MenuShadowWidth)*scaleFac)+6)
}

func TestRoundBoxHonorsCorners(t *testing.T) {
	r := drawRig(60, 30)
	RoundBox(10, 5, 40, 20, 8, CnrTL, [4]float32{1, 1, 1, 1})
	// top-left is rounded away, bottom-left stays square
	require.Zero(t, pixel(r, 10, 5)&0x00FFFFFF)
	require.NotZero(t, pixel(r, 10, 24)&0x00FFFFFF)
}
