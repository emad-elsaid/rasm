// SPDX-License-Identifier: GPL-3.0-or-later

package cocoa

import (
	"testing"

	"github.com/emad-elsaid/rasm/input"
	"github.com/emad-elsaid/rasm/text"
	"github.com/stretchr/testify/require"
)

func TestPointer(t *testing.T) {
	for _, tc := range []struct {
		name         string
		x, y, scale  float64
		wantX, wantY int
	}{
		{"bottom left", 0, 0, 1, 0, 99},
		{"Retina top right", 49.75, 49.75, 2, 99, 0},
		{"drag outside", -0.25, 51, 2, -1, -3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			x, y := pointer(tc.x, tc.y, tc.scale, 100)
			require.Equal(t, tc.wantX, x)
			require.Equal(t, tc.wantY, y)
		})
	}
}

func TestModifiers(t *testing.T) {
	require.Equal(t, input.Ctrl|input.Shift, modifiers(1<<20|1<<17))
	require.Equal(t, input.Ctrl|input.Alt, modifiers(1<<18|1<<19))
	require.Zero(t, modifiers(1<<16))
}

func TestByteOffset(t *testing.T) {
	require.Equal(t, 1, byteOffset("ab", 1))

	const s = "é🌍文"

	require.Equal(t, 2, byteOffset(s, 1))
	require.Equal(t, 2, byteOffset(s, 2))
	require.Equal(t, 6, byteOffset(s, 3))
	require.Equal(t, len(s), byteOffset(s, 10))
}

func TestSelectReplacement(t *testing.T) {
	edit := &text.Editor{Text: "a🌍b"}
	selectReplacement(edit, textRange{1, 2})
	require.Equal(t, 1, edit.Anchor)
	require.Equal(t, 5, edit.Caret)
	require.Equal(t, textRange{1, 2}, editSelection(edit))
	selectReplacement(edit, textRange{3, 0})
	require.Equal(t, -1, edit.Anchor)
	require.Equal(t, textRange{3, 0}, editSelection(edit))
}

func TestKeyName(t *testing.T) {
	require.Equal(t, "Left", keyName(123, "\uf702"))
	require.Equal(t, "BackSpace", keyName(51, "\x7f"))
	require.Equal(t, "a", keyName(0, "A"))
	require.Equal(t, "é", keyName(14, "É"))
}
