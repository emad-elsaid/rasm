//go:build !noanim

// SPDX-License-Identifier: GPL-3.0-or-later
package anim

import (
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProperties_Prop(t *testing.T) {
	var props Properties

	require.Equal(t, PropScaleX, props.Prop("scaleX"))
	require.Equal(t, PropScaleX, props.Prop("scale-x"))
	require.Equal(t, PropScaleX, props.Prop("scale_x"))
	require.Equal(t, PropRotate, props.Prop("rotation"))
	require.Equal(t, PropBackgroundColor, props.Prop("bg"))
	require.Equal(t, PropOpacity, props.Prop("autoAlpha"))
	require.Zero(t, props.Prop(""))
	require.Empty(t, props.PropName(0))

	interned := props.Prop("myProp")
	require.GreaterOrEqual(t, interned, PropFixed)
	require.Equal(t, interned, props.Prop("my-prop"))
	require.Equal(t, interned, props.Prop("MY_PROP"))

	var other Properties

	require.Empty(t, other.PropName(interned))
	require.Equal(t, interned, other.Prop("brush-radius"))
	require.Equal(t, "brushRadius", other.PropName(interned))
	require.Equal(t, "myProp", props.PropName(interned))
}

func TestNamedRGB(t *testing.T) {
	for row := range strings.Lines(namedColors) {
		fields := strings.Fields(row)
		require.Len(t, fields, 2)

		want, err := strconv.ParseUint(fields[1], 16, 24)
		require.NoError(t, err)

		got, ok := namedRGB(fields[0])
		require.True(t, ok, fields[0])
		require.Equal(t, want, uint64(got), fields[0])
	}
}

func TestParseValue(t *testing.T) {
	t.Run("AnimParseValueNumbers", func(t *testing.T) {
		cases := []struct {
			text string
			val  float32
			unit int
			rel  int
		}{
			{"100", 100, UnitNone, 0},
			{"100px", 100, UnitPx, 0},
			{"50%", 50, UnitPercent, 0},
			{"2rem", 2, UnitRem, 0},
			{"45deg", 45, UnitDeg, 0},
			{".5turn", 0.5, UnitTurn, 0},
			{"+=50", 50, UnitNone, 1},
			{"-=50", 50, UnitNone, -1},
			{"+50px", 50, UnitPx, 0},
			{"  7em", 7, UnitEm, 0},
		}
		for _, c := range cases {
			t.Run(c.text, func(t *testing.T) {
				v, unit, rel, ok := ParseValue(c.text)
				require.True(t, ok)
				require.InDelta(t, c.val, v[0], 1e-6)
				require.Equal(t, c.unit, unit)
				require.Equal(t, c.rel, rel)
			})
		}
	})

	t.Run("AnimParseValueColors", func(t *testing.T) {
		cases := []struct {
			text string
			want [4]float32
		}{
			{"#f80", [4]float32{1, 136.0 / 255.0, 0, 1}},
			{"rgba(255.000000, 0.000000, 0.000000, 25%)", [4]float32{1, 0, 0, 0.25}},
			{"#ff8800cc", [4]float32{1, 136.0 / 255.0, 0, 204.0 / 255.0}},
			{"rgb(255 128 0 / 50%)", [4]float32{1, 128.0 / 255.0, 0, 0.5}},
			{"hsl(0 100% 50%)", [4]float32{1, 0, 0, 1}},
			{"red", [4]float32{1, 0, 0, 1}},
			{"rebeccapurple", [4]float32{0x66 / 255.0, 0x33 / 255.0, 0x99 / 255.0, 1}},
			{"transparent", [4]float32{0, 0, 0, 0}},
		}
		for _, c := range cases {
			t.Run(c.text, func(t *testing.T) {
				v, unit, rel, ok := ParseValue(c.text)
				require.True(t, ok)
				require.Equal(t, UnitColor, unit)
				require.Equal(t, 0, rel)

				for i := range c.want {
					require.InDelta(t, c.want[i], v[i], 1e-6, "component %d", i)
				}
			})
		}
	})

	t.Run("AnimParseValueInvalid", func(t *testing.T) {
		for _, text := range []string{"", "12abc", "nan", "inf", "not-a-value", "rgb(1 2)"} {
			t.Run(text, func(t *testing.T) {
				_, unit, rel, ok := ParseValue(text)
				require.False(t, ok)
				require.Equal(t, UnitNone, unit)
				require.Equal(t, 0, rel)
			})
		}
	})
}
