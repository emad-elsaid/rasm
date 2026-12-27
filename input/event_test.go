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

func TestParseCombo(t *testing.T) {
	for _, combo := range []string{"", "+s", "++", "ctrl+", "ctrl++s", "ctrl+++", "ctrl+CTRL+s", "ctrol+s", "ctrl+ alt+s"} {
		t.Run(combo, func(t *testing.T) {
			mods, key := ParseCombo(combo)
			require.Zero(t, mods)
			require.Empty(t, key)
		})
	}
}

func TestMatches(t *testing.T) {
	require.False(t, Matches("Ctrl+s", 0, "s"))
	require.False(t, Matches("ctrol+s", 0, "s"))
	require.True(t, Matches("Ctrl+s", Ctrl, "s"))
	require.True(t, Matches("ALT+Shift+cTrL+x", Alt|Shift|Ctrl|Button1, "X"))
	require.False(t, Matches("ctrl+s", Ctrl|Alt, "s"))
	require.True(t, Matches("ctrl+shift+x", Ctrl|Shift, "X"))
	require.False(t, Matches("ctrl+shift+x", Ctrl, "x"))

	require.True(t, Matches("+", 0, "+"))
	require.True(t, Matches("ctrl++", Ctrl, "+"))
	require.False(t, Matches("", 0, ""))
}
