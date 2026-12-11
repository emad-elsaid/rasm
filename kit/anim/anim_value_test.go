//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAnimPropIds(t *testing.T) {
	require.Equal(t, PropScaleX, AnimProp("scaleX"))
	require.Equal(t, PropScaleX, AnimProp("scale-x"))
	require.Equal(t, PropScaleX, AnimProp("scale_x"))
	require.Equal(t, PropRotate, AnimProp("rotation"))
	require.Equal(t, PropBackgroundColor, AnimProp("bg"))
	require.Equal(t, PropOpacity, AnimProp("autoAlpha"))
	require.Zero(t, AnimProp(""))
	require.Zero(t, AnimPropName(0))

	interned := AnimProp("myProp")
	require.GreaterOrEqual(t, interned, PropFixed)
	require.Equal(t, interned, AnimProp("my-prop"))
	require.Equal(t, interned, AnimProp("MY_PROP"))
	require.Equal(t, "myProp", AnimPropName(interned))
}

func TestAnimParseValueNumbers(t *testing.T) {
	cases := []struct {
		text string
		val  float32
		unit int
		rel  int
		n    int
	}{
		{"100", 100, UnitNone, 0, 1},
		{"100px", 100, UnitPx, 0, 1},
		{"50%", 50, UnitPercent, 0, 1},
		{"2rem", 2, UnitRem, 0, 1},
		{"45deg", 45, UnitDeg, 0, 1},
		{".5turn", 0.5, UnitTurn, 0, 1},
		{"+=50", 50, UnitNone, 1, 1},
		{"-=50", 50, UnitNone, -1, 1},
		{"+50px", 50, UnitPx, 0, 1},
		{"  7em", 7, UnitEm, 0, 1},
	}
	for _, c := range cases {
		t.Run(c.text, func(t *testing.T) {
			var v [4]float32
			unit, rel := -1, -1
			require.Equal(t, c.n, AnimParseValue(c.text, &v, &unit, &rel))
			require.InDelta(t, c.val, v[0], 1e-6)
			require.Equal(t, c.unit, unit)
			require.Equal(t, c.rel, rel)
		})
	}
}

func TestAnimParseValueColors(t *testing.T) {
	cases := []struct {
		text string
		want [4]float32
	}{
		{"#f80", [4]float32{1, 136.0 / 255.0, 0, 1}},
		{"#ff8800cc", [4]float32{1, 136.0 / 255.0, 0, 204.0 / 255.0}},
		{"rgb(255 128 0 / 50%)", [4]float32{1, 128.0 / 255.0, 0, 0.5}},
		{"hsl(0 100% 50%)", [4]float32{1, 0, 0, 1}},
		{"red", [4]float32{1, 0, 0, 1}},
		{"rebeccapurple", [4]float32{0x66 / 255.0, 0x33 / 255.0, 0x99 / 255.0, 1}},
		{"transparent", [4]float32{0, 0, 0, 0}},
	}
	for _, c := range cases {
		t.Run(c.text, func(t *testing.T) {
			var v [4]float32
			unit, rel := -1, -1
			require.Equal(t, 4, AnimParseValue(c.text, &v, &unit, &rel))
			require.Equal(t, UnitColor, unit)
			require.Equal(t, 0, rel)
			for i := range c.want {
				require.InDelta(t, c.want[i], v[i], 1e-6, "component %d", i)
			}
		})
	}
}

func TestAnimParseValueInvalid(t *testing.T) {
	for _, text := range []string{"", "12abc", "nan", "inf", "not-a-value", "rgb(1 2)"} {
		t.Run(text, func(t *testing.T) {
			var v [4]float32
			unit, rel := -1, -1
			require.Zero(t, AnimParseValue(text, &v, &unit, &rel))
			require.Equal(t, UnitNone, unit)
			require.Equal(t, 0, rel)
		})
	}
}

func TestValueExitForgetsInternedNames(t *testing.T) {
	id := AnimProp("ephemeralProp")
	require.Equal(t, "ephemeralProp", AnimPropName(id))
	AnimExit()
	require.Empty(t, AnimPropName(id))
	require.Equal(t, PropScaleX, AnimProp("scaleX"), "fixed ids survive")
}
