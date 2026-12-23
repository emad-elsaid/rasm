// SPDX-License-Identifier: GPL-3.0-or-later

package input

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestKeysymIs(t *testing.T) {
	require.True(t, KeysymIs("", ""))
	require.True(t, KeysymIs("Escape", "escape"))
	require.False(t, KeysymIs("Escape", "esc"))
	require.False(t, KeysymIs("", "a"))
	require.False(t, KeysymIs("é", "É")) // ASCII-only folding
}

func TestMatches(t *testing.T) {
	require.True(t, Matches("ctrl+shift+x", Ctrl|Shift, "X"))
	require.False(t, Matches("ctrl+shift+x", Ctrl, "x"))
	require.True(t, Matches("ctrl++", Ctrl, "+"))
	require.False(t, Matches("", 0, ""))
}
