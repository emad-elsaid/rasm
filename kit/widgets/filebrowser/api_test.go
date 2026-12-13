// Tests for standalone parts built through the public constructors.
// SPDX-License-Identifier: GPL-3.0-or-later
package filebrowser

import (
	"testing"

	"github.com/emad-elsaid/bui-go/kit"
	"github.com/stretchr/testify/require"
)

func TestStandalonePartsAreSafe(t *testing.T) {
	t.Run("filelist keys", func(t *testing.T) {
		n := NewFilelist()
		require.NotNil(t, n.Ext)
		for _, k := range fbKeymapTable {
			require.NotPanics(t, func() {
				FilelistClass().Key(n, &kit.InputEvent{Keysym: k.keysym, Mods: k.mods})
			}, k.keysym)
		}
	})
	t.Run("fsmenu keys", func(t *testing.T) {
		n := NewFsmenu()
		require.NotNil(t, n.Ext)
		for _, k := range []string{"Delete", "x", "Up"} {
			require.NotPanics(t, func() {
				FsmenuClass().Key(n, &kit.InputEvent{Keysym: k})
			}, k)
		}
	})
}
