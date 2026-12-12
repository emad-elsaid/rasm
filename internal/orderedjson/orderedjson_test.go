// SPDX-License-Identifier: GPL-3.0-or-later

package orderedjson

import (
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseOrderedObject(t *testing.T) {
	v, err := Parse([]byte(`{"x":1,"y":[null,true,"s"],"x":2}`))
	require.NoError(t, err)
	require.Equal(t, Object, v.Kind)
	require.Len(t, v.Obj, 3)
	require.Equal(t, []string{"x", "y", "x"}, []string{v.Obj[0].Key, v.Obj[1].Key, v.Obj[2].Key})
	require.Equal(t, 1.0, v.Get("x").Num)
	require.Equal(t, 2.0, v.Obj[2].Val.Num)
	require.Equal(t, []Value{{Kind: Null}, {Kind: Bool, B: true}, {Kind: String, Str: "s"}}, v.Get("y").Arr)
	require.Nil(t, v.Get("missing"))
	require.Nil(t, v.Get("y").Get("x"))
	var nilValue *Value
	require.Nil(t, nilValue.Get("x"))
}

func TestParseLimitsAndErrors(t *testing.T) {
	for _, brackets := range [][2]string{{"[", "]"}, {"{\"x\":", "}"}} {
		_, err := Parse([]byte(strings.Repeat(brackets[0], 32) + "0" + strings.Repeat(brackets[1], 32)))
		require.NoError(t, err)
		_, err = Parse([]byte(strings.Repeat(brackets[0], 33) + "0" + strings.Repeat(brackets[1], 33)))
		require.ErrorContains(t, err, "nested too deeply")
	}
	for _, text := range []string{"", `{"x":`, `[1,]`, `1 2`} {
		t.Run(text, func(t *testing.T) {
			_, err := Parse([]byte(text))
			require.Error(t, err)
		})
	}
	for _, text := range []string{"1e999", "-1e999"} {
		v, err := Parse([]byte(text))
		require.NoError(t, err)
		require.True(t, math.IsInf(v.Num, 1))
	}
}
