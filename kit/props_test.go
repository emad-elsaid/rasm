// SPDX-License-Identifier: GPL-3.0-or-later
package kit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type propIconsWidget struct {
	Base
	IconItems
}

func TestSetIconOnAssigns(t *testing.T) {
	n := NewColumn().BaseWidget()
	n.SetIconOn(7)
	require.Equal(t, 7, n.IconOn)
	n.SetIconOn(0)
	require.Equal(t, 0, n.IconOn)
}

func TestMaskEmptyClears(t *testing.T) {
	for _, tc := range []struct {
		name, v string
		want    rune
	}{
		{"set", "x", 'x'},
		{"multibyte", "é", 'é'},
		{"empty clears", "", 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n := NewColumn().BaseWidget()
			n.SetMask("*")
			n.SetMask(tc.v)
			require.Equal(t, tc.want, n.Mask)
		})
	}
}

func TestPropStrsCountAgreesWithAt(t *testing.T) {
	for _, key := range []string{"items", "icons", "headers", "groups", "shortcuts"} {
		t.Run(key, func(t *testing.T) {
			n := NewColumn().BaseWidget()
			if key == "icons" {
				n = InitBase(&propIconsWidget{})
			}
			require.True(t, SetPropStrs(n, key, []string{"a", "b", "c"}))
			c := PropStrsCount(n, key)
			require.Equal(t, 3, c)
			for i := 0; i < c; i++ {
				_, ok := PropStrsAt(n, key, i)
				require.True(t, ok)
			}
			_, ok := PropStrsAt(n, key, c)
			require.False(t, ok)
		})
	}
}
