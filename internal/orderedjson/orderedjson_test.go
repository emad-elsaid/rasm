// SPDX-License-Identifier: GPL-3.0-or-later

package orderedjson

import (
	"bytes"
	"math"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParse(t *testing.T) {
	t.Run("ParseOrderedObject", func(t *testing.T) {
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
	})

	t.Run("ParseLimitsAndErrors", func(t *testing.T) {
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
	})

	// kit_json.c rejects non-finite numbers, both overflow signs; underflow
	// to zero is finite and accepted.
	t.Run("ParseNumberRange", func(t *testing.T) {
		for _, text := range []string{"1e999", "-1e999", "1e400", "-1e400"} {
			t.Run(text, func(t *testing.T) {
				v, err := Parse([]byte(text))
				require.Nil(t, v)
				require.ErrorContains(t, err, "bad number")
			})
		}

		for _, tc := range []struct {
			text string
			want float64
		}{
			{"1.7976931348623157e308", math.MaxFloat64},
			{"-1.7976931348623157e308", -math.MaxFloat64},
			{"1e-999", 0},
			{"-1e-999", 0}, // a negative underflow keeps its sign as -0
			{"5e-324", math.SmallestNonzeroFloat64},
			{"0", 0},
			{"-0", 0},
		} {
			t.Run(tc.text, func(t *testing.T) {
				v, err := Parse([]byte(tc.text))
				require.NoError(t, err)
				require.Equal(t, tc.want, v.Num)
				if strings.HasPrefix(tc.text, "-") {
					require.True(t, math.Signbit(v.Num), "sign of %s", tc.text)
				}
			})
		}
	})

	// The value budget mirrors kit_json.c MAX_NODES: every array element and
	// every object member value counts, the root container counts once.
	t.Run("ParseValueLimit", func(t *testing.T) {
		zeros := func(n int) []byte {
			return []byte("[" + strings.Repeat("0,", n-1) + "0]")
		}
		_, err := Parse(zeros(maxValues - 1)) // 199,999 zeros plus the array
		require.NoError(t, err)
		_, err = Parse(zeros(maxValues)) // 200,000 zeros plus the array
		require.ErrorContains(t, err, "too many values")
		_, err = Parse(zeros(maxValues + 1))
		require.ErrorContains(t, err, "too many values")

		// object member values count the same way
		obj := func(n int) []byte {
			var b strings.Builder
			b.WriteString("{")

			for i := range n {
				if i > 0 {
					b.WriteString(",")
				}
				b.WriteString(`"k":0`)
			}
			b.WriteString("}")

			return []byte(b.String())
		}
		_, err = Parse(obj(maxValues - 1))
		require.NoError(t, err)
		_, err = Parse(obj(maxValues))
		require.ErrorContains(t, err, "too many values")
	})

	// The input budget mirrors kit_json.c MAX_INPUT.
	t.Run("ParseInputLimit", func(t *testing.T) {
		_, err := Parse(make([]byte, maxInput+1))
		require.ErrorContains(t, err, "larger than")
		// exactly at the limit is not rejected by the size check
		padded := append([]byte("1"), bytes.Repeat([]byte(" "), maxInput-1)...)
		v, err := Parse(padded)
		require.NoError(t, err)
		require.Equal(t, float64(1), v.Num)
	})

	t.Run("NumberBoundaryString", func(t *testing.T) {
		// a boundary value written with more digits is still finite
		v, err := Parse([]byte("3.4028234663852886e38"))
		require.NoError(t, err)
		require.Equal(t, float64(math.MaxFloat32), v.Num)
	})
}

func FuzzParse(f *testing.F) {
	for _, s := range []string{
		`{}`, `[]`, `null`, `{"a":1}`, `{"a":1,"a":2}`, `[1,2,3]`,
		`"x"`, `1e999`, `-1e999`, `1e-999`, `{"a":`, `[1,]`, `1 2`,
		strings.Repeat("[", 33) + "0" + strings.Repeat("]", 33),
		`{"k":[{"n":1e308}]}`,
	} {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, s string) {
		v, err := Parse([]byte(s))
		if err != nil {
			require.Nil(t, v)

			return
		}
		depth, count := 0, 0
		var walk func(v *Value, d int)
		walk = func(v *Value, d int) {
			count++
			if d > depth {
				depth = d
			}

			switch v.Kind {
			case Number:
				require.False(t, math.IsInf(v.Num, 0) || math.IsNaN(v.Num))
			case Array:
				for i := range v.Arr {
					walk(&v.Arr[i], d+1)
				}
			case Object:
				for i := range v.Obj {
					walk(&v.Obj[i].Val, d+1)
				}
			}
		}
		walk(v, 1)
		require.LessOrEqual(t, depth, maxDepth)
		require.LessOrEqual(t, count, maxValues)
	})
}
