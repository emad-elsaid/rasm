// SPDX-License-Identifier: GPL-3.0-or-later

package textedit

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMaskOffset(t *testing.T) {
	const s = "سَ👩🏽‍💻\xffa"

	require.Equal(t, len("سَ"), MaskOffset(s, 1))
	require.Equal(t, len(s)-2, MaskOffset(s, 2))
	require.Equal(t, len(s)-1, MaskOffset(s, 3))
	require.Equal(t, len(s), MaskOffset(s, 5))
}

func TestMask(t *testing.T) {
	require.Equal(t, "••", Mask("سَ👩🏽‍💻", -1, "•"))
	require.Equal(t, "•••", Mask("abc", 3, "•"))
	require.Equal(t, "••", Mask("aé", 3, "•")) // one mask per rune, not byte
}
