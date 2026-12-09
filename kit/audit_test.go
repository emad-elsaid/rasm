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

	require.Equal(t, 1, vectorKey(root, &InputEvent{Keysym: "c", Mods: Ctrl | Alt}))
	require.Equal(t, "[1.000, 2.000]", ctx.ClipboardGet())

	ctx.ClipboardSet("[4, 5]")
	require.Equal(t, 1, vectorKey(root, &InputEvent{Keysym: "v", Mods: Ctrl | Alt}))
	require.InDelta(t, 4.0, a.Value, 0)
	require.InDelta(t, 5.0, b.Value, 0)

	// without both modifiers it is not the vector's key
	require.Zero(t, vectorKey(root, &InputEvent{Keysym: "c", Mods: Ctrl}))
}

func TestLabelDrawsItsIcon(t *testing.T) {
	r := drawRig(80, 24)
	n := NewNode("label")
	n.Icon = IconsLookup("CHECKMARK")
	n.X, n.Y, n.W, n.H = 0, 0, 40, 20
	n.Class.Draw(testRD, n)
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
		c, ok := getPropColor(n, key)
		require.True(t, ok, key)
		require.Equal(t, n.Color, c)
	}
}

func TestPopupDamageMarginIncludesShadow(t *testing.T) {
	n := NewNode("column")
	n.Class = NewClassFromFuncs(&Funcs{Name: "popup-test", Flags: ClsPopup})
	require.GreaterOrEqual(t, damageMargin(n, true),
		int(float32(ActiveTheme().MenuShadowWidth)*settingsNow().scale)+6)
}

func TestBoxDrawUsesWidgetBox(t *testing.T) {
	saved := ActiveTheme().Box
	defer updateActiveTheme(func(t *Theme) { t.Box = saved })
	updateActiveTheme(func(t *Theme) {
		t.Box = WCol{
			Inner: [4]uint8{10, 20, 30, 255}, Outline: [4]uint8{200, 0, 0, 255},
			Roundness: 0.5, BorderExtra: 1, NoEmboss: 1,
		}
	})
	n := NewNode("box")
	n.X, n.Y, n.W, n.H = 0, 0, 40, 30
	n.Corners = CnrAll

	// BorderExtra 1 widens the outline to two pixels
	r := drawRig(40, 30)
	n.Class.Draw(testRD, n)
	require.Equal(t, uint32(0x00C80000), pixel(r, 1, 15)&0x00FFFFFF)

	// BorderExtra <= -1 suppresses the outline entirely
	updateActiveTheme(func(t *Theme) { t.Box.BorderExtra = -1 })
	r = drawRig(40, 30)
	n.Class.Draw(testRD, n)
	require.Equal(t, uint32(0x000A141E), pixel(r, 1, 15)&0x00FFFFFF)
}

func TestRoundBoxHonorsCorners(t *testing.T) {
	r := drawRig(60, 30)
	testRD.RoundBox(10, 5, 40, 20, 8, CnrTL, [4]float32{1, 1, 1, 1})
	// top-left is rounded away, bottom-left stays square
	require.Zero(t, pixel(r, 10, 5)&0x00FFFFFF)
	require.NotZero(t, pixel(r, 10, 24)&0x00FFFFFF)
}
